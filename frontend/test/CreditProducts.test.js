// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('../src/api', () => ({
  listProducts: vi.fn(),
  createProductKey: vi.fn(),
  revokeProductKey: vi.fn(),
  setProductEnabled: vi.fn(),
  setProductDefaults: vi.fn(),
}))

import CreditProducts from '../src/components/CreditProducts.vue'
import { createProductKey, listProducts, revokeProductKey, setProductDefaults, setProductEnabled } from '../src/api'
import { useToasts } from '../src/composables/useToasts'

const AT = '2026-11-21T12:00:00Z'
const mesher = (extra = {}) => ({
  name: 'mesher',
  enabled: false,
  defaultPlan: 'pro',
  plans: [{ name: 'free', limits: [] }, { name: 'pro', limits: [] }],
  createdAt: AT,
  apiKeys: [
    { id: 'k2', product: 'mesher', prefix: 'tpk_new', createdAt: AT },
    { id: 'k1', product: 'mesher', prefix: 'tpk_old', createdAt: AT, revokedAt: AT },
  ],
  ...extra,
})
const tmphost = () => ({ name: 'tmphost', enabled: true, defaultPlan: null, plans: [], createdAt: AT, apiKeys: [] })

async function mountProducts(products = [mesher(), tmphost()]) {
  listProducts.mockResolvedValue(products)
  const wrapper = mount(CreditProducts, { attachTo: document.body })
  await flushPromises()
  return wrapper
}

const toasts = () => useToasts().toasts.value.map((t) => [t.type, t.message])

