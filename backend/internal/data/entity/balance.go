// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package entity

import "time"

type (
	// Viewer is one user of a product, reading their own credits with a
	// view token the product issued.
	Viewer struct {
		ProductID int64
		OrgID     string
		UserID    string
	}

	// Reader is who reads credits: a product with its key (ProductID),
	// the root admin, or a viewer. Exactly one is set.
	Reader struct {
		ProductID int64
		Root      bool
		Viewer    *Viewer
	}

	// Balance is what one user of a product holds.
	Balance struct {
		Product Product
		OrgID   string
		UserID  string
		// Credits is the user's unexpired grant credits, as the ledger's
		// balances count them.
		Credits int64
		// Available is what a charge can spend now: the room every window
		// of the plan has left, plus the grants. It is nil while the plan
		// has no limit.
		Available *int64
		// Plan is the user's plan; empty for none.
		Plan string
		// Windows are the limits that apply to the user, org limits
		// first, with their windows open now.
		Windows []WindowUsage
		// Grants are the user's unexpired grants, oldest first.
		Grants []CreditBucket
	}

	// GetBalanceRequest asks for one user's balance. A viewer reads their
	// own and sets no other field; the root admin names the product.
	GetBalanceRequest struct {
		Reader      Reader
		ProductName string
		OrgID       string
		UserID      string
	}

	// GetBalanceResponse carries the balance.
	GetBalanceResponse struct {
		Balance Balance
	}

	// ListLedgerEntriesRequest asks for a page of the ledger, newest
	// first. Empty filters match everything the reader may see.
	ListLedgerEntriesRequest struct {
		Reader      Reader
		ProductName string
		OrgID       string
		UserID      string
		// Cursor is the NextCursor of the previous page; 0 starts at the
		// newest entry.
		Cursor int64
		// Limit is the page size; 0 means the default.
		Limit int
	}

	// ListLedgerEntriesResponse is a page of the ledger.
	ListLedgerEntriesResponse struct {
		Entries []LedgerEntry
		// NextCursor reads the next page; 0 means this is the last one.
		NextCursor int64
	}

	// CreateViewTokenRequest asks a product for a token that lets one of
	// its users read their own credits.
	CreateViewTokenRequest struct {
		ProductID int64
		OrgID     string
		UserID    string
	}

	// CreateViewTokenResponse carries the token.
	CreateViewTokenResponse struct {
		Token     string
		ExpiresAt time.Time
		// URL opens the user's balance page with the token; empty when
		// the app has no base URL.
		URL string
	}

	// AuthenticateViewerRequest carries a view token.
	AuthenticateViewerRequest struct {
		Token string
	}

	// AuthenticateViewerResponse is the user the token was issued for.
	AuthenticateViewerResponse struct {
		Viewer Viewer
	}
)
