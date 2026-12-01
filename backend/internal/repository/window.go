// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package repository

import (
	"time"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
)

// _epochMonday is the first Monday after the Unix epoch: fixed weekly
// windows are counted from it.
var _epochMonday = time.Date(1970, 1, 5, 0, 0, 0, 0, time.UTC)

// WindowBounds returns when the window of l that at falls in starts and
// resets. A fixed window is the calendar period holding at; a session
// window is one that starts at at, to the second.
func WindowBounds(l model.PlanLimit, at time.Time) (time.Time, time.Time) {
	at = at.UTC()
	n := int64(l.PeriodCount)
	if l.WindowType == model.WindowTypeSession {
		start := at.Truncate(time.Second)
		return start, addPeriods(start, l.PeriodUnit, n)
	}
	var start time.Time
	switch l.PeriodUnit {
	case model.PeriodUnitMonth:
		months := int64(at.Year()-1970)*12 + int64(at.Month()-1)
		months -= mod(months, n)
		start = time.Date(1970, time.Month(months+1), 1, 0, 0, 0, 0, time.UTC)
	case model.PeriodUnitWeek:
		start = alignFrom(_epochMonday, at, 7*24*time.Hour*time.Duration(n))
	default:
		start = alignFrom(time.Unix(0, 0).UTC(), at, unitDuration(l.PeriodUnit)*time.Duration(n))
	}
	return start, addPeriods(start, l.PeriodUnit, n)
}

// addPeriods adds n units to t. A month added to a day the later month
// lacks clamps to that month's last day.
func addPeriods(t time.Time, unit model.PeriodUnit, n int64) time.Time {
	if unit != model.PeriodUnitMonth {
		return t.Add(unitDuration(unit) * time.Duration(n))
	}
	y, m, d := t.Date()
	first := time.Date(y, m+time.Month(n), 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(d, last)-1)
}

// unitDuration is the length of a unit other than a month.
func unitDuration(unit model.PeriodUnit) time.Duration {
	switch unit {
	case model.PeriodUnitDay:
		return 24 * time.Hour
	case model.PeriodUnitWeek:
		return 7 * 24 * time.Hour
	default:
		return time.Hour
	}
}

// alignFrom is the start of the period of length d, counted from origin,
// that t falls in.
func alignFrom(origin, t time.Time, d time.Duration) time.Time {
	offset := t.Sub(origin)
	return origin.Add(offset - time.Duration(mod(int64(offset), int64(d))))
}

// mod is a modulo that is never negative, for times before the origin.
func mod(a, n int64) int64 {
	return (a%n + n) % n
}
