// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package entity

type (
	// CreateProductAPIKeyRequest asks for a new API key for a product,
	// creating the product when it is new.
	CreateProductAPIKeyRequest struct {
		ProductName string
	}

	// CreateProductAPIKeyResponse carries the new key. Key is the only
	// time the key itself is shown.
	CreateProductAPIKeyResponse struct {
		Product Product
		APIKey  ProductAPIKey
		Key     string
	}

	// RevokeProductAPIKeyRequest asks to revoke one of a product's keys.
	RevokeProductAPIKeyRequest struct {
		ProductName string
		KeyID       int64
	}

	// RevokeProductAPIKeyResponse confirms a revocation.
	RevokeProductAPIKeyResponse struct{}

	// AuthenticateProductRequest carries the API key a product called with.
	AuthenticateProductRequest struct {
		Key string
	}

	// AuthenticateProductResponse is the product the key belongs to.
	AuthenticateProductResponse struct {
		Product Product
	}
)
