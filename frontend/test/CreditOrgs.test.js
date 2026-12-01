// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('../src/api', () => ({ listOrgUsage: vi.fn(), listPlans: vi.fn(), assignPlan: vi.fn() }))

import CreditOrgs from '../src/components/CreditOrgs.vue'
import { assignPlan, listOrgUsage, listPlans } from '../src/api'
import { useToasts } from '../src/composables/useToasts'

const month = (used, credits) => ({
  scope: 'org', window: 'fixed', unit: 'month', count: 1, credits, used, remaining: Math.max(credits - used, 0),
  startedAt: '2026-11-01T00:00:00Z', resetsAt: '2026-12-01T00:00:00Z',
})
const ORGS = [
  { org: 'acme', plan: 'team', custom: true, windows: [month(425, 1000)] },
  { org: 'initech', plan: 'free', custom: false, windows: [] },
  { org: 'umbrella', plan: null, custom: false, windows: [] },
]
const PLANS = [{ name: 'free', limits: [] }, { name: 'team', limits: [] }]

async function mountOrgs(orgs = ORGS) {
  listOrgUsage.mockResolvedValue(orgs)
  listPlans.mockResolvedValue(PLANS)
  const wrapper = mount(CreditOrgs, { props: { service: 'mesher' } })
  await flushPromises()
  return wrapper
}

const toasts = () => useToasts().toasts.value.map((t) => t.message)

describe('CreditOrgs', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    useToasts().toasts.value = []
  })

  it('lists orgs with their plans and org windows', async () => {
    listOrgUsage.mockReturnValueOnce(new Promise(() => {}))
    listPlans.mockResolvedValueOnce([])
    expect(mount(CreditOrgs, { props: { service: 'mesher' } }).find('[data-test="orgs-loading"]').exists()).toBe(true)

    const wrapper = await mountOrgs()
    expect(listOrgUsage).toHaveBeenCalledWith('mesher')
    expect(listPlans).toHaveBeenCalledWith('mesher')
    const acme = wrapper.find('[data-test="org-acme"]')
    expect(acme.text()).toContain('team')
    expect(acme.text()).not.toContain('Default')
    expect(acme.text()).toContain('Monthly')
    expect(acme.text()).toContain('425 / 1,000')
    expect(acme.find('[data-test="window-bar"]').attributes('style')).toContain('width: 43%')
    const initech = wrapper.find('[data-test="org-initech"]')
    expect(initech.text()).toContain('Default')
    expect(initech.text()).toContain('No org limits')
    expect(wrapper.find('[data-test="org-umbrella"]').text()).toContain('No plan')
    expect(wrapper.find('[data-test="org-umbrella"]').text()).toContain('Grants only')
    expect(wrapper.findAll('[data-test="org-plan-plan"] option').map((o) => o.text())).toEqual(['The default plan', 'free', 'team'])
  })

  it('says when there are no orgs and reports a failed load', async () => {
    const wrapper = await mountOrgs([])
    expect(wrapper.find('[data-test="orgs-empty"]').exists()).toBe(true)

    const err = new Error('boom')
    listOrgUsage.mockRejectedValueOnce(err)
    const failed = mount(CreditOrgs, { props: { service: 'mesher' } })
    await flushPromises()
    expect(failed.emitted('error')).toEqual([[err]])
  })

  it('changes an org plan from its row', async () => {
    const wrapper = await mountOrgs()
    expect(wrapper.find('[data-test="org-plan-save"]').attributes('disabled')).toBeDefined()
    await wrapper.find('[data-test="org-acme"]').trigger('click')
    expect(wrapper.find('[data-test="org-plan-org"]').element.value).toBe('acme')
    expect(wrapper.find('[data-test="org-plan-plan"]').element.value).toBe('team')
    await wrapper.find('[data-test="org-initech"]').trigger('click')
    expect(wrapper.find('[data-test="org-plan-plan"]').element.value).toBe('', 'an org on the default has no plan of its own')

    await wrapper.find('[data-test="org-plan-plan"]').setValue('team')
    assignPlan.mockResolvedValue({})
    await wrapper.find('[data-test="org-plan-form"]').trigger('submit')
    await flushPromises()
    expect(assignPlan).toHaveBeenCalledWith('mesher', { org: 'initech', user: '', plan: 'team' })
    expect(toasts()).toContain('Put initech on team')
    expect(wrapper.find('[data-test="org-plan-org"]').element.value).toBe('')
    expect(listOrgUsage).toHaveBeenCalledTimes(2)

    await wrapper.find('[data-test="org-acme"]').trigger('click')
    await wrapper.find('[data-test="org-plan-plan"]').setValue('')
    await wrapper.find('[data-test="org-plan-form"]').trigger('submit')
    await flushPromises()
    expect(assignPlan).toHaveBeenLastCalledWith('mesher', { org: 'acme', user: '', plan: '' })
    expect(toasts()).toContain('Took acme off their own plan')
  })

  it('puts one user on a plan and reports a failed save', async () => {
    const wrapper = await mountOrgs()
    await wrapper.find('[data-test="org-plan-org"]').setValue(' acme ')
    await wrapper.find('[data-test="org-plan-user"]').setValue(' bob ')
    expect(wrapper.find('[data-test="org-plan-plan"] option').text()).toBe("The org's plan")
    await wrapper.find('[data-test="org-plan-plan"]').setValue('free')
    assignPlan.mockResolvedValueOnce({})
    await wrapper.find('[data-test="org-plan-form"]').trigger('submit')
    await flushPromises()
    expect(assignPlan).toHaveBeenCalledWith('mesher', { org: 'acme', user: 'bob', plan: 'free' })
    expect(toasts()).toContain('Put bob of acme on free')

    await wrapper.find('[data-test="org-plan-org"]').setValue('acme')
    const err = new Error('plan not found')
    assignPlan.mockRejectedValueOnce(err)
    await wrapper.find('[data-test="org-plan-form"]').trigger('submit')
    await flushPromises()
    expect(wrapper.emitted('error')).toEqual([[err]])
    expect(wrapper.find('[data-test="org-plan-org"]').element.value).toBe('acme')
  })
})
