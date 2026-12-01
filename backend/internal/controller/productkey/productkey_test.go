// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package productkey

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/entity"
	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
	"github.com/topupsh/topupsh-tracker/backend/internal/repository"
	repomocks "github.com/topupsh/topupsh-tracker/backend/internal/repository/mocks"
	idgenmocks "github.com/topupsh/topupsh-tracker/backend/internal/service/idgen/mocks"
)

var (
	_now    = time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	errBoom = errors.New("boom")
	// _key is the key made from 32 zero bytes.
	_key = KeyPrefix + strings.Repeat("A", 43)
)

type deps struct {
	products *repomocks.MockProductRepository
	ids      *idgenmocks.MockService
}

func newController(t *testing.T) (Controller, deps) {
	t.Helper()
	ctrl := gomock.NewController(t)
	d := deps{
		products: repomocks.NewMockProductRepository(ctrl),
		ids:      idgenmocks.NewMockService(ctrl),
	}
	c := New(Params{
		Products: d.products,
		IDGen:    d.ids,
		Rand:     bytes.NewReader(make([]byte, _keyBytes)),
		Now:      func() time.Time { return _now },
	})
	return c, d
}

func TestNew_Defaults(t *testing.T) {
	c := New(Params{}).(*controller)
	assert.Equal(t, rand.Reader, c.rand)
	assert.WithinDuration(t, time.Now(), c.now(), time.Second)
}

func TestCreateProductAPIKey(t *testing.T) {
	ctx := context.Background()
	c, d := newController(t)
	gomock.InOrder(
		d.ids.EXPECT().NextID().Return(int64(1)),
		d.ids.EXPECT().NextID().Return(int64(2)),
	)
	d.products.EXPECT().FindOrCreateProduct(ctx, model.Product{ID: 1, Name: "mesher"}).
		Return(model.Product{ID: 7, Name: "mesher"}, nil)
	stored := model.ProductAPIKey{
		ID: 2, CreatedAt: _now, ProductID: 7, Prefix: KeyPrefix + "AAAAAAAA", KeyHash: hashKey(_key),
	}
	d.products.EXPECT().CreateProductAPIKey(ctx, stored).Return(stored, nil)

	rs, err := c.CreateProductAPIKey(ctx, &entity.CreateProductAPIKeyRequest{ProductName: "mesher"})
	require.NoError(t, err)
	assert.Equal(t, _key, rs.Key)
	assert.Equal(t, entity.Product{ID: 7, Name: "mesher"}, rs.Product)
	assert.Equal(t, entity.ProductAPIKey{
		ID: 2, ProductID: 7, Prefix: KeyPrefix + "AAAAAAAA", KeyHash: hashKey(_key), CreatedAt: _now,
	}, rs.APIKey)
	assert.Len(t, hashKey(_key), 64)
}

func TestCreateProductAPIKey_RandomKeys(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	products := repomocks.NewMockProductRepository(ctrl)
	ids := idgenmocks.NewMockService(ctrl)
	ids.EXPECT().NextID().Return(int64(1)).AnyTimes()
	products.EXPECT().FindOrCreateProduct(ctx, gomock.Any()).Return(model.Product{ID: 1}, nil).Times(2)
	products.EXPECT().CreateProductAPIKey(ctx, gomock.Any()).DoAndReturn(
		func(_ context.Context, k model.ProductAPIKey) (model.ProductAPIKey, error) { return k, nil }).Times(2)
	c := New(Params{Products: products, IDGen: ids})

	a, err := c.CreateProductAPIKey(ctx, &entity.CreateProductAPIKeyRequest{ProductName: "mesher"})
	require.NoError(t, err)
	b, err := c.CreateProductAPIKey(ctx, &entity.CreateProductAPIKeyRequest{ProductName: "mesher"})
	require.NoError(t, err)
	assert.NotEqual(t, a.Key, b.Key)
	assert.Len(t, a.Key, len(KeyPrefix)+43)
}

func TestCreateProductAPIKey_InvalidName(t *testing.T) {
	for _, name := range []string{"", "Mesher", "-mesher", "me sher", "mesher/x", strings.Repeat("a", 65)} {
		c, _ := newController(t)
		_, err := c.CreateProductAPIKey(context.Background(), &entity.CreateProductAPIKeyRequest{ProductName: name})
		assert.ErrorIs(t, err, ErrInvalidProductName, name)
	}
}

