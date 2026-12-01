// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
)

func newProductDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := newDB(t)
	require.NoError(t, db.AutoMigrate(model.Models()...))
	return db
}

func TestProductRepository_FindOrCreateProduct(t *testing.T) {
	ctx := context.Background()
	repo := NewProductRepository(newProductDB(t))

	_, err := repo.FindProductByName(ctx, "mesher")
	assert.ErrorIs(t, err, ErrNotFound)

	created, err := repo.FindOrCreateProduct(ctx, model.Product{ID: 1, Name: "mesher"})
	require.NoError(t, err)
	assert.Equal(t, int64(1), created.ID)
	assert.False(t, created.Enabled)

	again, err := repo.FindOrCreateProduct(ctx, model.Product{ID: 2, Name: "mesher"})
	require.NoError(t, err)
	assert.Equal(t, int64(1), again.ID, "an existing product is kept")

	found, err := repo.FindProductByName(ctx, "mesher")
	require.NoError(t, err)
	assert.Equal(t, int64(1), found.ID)
}

func TestProductRepository_SetProductEnabled(t *testing.T) {
	ctx := context.Background()
	repo := NewProductRepository(newProductDB(t))
	_, err := repo.SetProductEnabled(ctx, "mesher", true)
	assert.ErrorIs(t, err, ErrNotFound)

	_, err = repo.FindOrCreateProduct(ctx, model.Product{ID: 1, Name: "mesher"})
	require.NoError(t, err)
	s, err := repo.SetProductEnabled(ctx, "mesher", true)
	require.NoError(t, err)
	assert.True(t, s.Enabled)
	s, err = repo.SetProductEnabled(ctx, "mesher", false)
	require.NoError(t, err)
	assert.False(t, s.Enabled, "false is written, not skipped as a zero value")
}

func TestProductRepository_Keys(t *testing.T) {
	ctx := context.Background()
	repo := NewProductRepository(newProductDB(t))
	_, err := repo.FindOrCreateProduct(ctx, model.Product{ID: 1, Name: "mesher"})
	require.NoError(t, err)
	_, err = repo.FindOrCreateProduct(ctx, model.Product{ID: 2, Name: "tmphost"})
	require.NoError(t, err)

	k, err := repo.CreateProductAPIKey(ctx, model.ProductAPIKey{ID: 10, ProductID: 1, Prefix: "tpk_a", KeyHash: "ha"})
	require.NoError(t, err)
	assert.Equal(t, int64(10), k.ID)
	_, err = repo.CreateProductAPIKey(ctx, model.ProductAPIKey{ID: 11, ProductID: 1, Prefix: "tpk_a", KeyHash: "ha"})
	assert.Error(t, err, "hash is unique")
	_, err = repo.CreateProductAPIKey(ctx, model.ProductAPIKey{ID: 12, ProductID: 2, Prefix: "tpk_b", KeyHash: "hb"})
	require.NoError(t, err)

	s, err := repo.FindProductByActiveKeyHash(ctx, "ha")
	require.NoError(t, err)
	assert.Equal(t, "mesher", s.Name)
	s, err = repo.FindProductByActiveKeyHash(ctx, "hb")
	require.NoError(t, err)
	assert.Equal(t, "tmphost", s.Name)
	_, err = repo.FindProductByActiveKeyHash(ctx, "nope")
	assert.ErrorIs(t, err, ErrNotFound)

	assert.ErrorIs(t, repo.RevokeProductAPIKey(ctx, 2, 10, time.Now()), ErrNotFound, "another product's key")
	assert.ErrorIs(t, repo.RevokeProductAPIKey(ctx, 1, 99, time.Now()), ErrNotFound)

	first := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	require.NoError(t, repo.RevokeProductAPIKey(ctx, 1, 10, first))
	require.NoError(t, repo.RevokeProductAPIKey(ctx, 1, 10, first.Add(time.Hour)), "revoking twice is a no-op")
	_, err = repo.FindProductByActiveKeyHash(ctx, "ha")
	assert.ErrorIs(t, err, ErrNotFound, "a revoked key no longer authenticates")
	_, err = repo.FindProductByActiveKeyHash(ctx, "hb")
	assert.NoError(t, err, "other products' keys still work")

	var stored model.ProductAPIKey
	require.NoError(t, repo.(*productRepository).db.First(&stored, 10).Error)
	require.NotNil(t, stored.RevokedAt)
	assert.True(t, first.Equal(*stored.RevokedAt), "the first revocation time is kept")
}

func TestProductRepository_DBErrors(t *testing.T) {
	ctx := context.Background()
	db := newProductDB(t)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())
	repo := NewProductRepository(db)

	_, err = repo.FindProductByName(ctx, "mesher")
	assert.Error(t, err)
	assert.NotErrorIs(t, err, ErrNotFound)

	_, err = repo.FindOrCreateProduct(ctx, model.Product{ID: 1, Name: "mesher"})
	assert.Error(t, err)

	_, err = repo.SetProductEnabled(ctx, "mesher", true)
	assert.Error(t, err)
	assert.NotErrorIs(t, err, ErrNotFound)

	_, err = repo.CreateProductAPIKey(ctx, model.ProductAPIKey{ID: 1})
	assert.Error(t, err)

	err = repo.RevokeProductAPIKey(ctx, 1, 1, time.Now())
	assert.Error(t, err)
	assert.NotErrorIs(t, err, ErrNotFound)

	_, err = repo.ListProducts(ctx)
	assert.Error(t, err)

	_, err = repo.ListProductAPIKeys(ctx)
	assert.Error(t, err)
}

func TestProductRepository_List(t *testing.T) {
	ctx := context.Background()
	repo := NewProductRepository(newProductDB(t))
	products, err := repo.ListProducts(ctx)
	require.NoError(t, err)
	assert.Empty(t, products)

	_, err = repo.FindOrCreateProduct(ctx, model.Product{ID: 2, Name: "tmphost"})
	require.NoError(t, err)
	_, err = repo.FindOrCreateProduct(ctx, model.Product{ID: 1, Name: "mesher"})
	require.NoError(t, err)
	at := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	for _, k := range []model.ProductAPIKey{
		{ID: 10, ProductID: 1, Prefix: "tpk_a", KeyHash: "a", CreatedAt: at},
		{ID: 11, ProductID: 2, Prefix: "tpk_b", KeyHash: "b", CreatedAt: at.Add(time.Hour)},
		{ID: 12, ProductID: 1, Prefix: "tpk_c", KeyHash: "c", CreatedAt: at.Add(time.Hour)},
	} {
		_, err = repo.CreateProductAPIKey(ctx, k)
		require.NoError(t, err)
	}

	products, err = repo.ListProducts(ctx)
	require.NoError(t, err)
	require.Len(t, products, 2)
	assert.Equal(t, "mesher", products[0].Name, "ordered by name")
	assert.Equal(t, "tmphost", products[1].Name)

	keys, err := repo.ListProductAPIKeys(ctx)
	require.NoError(t, err)
	var got []int64
	for _, k := range keys {
		got = append(got, k.ID)
	}
	assert.Equal(t, []int64{12, 11, 10}, got, "newest first")
}
