<!--
  Copyright 2026 Contextual, Inc. https://topup.sh
  This notice may not be modified or removed.
  SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup>
// Picks the credit product a screen works on; the first one until the
// admin picks another.
import { onMounted, ref } from 'vue'
import { listProducts } from '../api'
import { CARD, INPUT, LABEL } from '../utils/credits'

const model = defineModel({ type: String, default: '' })
const emit = defineEmits(['error'])

const names = ref([])
const loading = ref(true)

onMounted(async () => {
  try {
    names.value = (await listProducts()).map((s) => s.name)
    if (!names.value.includes(model.value)) model.value = names.value[0] || ''
  } catch (err) {
    emit('error', err)
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div data-test="product-picker">
    <p v-if="loading" class="py-2 text-[10px] font-black text-gray-300 dark:text-zinc-500 animate-pulse">Loading...</p>
    <p v-else-if="names.length === 0" :class="[CARD, 'px-4 py-6 text-xs text-gray-400 dark:text-zinc-500']" data-test="product-picker-empty">
      No products yet. Create one under Products.
    </p>
    <div v-else class="max-w-xs">
      <label for="product-picker" :class="LABEL">Product</label>
      <select id="product-picker" v-model="model" :class="INPUT" data-test="product-picker-select">
        <option v-for="n in names" :key="n" :value="n">{{ n }}</option>
      </select>
    </div>
  </div>
</template>
