// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package repository

//go:generate mockgen -source=balance.go -destination=mocks/balance.go -package=mocks

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
)

type (
	// BalanceRepository reads balances and the ledger without changing
	// anything.
	BalanceRepository interface {
		// GetBalance returns what a user of a product's org holds at at,
		// read in one transaction. It returns ErrNotFound for an unknown
		// product.
		GetBalance(ctx context.Context, productID int64, orgID, userID string, at time.Time) (Balance, error)
		// ListLedgerEntries returns the entries f matches, newest first.
		ListLedgerEntries(ctx context.Context, f LedgerFilter) ([]LedgerRow, error)
	}

	// Balance is a user's plans, windows and grants at one time.
	Balance struct {
		Product model.Product
		Plans   SubjectPlans
		// Windows are the limits that apply to the user, org limits
		// first, with their windows.
		Windows []LimitWindow
		// Buckets are the user's unexpired buckets, oldest first.
		Buckets []model.CreditBucket
	}

	// LedgerFilter picks ledger entries; zero fields match everything.
	LedgerFilter struct {
		ProductID int64
		OrgID     string
		UserID    string
		// BeforeID keeps entries older than the entry with this ID.
		BeforeID int64
		Limit    int
	}

	// LedgerRow is a ledger entry with its product's name, and its OrgID
	// and UserID set.
	LedgerRow struct {
		model.LedgerEntry `gorm:"embedded"`
		ProductName       string
		// ExternalOrgID, ExternalUserID and ExternalOperation are read
		// from the entry's mappings and copied to LedgerEntry.
		ExternalOrgID     string
		ExternalUserID    string
		ExternalOperation string
	}

	balanceRepository struct {
		db *gorm.DB
	}
)

// NewBalanceRepository returns a GORM-backed balance repository.
func NewBalanceRepository(db *gorm.DB) BalanceRepository {
	return &balanceRepository{db: db}
}

func (r *balanceRepository) GetBalance(ctx context.Context, productID int64, orgID, userID string, at time.Time) (Balance, error) {
	var b Balance
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		if b.Product, err = findProduct(tx, productID); err != nil {
			return err
		}
		org, user := OrgMappingID(productID, orgID), UserMappingID(productID, orgID, userID)
		if b.Plans, err = subjectPlans(tx, b.Product, org, user); err != nil {
			return err
		}
		if b.Windows, err = limitWindows(tx, productID, org, user, b.Plans.Limits(), at); err != nil {
			return err
		}
		return tx.Where("product_id = ? AND org_mapping_id = ? AND user_mapping_id = ? AND expires_at > ?",
			productID, OrgMappingID(productID, orgID), UserMappingID(productID, orgID, userID), at).
			Order("created_at, id").Find(&b.Buckets).Error
	})
	if err != nil {
		return Balance{}, err
	}
	for i := range b.Buckets {
		b.Buckets[i].OrgID, b.Buckets[i].UserID = orgID, userID
	}
	return b, nil
}

func (r *balanceRepository) ListLedgerEntries(ctx context.Context, f LedgerFilter) ([]LedgerRow, error) {
	q := r.db.WithContext(ctx).Model(&model.LedgerEntry{}).
		Select(`ledger_entries.*, products.name AS product_name, m.org_id AS external_org_id, m.user_id AS external_user_id,
			COALESCE(o.operation, '') AS external_operation`).
		Joins("JOIN products ON products.id = ledger_entries.product_id").
		Joins("JOIN external_id_mappings m ON m.mapping_id = ledger_entries.user_mapping_id AND m.product_id = ledger_entries.product_id AND m.user_id <> ''").
		Joins("LEFT JOIN operation_mappings o ON o.product_id = ledger_entries.product_id AND o.mapping_id = ledger_entries.operation_mapping_id").
		// A refused charge changed no balance.
		Where("ledger_entries.entry_type <> ?", model.EntryTypeRefusal)
	switch {
	case f.ProductID != 0:
		// The mapping IDs are known: use the entries' index.
		q = q.Where("ledger_entries.product_id = ?", f.ProductID)
		if f.UserID != "" {
			q = q.Where("ledger_entries.org_mapping_id = ? AND ledger_entries.user_mapping_id = ?",
				OrgMappingID(f.ProductID, f.OrgID), UserMappingID(f.ProductID, f.OrgID, f.UserID))
		} else if f.OrgID != "" {
			q = q.Where("ledger_entries.org_mapping_id = ?", OrgMappingID(f.ProductID, f.OrgID))
		}
	case f.OrgID != "":
		// Across products an org has a mapping ID per product.
		q = q.Where("m.org_id = ?", f.OrgID)
		if f.UserID != "" {
			q = q.Where("m.user_id = ?", f.UserID)
		}
	}
	if f.BeforeID != 0 {
		q = q.Where("ledger_entries.id < ?", f.BeforeID)
	}
	var rows []LedgerRow
	if err := q.Order("ledger_entries.id DESC").Limit(f.Limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].OrgID, rows[i].UserID, rows[i].Operation = rows[i].ExternalOrgID, rows[i].ExternalUserID, rows[i].ExternalOperation
	}
	return rows, nil
}

func findProduct(q *gorm.DB, id int64) (model.Product, error) {
	var s model.Product
	err := q.First(&s, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Product{}, ErrNotFound
	}
	return s, err
}

// limitWindows returns limits with their windows open at at for a user of
// an org, by their mapping IDs.
func limitWindows(q *gorm.DB, productID, org, user int64, limits []model.PlanLimit, at time.Time) ([]LimitWindow, error) {
	windows := make([]LimitWindow, 0, len(limits))
	for _, l := range limits {
		w, err := currentWindow(q, productID, org, user, l, at)
		if err != nil {
			return nil, err
		}
		windows = append(windows, LimitWindow{Limit: l, Usage: w})
	}
	return windows, nil
}
