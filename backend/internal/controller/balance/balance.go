// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

// Package balance reads balances and the ledger: a product reads its own
// users', the root admin every product's, and a user their own through a
// view token the product issued.
package balance

//go:generate mockgen -source=balance.go -destination=mocks/balance.go -package=mocks

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/entity"
	mappermodel "github.com/topupsh/topupsh-tracker/backend/internal/mapper/model"
	"github.com/topupsh/topupsh-tracker/backend/internal/repository"
	"github.com/topupsh/topupsh-tracker/backend/internal/service/token"
)

// Ledger page sizes.
const (
	DefaultLedgerLimit = 50
	MaxLedgerLimit     = 200
)

// _maxSubjectLen is the longest org or user ID a product may use.
const _maxSubjectLen = 64

const (
	// ErrForbidden is returned when the reader may not read what it
	// asked for, e.g. a product naming another product.
	ErrForbidden errstr = "forbidden"
	// ErrViewerFilter is returned when a viewer names a product, org or
	// user: a view token reads only its own user's credits.
	ErrViewerFilter errstr = "a view token reads only its own credits"
	// ErrProductRequired is returned when the root admin reads a balance
	// without naming the product.
	ErrProductRequired errstr = "product is required"
	// ErrProductNotFound is returned for an unknown product.
	ErrProductNotFound errstr = "product not found"
	// ErrInvalidOrg is returned for an org ID that is missing where it is
	// required, or longer than 64 characters.
	ErrInvalidOrg errstr = "invalid org"
	// ErrInvalidUser is returned for a user ID that is missing where it is
	// required, or longer than 64 characters.
	ErrInvalidUser errstr = "invalid user"
	// ErrInvalidLimit is returned for a ledger page size outside
	// 1..MaxLedgerLimit.
	ErrInvalidLimit errstr = "invalid limit"
	// ErrInvalidToken is returned for a view token that is malformed,
	// expired or signed by someone else.
	ErrInvalidToken errstr = "invalid view token"
)

type (
	// Controller reads balances and the ledger and issues view tokens.
	Controller interface {
		// GetBalance returns one user's balance at the current time.
		GetBalance(ctx context.Context, rq *entity.GetBalanceRequest) (*entity.GetBalanceResponse, error)
		// ListLedgerEntries returns a page of the ledger, newest first.
		ListLedgerEntries(ctx context.Context, rq *entity.ListLedgerEntriesRequest) (*entity.ListLedgerEntriesResponse, error)
		// CreateViewToken issues a token that lets one user of the calling
		// product read their own balance and ledger for token.ViewTTL.
		CreateViewToken(ctx context.Context, rq *entity.CreateViewTokenRequest) (*entity.CreateViewTokenResponse, error)
		// AuthenticateViewer returns the user a view token was issued for.
		AuthenticateViewer(ctx context.Context, rq *entity.AuthenticateViewerRequest) (*entity.AuthenticateViewerResponse, error)
	}

	// Params are the controller's dependencies.
	Params struct {
		Balances repository.BalanceRepository
		Products repository.ProductRepository
		Token    token.Service
		// PageURL is the user balance page, e.g.
		// https://topup.sh/balance; a view token's URL is PageURL with
		// the token in the fragment. Empty leaves the URL out.
		PageURL string
		Now     func() time.Time
	}

	controller struct {
		balances repository.BalanceRepository
		products repository.ProductRepository
		tokens   token.Service
		pageURL  string
		now      func() time.Time
	}

	// scope is what a read covers; a zero productID means every product.
	scope struct {
		productID int64
		orgID     string
		userID    string
	}
)

// New returns the balance controller.
func New(p Params) Controller {
	c := &controller{balances: p.Balances, products: p.Products, tokens: p.Token, pageURL: p.PageURL, now: p.Now}
	if c.now == nil {
		c.now = time.Now
	}
	return c
}

func (c *controller) GetBalance(ctx context.Context, rq *entity.GetBalanceRequest) (*entity.GetBalanceResponse, error) {
	sc, err := c.scope(ctx, rq.Reader, rq.ProductName, rq.OrgID, rq.UserID, true)
	if err != nil {
		return nil, err
	}
	if !validSubject(sc.orgID) {
		return nil, ErrInvalidOrg
	}
	if !validSubject(sc.userID) {
		return nil, ErrInvalidUser
	}
	now := c.now().UTC()
	b, err := c.balances.GetBalance(ctx, sc.productID, sc.orgID, sc.userID, now)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrProductNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get balance: %w", err)
	}

	rs := entity.Balance{
		Product: mappermodel.FromProductModelToProductEntity(b.Product),
		OrgID:   sc.orgID,
		UserID:  sc.userID,
		Windows: make([]entity.WindowUsage, len(b.Windows)),
		Grants:  make([]entity.CreditBucket, len(b.Buckets)),
	}
	for i, bk := range b.Buckets {
		rs.Credits += bk.Remaining
		rs.Grants[i] = mappermodel.FromCreditBucketModelToCreditBucketEntity(bk)
	}
	// The plan's room is what its tightest window has left: none without
	// a plan, no limit for a plan without windows.
	var room *int64
	if b.Plans.User != nil {
		rs.Plan = b.Plans.User.Name
	} else {
		room = new(int64)
	}
	for i, w := range b.Windows {
		rs.Windows[i] = mappermodel.FromWindowUsageModelToWindowUsageEntity(w.Limit, w.Usage)
		if left := rs.Windows[i].Remaining; room == nil || left < *room {
			room = &left
		}
	}
	if room != nil {
		available := *room + rs.Credits
		rs.Available = &available
	}
	return &entity.GetBalanceResponse{Balance: rs}, nil
}

