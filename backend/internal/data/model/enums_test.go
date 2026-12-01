// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestEnums_StoredValues pins the stored smallint of every enum value:
// each enum starts at its Invalid zero value, and a reordered or inserted
// constant would change rows already written.
func TestEnums_StoredValues(t *testing.T) {
	tests := []struct {
		name string
		got  []uint8
	}{
		{"BucketType", []uint8{uint8(BucketTypeInvalid), uint8(BucketTypeMonthly), uint8(BucketTypeGrant)}},
		{"EntryType", []uint8{
			uint8(EntryTypeInvalid), uint8(EntryTypeSpend), uint8(EntryTypeRefund), uint8(EntryTypeGrant),
			uint8(EntryTypeRenewal), uint8(EntryTypeLimit), uint8(EntryTypeExpiry), uint8(EntryTypeRefusal),
		}},
		{"ActorType", []uint8{uint8(ActorTypeInvalid), uint8(ActorTypeProduct), uint8(ActorTypeAdmin), uint8(ActorTypeScheduler)}},
		{"RefusalReason", []uint8{
			uint8(RefusalReasonInvalid), uint8(RefusalReasonOrgLimit), uint8(RefusalReasonUserLimit), uint8(RefusalReasonNoPlan),
		}},
		{"LimitScope", []uint8{uint8(LimitScopeInvalid), uint8(LimitScopeOrg), uint8(LimitScopeUser)}},
		{"WindowType", []uint8{uint8(WindowTypeInvalid), uint8(WindowTypeFixed), uint8(WindowTypeSession)}},
		{"PeriodUnit", []uint8{
			uint8(PeriodUnitInvalid), uint8(PeriodUnitHour), uint8(PeriodUnitDay), uint8(PeriodUnitWeek), uint8(PeriodUnitMonth),
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for want, got := range tt.got {
				assert.Equal(t, uint8(want), got)
			}
		})
	}
}