func TestCreateProductAPIKey_Errors(t *testing.T) {
	ctx := context.Background()
	rq := &entity.CreateProductAPIKeyRequest{ProductName: "mesher"}

	t.Run("rand", func(t *testing.T) {
		c := New(Params{Rand: iotest.ErrReader(errBoom)})
		_, err := c.CreateProductAPIKey(ctx, rq)
		assert.ErrorIs(t, err, errBoom)
	})
	t.Run("product", func(t *testing.T) {
		c, d := newController(t)
		d.ids.EXPECT().NextID().Return(int64(1))
		d.products.EXPECT().FindOrCreateProduct(ctx, gomock.Any()).Return(model.Product{}, errBoom)
		_, err := c.CreateProductAPIKey(ctx, rq)
		assert.ErrorIs(t, err, errBoom)
	})
	t.Run("key", func(t *testing.T) {
		c, d := newController(t)
		d.ids.EXPECT().NextID().Return(int64(1)).Times(2)
		d.products.EXPECT().FindOrCreateProduct(ctx, gomock.Any()).Return(model.Product{ID: 1}, nil)
		d.products.EXPECT().CreateProductAPIKey(ctx, gomock.Any()).Return(model.ProductAPIKey{}, errBoom)
		_, err := c.CreateProductAPIKey(ctx, rq)
		assert.ErrorIs(t, err, errBoom)
	})
}

func TestRevokeProductAPIKey(t *testing.T) {
	ctx := context.Background()
	rq := &entity.RevokeProductAPIKeyRequest{ProductName: "mesher", KeyID: 2}

	t.Run("ok", func(t *testing.T) {
		c, d := newController(t)
		d.products.EXPECT().FindProductByName(ctx, "mesher").Return(model.Product{ID: 7}, nil)
		d.products.EXPECT().RevokeProductAPIKey(ctx, int64(7), int64(2), _now).Return(nil)
		rs, err := c.RevokeProductAPIKey(ctx, rq)
		require.NoError(t, err)
		assert.NotNil(t, rs)
	})
	t.Run("unknown product", func(t *testing.T) {
		c, d := newController(t)
		d.products.EXPECT().FindProductByName(ctx, "mesher").Return(model.Product{}, repository.ErrNotFound)
		_, err := c.RevokeProductAPIKey(ctx, rq)
		assert.ErrorIs(t, err, ErrProductNotFound)
	})
	t.Run("find error", func(t *testing.T) {
		c, d := newController(t)
		d.products.EXPECT().FindProductByName(ctx, "mesher").Return(model.Product{}, errBoom)
		_, err := c.RevokeProductAPIKey(ctx, rq)
		assert.ErrorIs(t, err, errBoom)
	})
	t.Run("unknown key", func(t *testing.T) {
		c, d := newController(t)
		d.products.EXPECT().FindProductByName(ctx, "mesher").Return(model.Product{ID: 7}, nil)
		d.products.EXPECT().RevokeProductAPIKey(ctx, int64(7), int64(2), _now).Return(repository.ErrNotFound)
		_, err := c.RevokeProductAPIKey(ctx, rq)
		assert.ErrorIs(t, err, ErrKeyNotFound)
	})
	t.Run("revoke error", func(t *testing.T) {
		c, d := newController(t)
		d.products.EXPECT().FindProductByName(ctx, "mesher").Return(model.Product{ID: 7}, nil)
		d.products.EXPECT().RevokeProductAPIKey(ctx, int64(7), int64(2), _now).Return(errBoom)
		_, err := c.RevokeProductAPIKey(ctx, rq)
		assert.ErrorIs(t, err, errBoom)
	})
}

func TestAuthenticateProduct(t *testing.T) {
	ctx := context.Background()

	t.Run("ok", func(t *testing.T) {
		c, d := newController(t)
		d.products.EXPECT().FindProductByActiveKeyHash(ctx, hashKey(_key)).Return(model.Product{ID: 7, Name: "mesher"}, nil)
		rs, err := c.AuthenticateProduct(ctx, &entity.AuthenticateProductRequest{Key: _key})
		require.NoError(t, err)
		assert.Equal(t, entity.Product{ID: 7, Name: "mesher"}, rs.Product)
	})
	t.Run("not a key", func(t *testing.T) {
		c, _ := newController(t)
		_, err := c.AuthenticateProduct(ctx, &entity.AuthenticateProductRequest{Key: "session-token"})
		assert.ErrorIs(t, err, ErrInvalidKey)
	})
	t.Run("unknown or revoked", func(t *testing.T) {
		c, d := newController(t)
		d.products.EXPECT().FindProductByActiveKeyHash(ctx, hashKey(_key)).Return(model.Product{}, repository.ErrNotFound)
		_, err := c.AuthenticateProduct(ctx, &entity.AuthenticateProductRequest{Key: _key})
		assert.ErrorIs(t, err, ErrInvalidKey)
	})
	t.Run("error", func(t *testing.T) {
		c, d := newController(t)
		d.products.EXPECT().FindProductByActiveKeyHash(ctx, hashKey(_key)).Return(model.Product{}, errBoom)
		_, err := c.AuthenticateProduct(ctx, &entity.AuthenticateProductRequest{Key: _key})
		assert.ErrorIs(t, err, errBoom)
		assert.NotErrorIs(t, err, ErrInvalidKey)
	})
}
