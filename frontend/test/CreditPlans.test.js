// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('../src/api', () => ({ listPlans: vi.fn(), savePlan: vi.fn(), deletePlan: vi.fn() }))

import CreditPlans from '../src/components/CreditPlans.vue'
import { deletePlan, listPlans, savePlan } from '../src/api'
import { useToasts } from '../src/composables/useToasts'

const AT = '2026-11-30T12:00:00Z'
const PRO = {
  name: 'pro',
  limits: [
    { scope: 'user', window: 'session', unit: 'hour', count: 5, credits: 200 },
    { scope: 'user', window: 'fixed', unit: 'week', count: 1, credits: 2000 },
  ],
  createdAt: AT,
  updatedAt: AT,
}
const ULTRA = { name: 'ultra', limits: [], createdAt: AT, updatedAt: AT }

async function mountPlans(plans = [PRO, ULTRA]) {
  listPlans.mockResolvedValue(plans)
  const wrapper = mount(CreditPlans, { props: { product: 'mesher' }, attachTo: document.body })
  await flushPromises()
  return wrapper
}

const toasts = () => useToasts().toasts.value.map((t) => [t.type, t.message])
const errors = () => toasts().filter(([type]) => type === 'error')

describe('CreditPlans', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    useToasts().toasts.value = []
  })
  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('lists plans with their limits', async () => {
    listPlans.mockReturnValueOnce(new Promise(() => {}))
    expect(mount(CreditPlans, { props: { product: 'mesher' } }).find('[data-test="plans-loading"]').exists()).toBe(true)

    const wrapper = await mountPlans()
    expect(listPlans).toHaveBeenCalledWith('mesher')
    const pro = wrapper.find('[data-test="plan-pro"]')
    expect(pro.text()).toContain('User · 5-hour session · 200')
    expect(pro.text()).toContain('User · Weekly · 2,000')
    expect(wrapper.find('[data-test="plan-ultra"]').text()).toContain('Unlimited')
    expect(wrapper.find('[data-test="plan-unlimited"]').exists()).toBe(true)
  })

  it('says when there are no plans and reports a failed load', async () => {
    const wrapper = await mountPlans([])
    expect(wrapper.find('[data-test="plans-empty"]').exists()).toBe(true)

    const err = new Error('boom')
    listPlans.mockRejectedValueOnce(err)
    const failed = mount(CreditPlans, { props: { product: 'mesher' } })
    await flushPromises()
    expect(failed.emitted('error')).toEqual([[err]])
  })

  it('creates a plan with limits', async () => {
    const wrapper = await mountPlans()
    expect(wrapper.find('[data-test="plan-save"]').attributes('disabled')).toBeDefined()
    await wrapper.find('[data-test="plan-name"]').setValue(' max ')
    await wrapper.find('[data-test="limit-add"]').trigger('click')
    await wrapper.find('[data-test="limit-add"]').trigger('click')
    await wrapper.find('[data-test="limit-add"]').trigger('click')
    expect(wrapper.find('[data-test="limit-unit-0"]').element.value).toBe('week')
    await wrapper.find('[data-test="limit-credits-0"]').setValue('500')
    await wrapper.find('[data-test="limit-count-0"]').setValue('5')
    await wrapper.find('[data-test="limit-unit-0"]').setValue('hour')
    await wrapper.find('[data-test="limit-window-0"]').setValue('session')
    await wrapper.find('[data-test="limit-scope-1"]').setValue('org')
    await wrapper.find('[data-test="limit-credits-1"]').setValue('0')
    await wrapper.find('[data-test="limit-remove-2"]').trigger('click')
    expect(wrapper.find('[data-test="plan-limit-2"]').exists()).toBe(false)

    savePlan.mockResolvedValueOnce({})
    await wrapper.find('[data-test="plan-form"]').trigger('submit')
    await flushPromises()
    expect(savePlan).toHaveBeenCalledWith('mesher', 'max', [
      { scope: 'user', window: 'session', unit: 'hour', count: 5, credits: 500 },
      { scope: 'org', window: 'fixed', unit: 'week', count: 1, credits: 0 },
    ])
    expect(toasts()).toContainEqual(['success', 'Saved the max plan'])
    expect(wrapper.find('[data-test="plan-name"]').element.value).toBe('')
    expect(wrapper.find('[data-test="plan-limits"]').exists()).toBe(false)
    expect(listPlans).toHaveBeenCalledTimes(2)
  })

  it('stops at the most limits a plan may have', async () => {
    const wrapper = await mountPlans()
    for (let i = 0; i < 16; i++) await wrapper.find('[data-test="limit-add"]').trigger('click')
    expect(wrapper.find('[data-test="limit-add"]').attributes('disabled')).toBeDefined()
  })

  it('edits a plan, keeping its name, and cancels', async () => {
    const wrapper = await mountPlans()
    await wrapper.find('[data-test="plan-edit-pro"]').trigger('click')
    expect(wrapper.find('[data-test="plan-form"] h2').text()).toBe('Edit pro')
    expect(wrapper.find('[data-test="plan-name"]').attributes('readonly')).toBeDefined()
    expect(wrapper.find('[data-test="limit-credits-0"]').element.value).toBe('200')
    expect(wrapper.find('[data-test="limit-window-0"]').element.value).toBe('session')
    expect(wrapper.find('[data-test="limit-count-1"]').element.value).toBe('1')

    await wrapper.find('[data-test="limit-credits-1"]').setValue('3000')
    savePlan.mockResolvedValueOnce({})
    await wrapper.find('[data-test="plan-form"]').trigger('submit')
    await flushPromises()
    expect(savePlan).toHaveBeenCalledWith('mesher', 'pro', [PRO.limits[0], { ...PRO.limits[1], credits: 3000 }])
    expect(wrapper.find('[data-test="plan-form"] h2').text()).toBe('New plan')

    await wrapper.find('[data-test="plan-edit-ultra"]').trigger('click')
    await wrapper.find('[data-test="plan-cancel"]').trigger('click')
    expect(wrapper.find('[data-test="plan-name"]').element.value).toBe('')
    expect(wrapper.find('[data-test="plan-cancel"]').exists()).toBe(false)
  })

  it('checks the name and limits and reports a failed save', async () => {
    const wrapper = await mountPlans()
    await wrapper.find('[data-test="plan-name"]').setValue('no spaces')
    await wrapper.find('[data-test="plan-form"]').trigger('submit')
    expect(errors()).toHaveLength(1)

    await wrapper.find('[data-test="plan-name"]').setValue('pro')
    await wrapper.find('[data-test="limit-add"]').trigger('click')
    for (const [credits, count] of [['', '1'], ['1.5', '1'], ['1', '0'], ['1', '1001'], ['1', 'x']]) {
      useToasts().toasts.value = []
      await wrapper.find('[data-test="limit-credits-0"]').setValue(credits)
      await wrapper.find('[data-test="limit-count-0"]').setValue(count)
      await wrapper.find('[data-test="plan-form"]').trigger('submit')
      expect(errors(), `${credits} every ${count}`).toHaveLength(1)
    }
    expect(savePlan).not.toHaveBeenCalled()

    await wrapper.find('[data-test="limit-credits-0"]').setValue('1')
    await wrapper.find('[data-test="limit-count-0"]').setValue('1000')
    const err = new Error('duplicate limit')
    savePlan.mockRejectedValueOnce(err)
    await wrapper.find('[data-test="plan-form"]').trigger('submit')
    await flushPromises()
    expect(wrapper.emitted('error')).toEqual([[err]])
    expect(wrapper.find('[data-test="plan-name"]').element.value).toBe('pro')
  })

  it('deletes a plan after asking, and reports a plan in use', async () => {
    const wrapper = await mountPlans()
    await wrapper.find('[data-test="plan-edit-ultra"]').trigger('click')
    await wrapper.find('[data-test="plan-delete-ultra"]').trigger('click')
    expect(document.body.textContent).toContain('ultra goes away for mesher')
    deletePlan.mockResolvedValueOnce()
    await wrapper.findComponent({ name: 'DeleteModal' }).vm.$emit('confirm')
    await flushPromises()
    expect(deletePlan).toHaveBeenCalledWith('mesher', 'ultra')
    expect(toasts()).toContainEqual(['success', 'Deleted the ultra plan'])
    expect(wrapper.find('[data-test="plan-name"]').element.value).toBe('', 'the deleted plan is no longer edited')
    expect(wrapper.findComponent({ name: 'DeleteModal' }).props('open')).toBe(false)

    await wrapper.find('[data-test="plan-edit-pro"]').trigger('click')
    await wrapper.find('[data-test="plan-delete-ultra"]').trigger('click')
    deletePlan.mockResolvedValueOnce()
    await wrapper.findComponent({ name: 'DeleteModal' }).vm.$emit('confirm')
    await flushPromises()
    expect(wrapper.find('[data-test="plan-name"]').element.value).toBe('pro', 'another plan stays in the form')

    await wrapper.find('[data-test="plan-delete-pro"]').trigger('click')
    const err = new Error('plan is in use')
    deletePlan.mockRejectedValueOnce(err)
    await wrapper.findComponent({ name: 'DeleteModal' }).vm.$emit('confirm')
    await flushPromises()
    expect(wrapper.emitted('error')).toEqual([[err]])
    expect(wrapper.findComponent({ name: 'DeleteModal' }).props('open')).toBe(false)

    await wrapper.find('[data-test="plan-delete-pro"]').trigger('click')
    await wrapper.findComponent({ name: 'DeleteModal' }).vm.$emit('cancel')
    expect(wrapper.findComponent({ name: 'DeleteModal' }).props('open')).toBe(false)
    expect(deletePlan).toHaveBeenCalledTimes(3)
  })
})
