// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package model

// Models are the models the database is migrated to.
func Models() []any {
	return []any{
		&User{}, &Product{}, &ProductAPIKey{}, &ExternalIDMapping{}, &OperationMapping{},
		&Plan{}, &PlanLimit{}, &PlanAssignment{}, &WindowUsage{}, &WindowSpend{},
		&CreditBucket{}, &ChargeSpend{}, &LedgerEntry{},
	}
}
