// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

// Package productkey issues, revokes and checks the API keys products call
// the API with. A key identifies one product, so a product only reaches
// its own credits.
package productkey

//go:generate mockgen -source=productkey.go -destination=mocks/productkey.go -package=mocks

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/entity"
	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
	mappermodel "github.com/topupsh/topupsh-tracker/backend/internal/mapper/model"
	"github.com/topupsh/topupsh-tracker/backend/internal/repository"
	"github.com/topupsh/topupsh-tracker/backend/internal/service/idgen"
)

const (
	// KeyPrefix starts every key, so a leaked one is easy to spot.
	KeyPrefix = "tpk_"
	// _keyBytes is how much randomness a key carries.
	_keyBytes = 32
	// _shownPrefixLen is how much of a key is kept to tell keys apart.
	_shownPrefixLen = len(KeyPrefix) + 8
)

const (
	// ErrInvalidProductName is returned for a name that is not 1 to 64
	// lowercase letters, digits or dashes, starting with a letter or digit.
	ErrInvalidProductName errstr = "invalid product name"
	// ErrProductNotFound is returned for an unknown product.
	ErrProductNotFound errstr = "product not found"
	// ErrKeyNotFound is returned for a key the product does not have.
	ErrKeyNotFound errstr = "api key not found"
	// ErrInvalidKey is returned for a key that is unknown or revoked.
	ErrInvalidKey errstr = "invalid api key"
)

var _productName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

type (
	// Controller manages product API keys.
	Controller interface {
		// CreateProductAPIKey issues a new key for a product, creating the
		// product (disabled) when it is new. The product's other keys keep
		// working, so a key is rotated by creating a new one and revoking
		// the old one once every caller has switched.
		CreateProductAPIKey(ctx context.Context, rq *entity.CreateProductAPIKeyRequest) (*entity.CreateProductAPIKeyResponse, error)
		// RevokeProductAPIKey revokes one of a product's keys. Revoking a
		// revoked key succeeds.
		RevokeProductAPIKey(ctx context.Context, rq *entity.RevokeProductAPIKeyRequest) (*entity.RevokeProductAPIKeyResponse, error)
		// AuthenticateProduct returns the product an active key belongs to.
		AuthenticateProduct(ctx context.Context, rq *entity.AuthenticateProductRequest) (*entity.AuthenticateProductResponse, error)
	}

	// Params are the controller's dependencies.
	Params struct {
		Products repository.ProductRepository
		IDGen    idgen.Service
		// Rand is where keys come from; nil means crypto/rand.
		Rand io.Reader
		Now  func() time.Time
	}

	controller struct {
		products repository.ProductRepository
		ids      idgen.Service
		rand     io.Reader
		now      func() time.Time
	}
)

// New returns the product key controller.
func New(p Params) Controller {
	c := &controller{products: p.Products, ids: p.IDGen, rand: p.Rand, now: p.Now}
	if c.rand == nil {
		c.rand = rand.Reader
	}
	if c.now == nil {
		c.now = time.Now
	}
	return c
}

func (c *controller) CreateProductAPIKey(ctx context.Context, rq *entity.CreateProductAPIKeyRequest) (*entity.CreateProductAPIKeyResponse, error) {
	if !_productName.MatchString(rq.ProductName) {
		return nil, ErrInvalidProductName
	}
	raw := make([]byte, _keyBytes)
	if _, err := io.ReadFull(c.rand, raw); err != nil {
		return nil, fmt.Errorf("generate key: %w", err)
	}
	key := KeyPrefix + base64.RawURLEncoding.EncodeToString(raw)

	s, err := c.products.FindOrCreateProduct(ctx, model.Product{ID: c.ids.NextID(), Name: rq.ProductName})
	if err != nil {
		return nil, fmt.Errorf("find or create product: %w", err)
	}
	k, err := c.products.CreateProductAPIKey(ctx, model.ProductAPIKey{
		ID:        c.ids.NextID(),
		CreatedAt: c.now().UTC(),
		ProductID: s.ID,
		Prefix:    key[:_shownPrefixLen],
		KeyHash:   hashKey(key),
	})
	if err != nil {
		return nil, fmt.Errorf("create key: %w", err)
	}
	return &entity.CreateProductAPIKeyResponse{
		Product: mappermodel.FromProductModelToProductEntity(s),
		APIKey:  mappermodel.FromProductAPIKeyModelToProductAPIKeyEntity(k),
		Key:     key,
	}, nil
}

func (c *controller) RevokeProductAPIKey(ctx context.Context, rq *entity.RevokeProductAPIKeyRequest) (*entity.RevokeProductAPIKeyResponse, error) {
	s, err := c.products.FindProductByName(ctx, rq.ProductName)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrProductNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find product: %w", err)
	}
	err = c.products.RevokeProductAPIKey(ctx, s.ID, rq.KeyID, c.now().UTC())
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrKeyNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("revoke key: %w", err)
	}
	return &entity.RevokeProductAPIKeyResponse{}, nil
}

func (c *controller) AuthenticateProduct(ctx context.Context, rq *entity.AuthenticateProductRequest) (*entity.AuthenticateProductResponse, error) {
	if !strings.HasPrefix(rq.Key, KeyPrefix) {
		return nil, ErrInvalidKey
	}
	s, err := c.products.FindProductByActiveKeyHash(ctx, hashKey(rq.Key))
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrInvalidKey
	}
	if err != nil {
		return nil, fmt.Errorf("find product by key: %w", err)
	}
	return &entity.AuthenticateProductResponse{Product: mappermodel.FromProductModelToProductEntity(s)}, nil
}

// hashKey is the hex SHA-256 a key is stored and looked up by. Keys are
// long and random, so a plain hash is enough; no salt or slow hash needed.
func hashKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}
