// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package repository

import (
	"github.com/cespare/xxhash/v2"
	"github.com/mustafaturan/monoflake"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
)

// OrgMappingID is the mapping ID of a product's org: the xxhash64 of the
// product's base62 ID and the org, NUL-separated.
func OrgMappingID(productID int64, orgID string) int64 {
	return mappingID(productID, orgID)
}

// UserMappingID is the mapping ID of a user of a product's org: the
// xxhash64 of the product's base62 ID, the org and the user, NUL-separated.
func UserMappingID(productID int64, orgID, userID string) int64 {
	return mappingID(productID, orgID, userID)
}

// OperationMappingID is the mapping ID of a product's operation: the
// xxhash64 of the product's base62 ID and the operation, NUL-separated.
func OperationMappingID(productID int64, operation string) int64 {
	return mappingID(productID, operation)
}

func mappingID(productID int64, parts ...string) int64 {
	d := xxhash.New()
	_, _ = d.WriteString(monoflake.ID(productID).String())
	for _, p := range parts {
		_, _ = d.WriteString("\x00")
		_, _ = d.WriteString(p)
	}
	return int64(d.Sum64()) //nolint:gosec // the hash's bits, sign included
}

// mapOrg stores the mapping of a product's org unless it is stored, and
// returns its mapping ID.
func mapOrg(tx *gorm.DB, nextID func() int64, productID int64, orgID string) (int64, error) {
	return mapIDs(tx, nextID, model.ExternalIDMapping{ProductID: productID, OrgID: orgID, MappingID: OrgMappingID(productID, orgID)})
}

// mapUser stores the mappings of a user and its org unless they are
// stored, and returns their mapping IDs.
func mapUser(tx *gorm.DB, nextID func() int64, productID int64, orgID, userID string) (int64, int64, error) {
	org, err := mapOrg(tx, nextID, productID, orgID)
	if err != nil {
		return 0, 0, err
	}
	user, err := mapIDs(tx, nextID, model.ExternalIDMapping{
		ProductID: productID, OrgID: orgID, UserID: userID, MappingID: UserMappingID(productID, orgID, userID),
	})
	return org, user, err
}

// mapIDs stores m unless its product, org and user, or its product and
// mapping ID, are stored, and returns its mapping ID.
func mapIDs(tx *gorm.DB, nextID func() int64, m model.ExternalIDMapping) (int64, error) {
	m.ID = nextID()
	return m.MappingID, tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&m).Error
}

// mapOperation stores the mapping of a product's operation unless its
// mapping ID is stored, and returns the mapping ID; 0 for no operation.
// An operation that hashes like a stored one shares its mapping.
func mapOperation(tx *gorm.DB, nextID func() int64, productID int64, operation string) (int64, error) {
	if operation == "" {
		return 0, nil
	}
	m := model.OperationMapping{ID: nextID(), ProductID: productID, Operation: operation, MappingID: OperationMappingID(productID, operation)}
	return m.MappingID, tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&m).Error
}

// operationName returns the operation a product's mapping ID maps; "" for
// none.
func operationName(q *gorm.DB, productID, mappingID int64) (string, error) {
	var ops []string
	err := q.Model(&model.OperationMapping{}).Where("product_id = ? AND mapping_id = ?", productID, mappingID).
		Limit(1).Pluck("operation", &ops).Error
	if err != nil || len(ops) == 0 {
		return "", err
	}
	return ops[0], nil
}

// externalIDs returns the mappings of a product's mapping IDs, by mapping
// ID.
func externalIDs(q *gorm.DB, productID int64, ids []int64) (map[int64]model.ExternalIDMapping, error) {
	byID := make(map[int64]model.ExternalIDMapping, len(ids))
	if len(ids) == 0 {
		return byID, nil
	}
	var ms []model.ExternalIDMapping
	if err := q.Where("product_id = ? AND mapping_id IN ?", productID, ids).Find(&ms).Error; err != nil {
		return nil, err
	}
	for _, m := range ms {
		byID[m.MappingID] = m
	}
	return byID, nil
}