func (c *controller) ListLedgerEntries(ctx context.Context, rq *entity.ListLedgerEntriesRequest) (*entity.ListLedgerEntriesResponse, error) {
	sc, err := c.scope(ctx, rq.Reader, rq.ProductName, rq.OrgID, rq.UserID, false)
	if err != nil {
		return nil, err
	}
	switch {
	case len(sc.orgID) > _maxSubjectLen:
		return nil, ErrInvalidOrg
	case len(sc.userID) > _maxSubjectLen, sc.userID != "" && sc.orgID == "":
		// User IDs are only unique within an org.
		return nil, ErrInvalidUser
	case rq.Limit < 0 || rq.Limit > MaxLedgerLimit:
		return nil, ErrInvalidLimit
	}
	limit := rq.Limit
	if limit == 0 {
		limit = DefaultLedgerLimit
	}
	// One more row than the page tells whether another page follows.
	rows, err := c.balances.ListLedgerEntries(ctx, repository.LedgerFilter{
		ProductID: sc.productID, OrgID: sc.orgID, UserID: sc.userID, BeforeID: rq.Cursor, Limit: limit + 1,
	})
	if err != nil {
		return nil, fmt.Errorf("list ledger entries: %w", err)
	}
	rs := &entity.ListLedgerEntriesResponse{Entries: make([]entity.LedgerEntry, 0, min(len(rows), limit))}
	if len(rows) > limit {
		rows = rows[:limit]
		rs.NextCursor = rows[limit-1].ID
	}
	for _, r := range rows {
		e := mappermodel.FromLedgerEntryModelToLedgerEntryEntity(r.LedgerEntry)
		e.ProductName = r.ProductName
		rs.Entries = append(rs.Entries, e)
	}
	return rs, nil
}

func (c *controller) CreateViewToken(_ context.Context, rq *entity.CreateViewTokenRequest) (*entity.CreateViewTokenResponse, error) {
	if !validSubject(rq.OrgID) {
		return nil, ErrInvalidOrg
	}
	if !validSubject(rq.UserID) {
		return nil, ErrInvalidUser
	}
	tok, exp, err := c.tokens.CreateViewToken(token.Viewer{ProductID: rq.ProductID, OrgID: rq.OrgID, UserID: rq.UserID})
	if err != nil {
		return nil, fmt.Errorf("create view token: %w", err)
	}
	rs := &entity.CreateViewTokenResponse{Token: tok, ExpiresAt: exp}
	if c.pageURL != "" {
		// The fragment keeps the token out of server and proxy logs.
		rs.URL = c.pageURL + "#token=" + url.QueryEscape(tok)
	}
	return rs, nil
}

func (c *controller) AuthenticateViewer(_ context.Context, rq *entity.AuthenticateViewerRequest) (*entity.AuthenticateViewerResponse, error) {
	v, err := c.tokens.ValidateViewToken(rq.Token)
	if err != nil {
		return nil, ErrInvalidToken
	}
	return &entity.AuthenticateViewerResponse{Viewer: entity.Viewer{ProductID: v.ProductID, OrgID: v.OrgID, UserID: v.UserID}}, nil
}

// scope returns what the reader's request covers. A viewer reads its own
// user and names nothing; a product reads only its own product; the root
// admin reads any product, and must name one when needProduct is set.
func (c *controller) scope(ctx context.Context, rd entity.Reader, productName, orgID, userID string, needProduct bool) (scope, error) {
	switch {
	case rd.Viewer != nil:
		if productName != "" || orgID != "" || userID != "" {
			return scope{}, ErrViewerFilter
		}
		return scope{productID: rd.Viewer.ProductID, orgID: rd.Viewer.OrgID, userID: rd.Viewer.UserID}, nil
	case rd.ProductID != 0:
		if productName != "" {
			s, err := c.findProduct(ctx, productName)
			if errors.Is(err, ErrProductNotFound) || (err == nil && s.ID != rd.ProductID) {
				return scope{}, ErrForbidden
			}
			if err != nil {
				return scope{}, err
			}
		}
		return scope{productID: rd.ProductID, orgID: orgID, userID: userID}, nil
	case rd.Root:
		if productName == "" {
			if needProduct {
				return scope{}, ErrProductRequired
			}
			return scope{orgID: orgID, userID: userID}, nil
		}
		s, err := c.findProduct(ctx, productName)
		if err != nil {
			return scope{}, err
		}
		return scope{productID: s.ID, orgID: orgID, userID: userID}, nil
	}
	return scope{}, ErrForbidden
}

func (c *controller) findProduct(ctx context.Context, name string) (entity.Product, error) {
	s, err := c.products.FindProductByName(ctx, name)
	if errors.Is(err, repository.ErrNotFound) {
		return entity.Product{}, ErrProductNotFound
	}
	if err != nil {
		return entity.Product{}, fmt.Errorf("find product: %w", err)
	}
	return mappermodel.FromProductModelToProductEntity(s), nil
}

func validSubject(s string) bool {
	return s != "" && len(s) <= _maxSubjectLen
}
