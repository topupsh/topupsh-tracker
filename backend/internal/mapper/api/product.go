// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/mustafaturan/monoflake"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/entity"
	"github.com/topupsh/topupsh-tracker/backend/internal/data/view"
)

// LocalProductID is the fiber.Ctx local the product auth middleware stores
// the calling product's ID under.
const LocalProductID = "productID"

// FromHTTPRequestToCreateProductAPIKeyRequestEntity reads the product of
// POST /api/v1/products/:product/keys.
func FromHTTPRequestToCreateProductAPIKeyRequestEntity(c fiber.Ctx) *entity.CreateProductAPIKeyRequest {
	name := c.Params("product")
	if name == "" {
		return nil
	}
	return &entity.CreateProductAPIKeyRequest{ProductName: name}
}

// FromCreateProductAPIKeyResponseEntityToHTTPResponse renders a new key,
// the key itself included.
func FromCreateProductAPIKeyResponseEntityToHTTPResponse(rs *entity.CreateProductAPIKeyResponse) []byte {
	return marshal(view.CreateProductAPIKeyResponse{
		APIKey: FromProductAPIKeyEntityToProductAPIKeyView(rs.Product.Name, rs.APIKey),
		Key:    rs.Key,
	})
}

// FromProductAPIKeyEntityToProductAPIKeyView maps a key of the product
// named product to its JSON form, without the key itself.
func FromProductAPIKeyEntityToProductAPIKeyView(product string, k entity.ProductAPIKey) view.ProductAPIKey {
	v := view.ProductAPIKey{
		ID:        FromIDToBase62(k.ID),
		Product:   product,
		Prefix:    k.Prefix,
		CreatedAt: k.CreatedAt.UTC().Format(time.RFC3339),
	}
	if k.RevokedAt != nil {
		v.RevokedAt = k.RevokedAt.UTC().Format(time.RFC3339)
	}
	return v
}

// FromHTTPRequestToRevokeProductAPIKeyRequestEntity reads the product and
// base62 key ID of DELETE /api/v1/products/:product/keys/:id.
func FromHTTPRequestToRevokeProductAPIKeyRequestEntity(c fiber.Ctx) *entity.RevokeProductAPIKeyRequest {
	name := c.Params("product")
	id := monoflake.IDFromBase62(c.Params("id")).Int64()
	if name == "" || id <= 0 {
		return nil
	}
	return &entity.RevokeProductAPIKeyRequest{ProductName: name, KeyID: id}
}

// FromHTTPRequestToAuthenticateProductRequestEntity reads the key in an
// "Authorization: Bearer <key>" header.
func FromHTTPRequestToAuthenticateProductRequestEntity(c fiber.Ctx) *entity.AuthenticateProductRequest {
	scheme, key, ok := strings.Cut(c.Get(fiber.HeaderAuthorization), " ")
	key = strings.TrimSpace(key)
	if !ok || !strings.EqualFold(scheme, "bearer") || key == "" {
		return nil
	}
	return &entity.AuthenticateProductRequest{Key: key}
}
