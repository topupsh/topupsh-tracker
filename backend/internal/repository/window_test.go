// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package repository

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
)

func TestWindowBounds(t *testing.T) {
	utc := func(y int, m time.Month, d, h, mi, s int) time.Time { return time.Date(y, m, d, h, mi, s, 0, time.UTC) }
	ist := time.FixedZone("IST", 5*3600+1800)
	at := utc(2026, 11, 30, 13, 47, 12) // a Monday
	for name, tc := range map[string]struct {
		window     model.WindowType
		unit       model.PeriodUnit
		count      int32
		at         time.Time
		start, end time.Time
	}{
		"session 5h starts at the charge, to the second": {model.WindowTypeSession, model.PeriodUnitHour, 5, at.Add(400 * time.Millisecond), at, utc(2026, 11, 30, 18, 47, 12)},
		"session day":                {model.WindowTypeSession, model.PeriodUnitDay, 2, at, at, utc(2026, 12, 2, 13, 47, 12)},
		"session week":               {model.WindowTypeSession, model.PeriodUnitWeek, 1, at, at, utc(2026, 12, 7, 13, 47, 12)},
		"session month":              {model.WindowTypeSession, model.PeriodUnitMonth, 1, at, at, utc(2026, 12, 30, 13, 47, 12)},
		"session month clamps":       {model.WindowTypeSession, model.PeriodUnitMonth, 1, utc(2027, 1, 31, 9, 0, 0), utc(2027, 1, 31, 9, 0, 0), utc(2027, 2, 28, 9, 0, 0)},
		"session month leap clamps":  {model.WindowTypeSession, model.PeriodUnitMonth, 13, utc(2027, 1, 31, 9, 0, 0), utc(2027, 1, 31, 9, 0, 0), utc(2028, 2, 29, 9, 0, 0)},
		"session in another zone":    {model.WindowTypeSession, model.PeriodUnitHour, 1, at.In(ist), at, at.Add(time.Hour)},
		"fixed hour":                 {model.WindowTypeFixed, model.PeriodUnitHour, 1, at, utc(2026, 11, 30, 13, 0, 0), utc(2026, 11, 30, 14, 0, 0)},
		"fixed 5h counts from epoch": {model.WindowTypeFixed, model.PeriodUnitHour, 5, at, utc(2026, 11, 30, 12, 0, 0), utc(2026, 11, 30, 17, 0, 0)}, // hour 498901 since the epoch
		"fixed day":                  {model.WindowTypeFixed, model.PeriodUnitDay, 1, at.In(ist), utc(2026, 11, 30, 0, 0, 0), utc(2026, 12, 1, 0, 0, 0)},
		"fixed week starts monday":   {model.WindowTypeFixed, model.PeriodUnitWeek, 1, utc(2026, 12, 6, 23, 59, 59), utc(2026, 11, 30, 0, 0, 0), utc(2026, 12, 7, 0, 0, 0)},
		"fixed week on monday":       {model.WindowTypeFixed, model.PeriodUnitWeek, 1, utc(2026, 11, 30, 0, 0, 0), utc(2026, 11, 30, 0, 0, 0), utc(2026, 12, 7, 0, 0, 0)},
		"fixed month":                {model.WindowTypeFixed, model.PeriodUnitMonth, 1, at, utc(2026, 11, 1, 0, 0, 0), utc(2026, 12, 1, 0, 0, 0)},
		"fixed quarter":              {model.WindowTypeFixed, model.PeriodUnitMonth, 3, at, utc(2026, 10, 1, 0, 0, 0), utc(2027, 1, 1, 0, 0, 0)},
		"fixed year":                 {model.WindowTypeFixed, model.PeriodUnitMonth, 12, utc(2026, 1, 1, 0, 0, 0), utc(2026, 1, 1, 0, 0, 0), utc(2027, 1, 1, 0, 0, 0)},
		"fixed before the epoch":     {model.WindowTypeFixed, model.PeriodUnitDay, 1, utc(1969, 12, 31, 12, 0, 0), utc(1969, 12, 31, 0, 0, 0), utc(1970, 1, 1, 0, 0, 0)},
		"fixed week before monday 0": {model.WindowTypeFixed, model.PeriodUnitWeek, 1, utc(1970, 1, 1, 0, 0, 0), utc(1969, 12, 29, 0, 0, 0), utc(1970, 1, 5, 0, 0, 0)},
		"fixed month before epoch":   {model.WindowTypeFixed, model.PeriodUnitMonth, 3, utc(1969, 12, 15, 0, 0, 0), utc(1969, 10, 1, 0, 0, 0), utc(1970, 1, 1, 0, 0, 0)},
	} {
		t.Run(name, func(t *testing.T) {
			start, end := WindowBounds(model.PlanLimit{WindowType: tc.window, PeriodUnit: tc.unit, PeriodCount: tc.count}, tc.at)
			assert.Equal(t, tc.start, start)
			assert.Equal(t, tc.end, end)
			assert.Equal(t, time.UTC, start.Location())
		})
	}
}
