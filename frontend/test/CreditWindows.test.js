// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CreditWindows from '../src/components/CreditWindows.vue'

const win = (extra) => ({ scope: 'user', window: 'fixed', unit: 'week', count: 1, credits: 100, used: 25, remaining: 75, startedAt: null, resetsAt: null, ...extra })

describe('CreditWindows', () => {
  it('shows each window with its use, a bar and when it resets', () => {
    const wrapper = mount(CreditWindows, {
      props: { windows: [win({ startedAt: '2026-11-30T00:00:00Z', resetsAt: '2026-12-07T00:00:00Z' }), win({ window: 'session', unit: 'hour', count: 5, used: 120, credits: 100 })] },
    })
    const [week, session] = wrapper.findAll('[data-test="window"]')
    expect(week.text()).toContain('Weekly')
    expect(week.text()).toContain('25 / 100')
    expect(week.attributes('title')).toContain('Resets')
    expect(week.find('[data-test="window-bar"]').attributes('style')).toContain('width: 25%')
    expect(week.find('.text-rose-600').exists()).toBe(false)
    expect(session.text()).toContain('5-hour session')
    expect(session.attributes('title')).toBe('Starts at the next charge')
    expect(session.find('.text-rose-600').text()).toBe('120')
    expect(session.find('[data-test="window-bar"]').classes()).toContain('bg-rose-500')
  })

  it('says when there are no windows', () => {
    expect(mount(CreditWindows, { props: { windows: [] } }).text()).toBe('No limits')
    expect(mount(CreditWindows, { props: { windows: [], empty: 'Grants only' } }).text()).toBe('Grants only')
  })
})
