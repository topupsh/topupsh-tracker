// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest'
import { formatCredits, formatDateTime, limitLabel, parseCount, periodText, usedPercent, windowLabel } from '../src/utils/credits'

describe('credit helpers', () => {
  it('parseCount reads whole numbers of 0 or more', () => {
    expect(parseCount(' 42 ')).toBe(42)
    expect(parseCount('0')).toBe(0)
    expect(parseCount(5)).toBe(5)
    for (const bad of ['', '  ', undefined, null, '-1', '1.5', 'x']) expect(parseCount(bad)).toBeUndefined()
  })

  it('names windows and limits', () => {
    expect(periodText({ unit: 'week', count: 1 })).toBe('1 week')
    expect(periodText({ unit: 'hour', count: 5 })).toBe('5 hours')
    expect(windowLabel({ window: 'fixed', unit: 'week', count: 1 })).toBe('Weekly')
    expect(windowLabel({ window: 'fixed', unit: 'month', count: 1 })).toBe('Monthly')
    expect(windowLabel({ window: 'fixed', unit: 'hour', count: 5 })).toBe('Every 5 hours')
    expect(windowLabel({ window: 'session', unit: 'hour', count: 5 })).toBe('5-hour session')
    expect(limitLabel({ scope: 'org', window: 'fixed', unit: 'day', count: 1, credits: 1000 })).toBe('Org · Daily · 1,000')
    expect(limitLabel({ scope: 'user', window: 'session', unit: 'hour', count: 5, credits: 20 })).toBe('User · 5-hour session · 20')
  })

  it('usedPercent fills a bar, a 0 credit window full', () => {
    expect(usedPercent({ credits: 200, used: 85 })).toBe(43)
    expect(usedPercent({ credits: 10, used: 20 })).toBe(100)
    expect(usedPercent({ credits: 0, used: 0 })).toBe(100)
  })

  it('formats credits and times', () => {
    expect(formatCredits(1234567)).toBe('1,234,567')
    expect(formatDateTime('2026-11-21T12:00:00Z')).toContain('2026')
  })
})
