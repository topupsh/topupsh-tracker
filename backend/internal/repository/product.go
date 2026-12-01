// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package repository

//go:generate mockgen -source=product.go -destination=mocks/product.go -package=mocks

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
)

type (
	// ProductRepository persists products and their API keys.
	ProductRepository interface {
		// FindProductByName returns the product named name.
		FindProductByName(ctx context.Context, name string) (model.Product, error)
		// FindOrCreateProduct returns the product named s.Name, creating s
		// when there is none.
		FindOrCreateProduct(ctx context.Context, s model.Product) (model.Product, error)
		// SetProductEnabled switches credit limiting on or off for the
		// product named name. It returns ErrNotFound for an unknown product.
		SetProductEnabled(ctx context.Context, name string, enabled bool) (model.Product, error)
		// ListProducts returns every product, ordered by name.
		ListProducts(ctx context.Context) ([]model.Product, error)
		// ListProductAPIKeys returns every product's keys, newest first.
		ListProductAPIKeys(ctx context.Context) ([]model.ProductAPIKey, error)
		// CreateProductAPIKey stores a new key.
		CreateProductAPIKey(ctx context.Context, k model.ProductAPIKey) (model.ProductAPIKey, error)
		// RevokeProductAPIKey revokes the key id of the product productID
		// at at. Revoking a revoked key keeps its first revocation time.
		// It returns ErrNotFound when the product has no such key.
		RevokeProductAPIKey(ctx context.Context, productID, id int64, at time.Time) error
		// FindProductByActiveKeyHash returns the product with an unrevoked
		// key whose hash is hash.
		FindProductByActiveKeyHash(ctx context.Context, hash string) (model.Product, error)
	}

	productRepository struct {
		db *gorm.DB
	}
)

// NewProductRepository returns a GORM-backed product repository.
func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) FindProductByName(ctx context.Context, name string) (model.Product, error) {
	return r.firstProduct(r.db.WithContext(ctx).Where("name = ?", name))
}

func (r *productRepository) FindOrCreateProduct(ctx context.Context, s model.Product) (model.Product, error) {
	// Doing nothing on a name conflict lets two admins create the same
	// product at once; both then read the one that won.
	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "name"}},
		DoNothing: true,
	}).Create(&s).Error
	if err != nil {
		return model.Product{}, err
	}
	return r.FindProductByName(ctx, s.Name)
}

func (r *productRepository) SetProductEnabled(ctx context.Context, name string, enabled bool) (model.Product, error) {
	res := r.db.WithContext(ctx).Model(&model.Product{}).Where("name = ?", name).Update("enabled", enabled)
	if res.Error != nil {
		return model.Product{}, res.Error
	}
	return r.FindProductByName(ctx, name)
}

func (r *productRepository) ListProducts(ctx context.Context) ([]model.Product, error) {
	var products []model.Product
	if err := r.db.WithContext(ctx).Order("name").Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (r *productRepository) ListProductAPIKeys(ctx context.Context) ([]model.ProductAPIKey, error) {
	var keys []model.ProductAPIKey
	if err := r.db.WithContext(ctx).Order("created_at DESC, id DESC").Find(&keys).Error; err != nil {
		return nil, err
	}
	return keys, nil
}

func (r *productRepository) CreateProductAPIKey(ctx context.Context, k model.ProductAPIKey) (model.ProductAPIKey, error) {
	if err := r.db.WithContext(ctx).Create(&k).Error; err != nil {
		return model.ProductAPIKey{}, err
	}
	return k, nil
}

func (r *productRepository) RevokeProductAPIKey(ctx context.Context, productID, id int64, at time.Time) error {
	db := r.db.WithContext(ctx)
	var k model.ProductAPIKey
	err := db.Where("id = ? AND product_id = ?", id, productID).First(&k).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if k.RevokedAt != nil {
		return nil
	}
	return db.Model(&k).Where("revoked_at IS NULL").Update("revoked_at", at).Error
}

func (r *productRepository) FindProductByActiveKeyHash(ctx context.Context, hash string) (model.Product, error) {
	return r.firstProduct(r.db.WithContext(ctx).
		Joins("JOIN product_api_keys ON product_api_keys.product_id = products.id").
		Where("product_api_keys.key_hash = ? AND product_api_keys.revoked_at IS NULL", hash))
}

func (r *productRepository) firstProduct(q *gorm.DB) (model.Product, error) {
	var s model.Product
	err := q.First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Product{}, ErrNotFound
	}
	if err != nil {
		return model.Product{}, err
	}
	return s, nil
}
