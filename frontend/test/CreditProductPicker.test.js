// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('../src/api', () => ({ listProducts: vi.fn() }))

import CreditProductPicker from '../src/components/CreditProductPicker.vue'
import { listProducts } from '../src/api'

function mountPicker(modelValue = '') {
  return mount(CreditProductPicker, {
    props: { modelValue, 'onUpdate:modelValue': (v) => wrapper.setProps({ modelValue: v }) },
  })
}
let wrapper

describe('CreditProductPicker', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('picks the first product, then the one chosen', async () => {
    listProducts.mockResolvedValueOnce([{ name: 'mesher' }, { name: 'tmphost' }])
    wrapper = mountPicker()
    await flushPromises()
    expect(wrapper.props('modelValue')).toBe('mesher')
    await wrapper.find('[data-test="product-picker-select"]').setValue('tmphost')
    expect(wrapper.props('modelValue')).toBe('tmphost')
  })

  it('keeps a product that still exists', async () => {
    listProducts.mockResolvedValueOnce([{ name: 'mesher' }, { name: 'tmphost' }])
    wrapper = mountPicker('tmphost')
    await flushPromises()
    expect(wrapper.props('modelValue')).toBe('tmphost')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })

  it('says when there are no products', async () => {
    listProducts.mockResolvedValueOnce([])
    wrapper = mountPicker('gone')
    await flushPromises()
    expect(wrapper.props('modelValue')).toBe('')
    expect(wrapper.find('[data-test="product-picker-empty"]').exists()).toBe(true)
  })

  it('reports a failed load', async () => {
    const err = new Error('nope')
    listProducts.mockRejectedValueOnce(err)
    wrapper = mountPicker()
    await flushPromises()
    expect(wrapper.emitted('error')).toEqual([[err]])
  })
})
