// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package view

type (
	// ProductAPIKey is a product's API key without the key itself.
	ProductAPIKey struct {
		ID      string `json:"id"`
		Product string `json:"product"`
		// Prefix is the start of the key, to tell keys apart.
		Prefix    string `json:"prefix"`
		CreatedAt string `json:"createdAt"`
		// RevokedAt is set once the key is revoked.
		RevokedAt string `json:"revokedAt,omitempty"`
	}

	// CreateProductAPIKeyResponse carries a new key. Key is shown only
	// here, once.
	CreateProductAPIKeyResponse struct {
		APIKey ProductAPIKey `json:"apiKey"`
		Key    string        `json:"key"`
	}
)