describe('CreditProducts', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    useToasts().toasts.value = []
  })
  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('lists products with their switch, defaults and keys', async () => {
    listProducts.mockReturnValueOnce(new Promise(() => {}))
    const loading = mount(CreditProducts)
    expect(loading.find('[data-test="products-loading"]').exists()).toBe(true)

    const wrapper = await mountProducts()
    const m = wrapper.find('[data-test="product-mesher"]')
    expect(m.text()).toContain('Limiting off')
    expect(wrapper.find('[data-test="product-switch-mesher"]').attributes('aria-checked')).toBe('false')
    expect(wrapper.find('[data-test="product-switch-tmphost"]').attributes('aria-checked')).toBe('true')
    expect(wrapper.find('[data-test="defaults-plan-mesher"]').element.value).toBe('pro')
    expect(wrapper.findAll('[data-test="defaults-plan-mesher"] option').map((o) => o.text())).toEqual(['No default plan', 'free', 'pro'])
    expect(wrapper.find('[data-test="defaults-plan-tmphost"]').element.value).toBe('')
    expect(wrapper.find('[data-test="key-k2"]').text()).toContain('tpk_new…')
    expect(wrapper.find('[data-test="key-revoke-k2"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="key-k1"]').text()).toContain('revoked')
    expect(wrapper.find('[data-test="key-revoke-k1"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="product-tmphost"]').text()).toContain('No keys.')
  })

  it('says when there are no products', async () => {
    const wrapper = await mountProducts([])
    expect(wrapper.find('[data-test="products-empty"]').exists()).toBe(true)
  })

  it('reports a failed load', async () => {
    const err = new Error('boom')
    listProducts.mockRejectedValueOnce(err)
    const wrapper = mount(CreditProducts)
    await flushPromises()
    expect(wrapper.emitted('error')).toEqual([[err]])
  })

  it('switches limiting on and off', async () => {
    const wrapper = await mountProducts()
    setProductEnabled.mockResolvedValueOnce({ name: 'mesher', enabled: true })
    await wrapper.find('[data-test="product-switch-mesher"]').trigger('click')
    await flushPromises()
    expect(setProductEnabled).toHaveBeenCalledWith('mesher', true)
    expect(wrapper.find('[data-test="product-switch-mesher"]').attributes('aria-checked')).toBe('true')
    expect(toasts()).toContainEqual(['success', 'Credit limiting is on for mesher'])

    setProductEnabled.mockResolvedValueOnce({ name: 'tmphost', enabled: false })
    await wrapper.find('[data-test="product-switch-tmphost"]').trigger('click')
    await flushPromises()
    expect(toasts()).toContainEqual(['success', 'Credit limiting is off for tmphost'])

    const err = new Error('nope')
    setProductEnabled.mockRejectedValueOnce(err)
    await wrapper.find('[data-test="product-switch-mesher"]').trigger('click')
    await flushPromises()
    expect(wrapper.emitted('error')).toEqual([[err]])
    expect(wrapper.find('[data-test="product-switch-mesher"]').attributes('aria-checked')).toBe('true')
  })

  it('saves the default plan', async () => {
    const wrapper = await mountProducts()
    await wrapper.find('[data-test="defaults-plan-mesher"]').setValue('free')
    setProductDefaults.mockResolvedValueOnce({ product: 'mesher', defaultPlan: 'free' })
    await wrapper.find('[data-test="product-defaults-mesher"]').trigger('submit')
    await flushPromises()
    expect(setProductDefaults).toHaveBeenCalledWith('mesher', 'free')
    expect(toasts()).toContainEqual(['success', "mesher's default plan is free"])

    await wrapper.find('[data-test="defaults-plan-mesher"]').setValue('')
    setProductDefaults.mockResolvedValueOnce({ product: 'mesher', defaultPlan: null })
    await wrapper.find('[data-test="product-defaults-mesher"]').trigger('submit')
    await flushPromises()
    expect(setProductDefaults).toHaveBeenLastCalledWith('mesher', '')
    expect(toasts()).toContainEqual(['success', 'mesher has no default plan'])

    const err = new Error('plan not found')
    setProductDefaults.mockRejectedValueOnce(err)
    await wrapper.find('[data-test="product-defaults-mesher"]').trigger('submit')
    await flushPromises()
    expect(wrapper.emitted('error')).toEqual([[err]])
  })

  it('creates a product with its first key and shows the key once', async () => {
    const wrapper = await mountProducts([])
    expect(wrapper.find('[data-test="product-new-submit"]').attributes('disabled')).toBeDefined()
    await wrapper.find('[data-test="product-new-name"]').setValue(' mesher ')
    createProductKey.mockResolvedValueOnce({ apiKey: { id: 'k3' }, key: 'tpk_secret' })
    listProducts.mockResolvedValue([mesher()])
    await wrapper.find('[data-test="product-new"]').trigger('submit')
    await flushPromises()
    expect(createProductKey).toHaveBeenCalledWith('mesher')
    expect(wrapper.find('[data-test="product-new-name"]').element.value).toBe('')
    expect(wrapper.find('[data-test="key-created"]').text()).toContain('New API key for mesher')
    expect(wrapper.find('[data-test="key-created-value"]').text()).toBe('tpk_secret')
    expect(wrapper.find('[data-test="product-mesher"]').exists()).toBe(true)

    const writeText = vi.fn().mockResolvedValue()
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    await wrapper.find('[data-test="key-created-copy"]').trigger('click')
    expect(writeText).toHaveBeenCalledWith('tpk_secret')

    await wrapper.find('[data-test="key-created-done"]').trigger('click')
    expect(wrapper.find('[data-test="key-created"]').exists()).toBe(false)
  })

  it('adds a key to a product and reports a failure', async () => {
    const wrapper = await mountProducts()
    createProductKey.mockResolvedValueOnce({ apiKey: { id: 'k4' }, key: 'tpk_rotated' })
    await wrapper.find('[data-test="key-create-tmphost"]').trigger('click')
    await flushPromises()
    expect(createProductKey).toHaveBeenCalledWith('tmphost')
    expect(wrapper.find('[data-test="key-created-value"]').text()).toBe('tpk_rotated')

    const err = new Error('nope')
    createProductKey.mockRejectedValueOnce(err)
    await wrapper.find('[data-test="key-create-mesher"]').trigger('click')
    await flushPromises()
    expect(wrapper.emitted('error')).toEqual([[err]])
  })

  it('revokes a key after confirming', async () => {
    const wrapper = await mountProducts()
    await wrapper.find('[data-test="key-revoke-k2"]').trigger('click')
    expect(wrapper.find('[data-test="delete-modal-message"]').text()).toBe('tpk_new… stops working for mesher at once.')
    await wrapper.find('[data-test="delete-modal-cancel"]').trigger('click')
    expect(wrapper.find('[data-test="delete-modal"]').exists()).toBe(false)

    await wrapper.find('[data-test="key-revoke-k2"]').trigger('click')
    revokeProductKey.mockResolvedValueOnce()
    await wrapper.find('[data-test="delete-modal-confirm"]').trigger('click')
    await flushPromises()
    expect(revokeProductKey).toHaveBeenCalledWith('mesher', 'k2')
    expect(toasts()).toContainEqual(['success', 'Revoked tpk_new…'])
    expect(wrapper.find('[data-test="delete-modal"]').exists()).toBe(false)
    expect(listProducts).toHaveBeenCalledTimes(2)

    const err = new Error('nope')
    revokeProductKey.mockRejectedValueOnce(err)
    await wrapper.find('[data-test="key-revoke-k2"]').trigger('click')
    await wrapper.find('[data-test="delete-modal-confirm"]').trigger('click')
    await flushPromises()
    expect(wrapper.emitted('error')).toEqual([[err]])
    expect(wrapper.find('[data-test="delete-modal"]').exists()).toBe(true)
  })
})
