// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package view

type (
	// Balance is one user's credits in one product.
	Balance struct {
		Product string `json:"product"`
		Org     string `json:"org"`
		User    string `json:"user"`
		// Limited is false while the product's credit limiting is off.
		Limited bool `json:"limited"`
		// Balance is the user's unexpired grant credits, as the ledger
		// counts them.
		Balance int64 `json:"balance"`
		// Available is what a charge can spend now: the room every window
		// of the plan has left, plus the grants. Null while the plan has
		// no limit.
		Available *int64 `json:"available"`
		// Plan is null when the user is on no plan.
		Plan *string `json:"plan"`
		// Windows are the plan's limits that apply to the user, org
		// limits first.
		Windows []WindowUsage  `json:"windows"`
		Grants  []BalanceGrant `json:"grants"`
	}

	// BalanceGrant is an unexpired grant of a balance.
	BalanceGrant struct {
		ID        string `json:"id"`
		Credits   int64  `json:"credits"`
		Remaining int64  `json:"remaining"`
		CreatedAt string `json:"createdAt"`
		ExpiresAt string `json:"expiresAt"`
	}

	// LedgerEntry is one change to a user's balance.
	LedgerEntry struct {
		ID           string `json:"id"`
		Product      string `json:"product"`
		Org          string `json:"org"`
		User         string `json:"user"`
		Kind         string `json:"kind"`
		Amount       int64  `json:"amount"`
		BalanceAfter int64  `json:"balanceAfter"`
		Actor        string `json:"actor"`
		Operation    string `json:"operation,omitempty"`
		CreatedAt    string `json:"createdAt"`
	}

	// LedgerPage is a page of the ledger, newest first.
	LedgerPage struct {
		Entries []LedgerEntry `json:"entries"`
		// NextCursor reads the next page; it is left out on the last one.
		NextCursor string `json:"nextCursor,omitempty"`
	}

	// CreateViewTokenRequest is the body of POST /api/v1/view-tokens.
	CreateViewTokenRequest struct {
		Org  string `json:"org"`
		User string `json:"user"`
	}

	// ViewToken lets one user read their own credits until it expires.
	ViewToken struct {
		Token     string `json:"token"`
		ExpiresAt string `json:"expiresAt"`
		// URL opens the user's balance page with the token.
		URL string `json:"url,omitempty"`
	}
)
