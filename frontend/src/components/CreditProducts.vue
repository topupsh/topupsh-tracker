<!--
  Copyright 2026 Contextual, Inc. https://topup.sh
  This notice may not be modified or removed.
  SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup>
// The credit products: each one's switch, default plan and API keys. A
// new key is shown once; creating one for a new name creates the product.
import { onMounted, reactive, ref } from 'vue'
import DeleteModal from './DeleteModal.vue'
import { createProductKey, listProducts, revokeProductKey, setProductDefaults, setProductEnabled } from '../api'
import { useClipboard } from '../composables/useClipboard'
import { useToasts } from '../composables/useToasts'
import { CARD, HEADING, INPUT, LABEL, PRIMARY, SECONDARY, formatDateTime } from '../utils/credits'

const emit = defineEmits(['error'])

const { copy } = useClipboard()
const { notifySuccess } = useToasts()

const products = ref([])
const loading = ref(true)
// The default plan picks, by product name; empty for none.
const defaults = reactive({})
// What is in flight: 'switch:<name>', 'defaults:<name>', 'key:<name>'.
const busy = ref('')
const newName = ref('')
// The key just created: { product, key }, shown until dismissed.
const created = ref(null)
// The key the revoke modal asks about: { product, key }.
const revoking = ref(null)

async function load() {
  try {
    products.value = await listProducts()
    for (const s of products.value) {
      defaults[s.name] = s.defaultPlan || ''
    }
  } catch (err) {
    emit('error', err)
  } finally {
    loading.value = false
  }
}

// run marks what is busy while fn runs and reports a failure.
async function run(what, fn) {
  busy.value = what
  try {
    await fn()
  } catch (err) {
    emit('error', err)
  } finally {
    busy.value = ''
  }
}

function toggle(s) {
  return run(`switch:${s.name}`, async () => {
    const saved = await setProductEnabled(s.name, !s.enabled)
    s.enabled = saved.enabled
    notifySuccess(`Credit limiting is ${saved.enabled ? 'on' : 'off'} for ${s.name}`)
  })
}

function saveDefaults(s) {
  return run(`defaults:${s.name}`, async () => {
    const saved = await setProductDefaults(s.name, defaults[s.name])
    s.defaultPlan = saved.defaultPlan
    notifySuccess(saved.defaultPlan ? `${s.name}'s default plan is ${saved.defaultPlan}` : `${s.name} has no default plan`)
  })
}

function createKey(name) {
  return run(`key:${name}`, async () => {
    const rs = await createProductKey(name)
    created.value = { product: name, key: rs.key }
    newName.value = ''
    await load()
  })
}

function confirmRevoke() {
  const { product, key } = revoking.value
  return run(`revoke:${key.id}`, async () => {
    await revokeProductKey(product, key.id)
    revoking.value = null
    notifySuccess(`Revoked ${key.prefix}…`)
    await load()
  })
}

onMounted(load)
</script>

<template>
  <div class="flex flex-col gap-4" data-test="credit-products">
    <form :class="[CARD, 'p-4 flex flex-col sm:flex-row sm:items-end gap-3']" data-test="product-new" @submit.prevent="createKey(newName.trim())">
      <div class="grow">
        <label for="product-new-name" :class="LABEL">New product</label>
        <input id="product-new-name" v-model="newName" placeholder="e.g. mesher" pattern="[a-z0-9][a-z0-9\-]{0,63}" required :class="INPUT" data-test="product-new-name" />
      </div>
      <button type="submit" :class="PRIMARY" :disabled="!newName.trim() || busy !== ''" data-test="product-new-submit">Create with key</button>
    </form>

    <section
      v-if="created"
      class="rounded-xl border border-amber-200 dark:border-amber-500/30 bg-amber-50 dark:bg-amber-500/10 p-4"
      role="status"
      data-test="key-created"
    >
      <p class="text-xs font-semibold text-amber-900 dark:text-amber-200">
        New API key for {{ created.product }}. Copy it now: it won't be shown again.
      </p>
      <div class="mt-2 flex flex-col sm:flex-row gap-2">
        <code class="grow min-w-0 break-all rounded-lg bg-white dark:bg-zinc-900 border border-amber-200 dark:border-amber-500/30 px-3 py-2 text-xs font-mono text-gray-900 dark:text-zinc-100" data-test="key-created-value">{{ created.key }}</code>
        <div class="flex gap-2 shrink-0">
          <button type="button" :class="SECONDARY" data-test="key-created-copy" @click="copy(created.key, 'API key copied')">Copy</button>
          <button type="button" :class="SECONDARY" data-test="key-created-done" @click="created = null">Done</button>
        </div>
      </div>
    </section>

    <p v-if="loading" class="px-1 py-6 text-[10px] font-black text-gray-300 dark:text-zinc-500 animate-pulse" data-test="products-loading">Loading...</p>
    <p v-else-if="products.length === 0" :class="[CARD, 'px-4 py-6 text-xs text-gray-400 dark:text-zinc-500']" data-test="products-empty">
      No products yet. Create one above: its first API key comes with it.
    </p>

    <section v-for="s in products" :key="s.name" :class="CARD" :data-test="`product-${s.name}`">
      <header class="flex items-center gap-3 px-4 py-3 border-b border-gray-100 dark:border-zinc-800">
        <div class="grow min-w-0">
          <h2 class="text-sm font-bold text-gray-900 dark:text-zinc-100 truncate">{{ s.name }}</h2>
          <p class="text-[10px] text-gray-400 dark:text-zinc-500">Since {{ formatDateTime(s.createdAt) }}</p>
        </div>
        <span class="text-[11px] font-semibold" :class="s.enabled ? 'text-emerald-600 dark:text-emerald-400' : 'text-gray-400 dark:text-zinc-500'">
          {{ s.enabled ? 'Limiting on' : 'Limiting off' }}
        </span>
        <button
          type="button"
          role="switch"
          :aria-checked="s.enabled"
          :aria-label="`Credit limiting for ${s.name}`"
          :disabled="busy === `switch:${s.name}`"
          :class="[
            'relative inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors disabled:opacity-50',
            s.enabled ? 'bg-emerald-500' : 'bg-gray-200 dark:bg-zinc-700',
          ]"
          :data-test="`product-switch-${s.name}`"
          @click="toggle(s)"
        >
          <span :class="['inline-block h-4 w-4 rounded-full bg-white transition-transform', s.enabled ? 'translate-x-4.5' : 'translate-x-0.5']" />
        </button>
      </header>

      <div class="grid md:grid-cols-2 divide-y md:divide-y-0 md:divide-x divide-gray-100 dark:divide-zinc-800">
        <form class="p-4 flex flex-col gap-3" :data-test="`product-defaults-${s.name}`" @submit.prevent="saveDefaults(s)">
          <div>
            <h3 :class="HEADING">Default plan</h3>
            <p class="mt-1 text-[11px] text-gray-500 dark:text-zinc-400">
              For orgs on no plan of their own. Without one, they can spend only grants. Create plans under Plans.
            </p>
          </div>
          <div class="flex gap-2 items-end">
            <div class="grow">
              <label :for="`defaults-plan-${s.name}`" class="sr-only">Default plan of {{ s.name }}</label>
              <select :id="`defaults-plan-${s.name}`" v-model="defaults[s.name]" :class="[INPUT, 'pr-8']" :data-test="`defaults-plan-${s.name}`">
                <option value="">No default plan</option>
                <option v-for="p in s.plans" :key="p.name" :value="p.name">{{ p.name }}</option>
              </select>
            </div>
            <button type="submit" :class="SECONDARY" :disabled="busy === `defaults:${s.name}`" :data-test="`defaults-save-${s.name}`">Save</button>
          </div>
        </form>

        <div class="p-4 flex flex-col gap-3">
          <div class="flex items-start gap-3">
            <div class="grow">
              <h3 :class="HEADING">API keys</h3>
              <p class="mt-1 text-[11px] text-gray-500 dark:text-zinc-400">To rotate, create a key, switch callers to it, then revoke the old one.</p>
            </div>
            <button type="button" :class="[SECONDARY, 'shrink-0 whitespace-nowrap']" :disabled="busy === `key:${s.name}`" :data-test="`key-create-${s.name}`" @click="createKey(s.name)">New key</button>
          </div>
          <p v-if="s.apiKeys.length === 0" class="text-xs text-gray-400 dark:text-zinc-500">No keys.</p>
          <ul v-else class="divide-y divide-gray-100 dark:divide-zinc-800 -mx-1">
            <li v-for="k in s.apiKeys" :key="k.id" class="flex items-center gap-3 px-1 py-2 text-xs" :data-test="`key-${k.id}`">
              <span class="grow min-w-0">
                <span class="block font-mono truncate" :class="k.revokedAt ? 'text-gray-400 dark:text-zinc-500 line-through' : 'text-gray-900 dark:text-zinc-100'">{{ k.prefix }}…</span>
                <span class="block text-[10px] text-gray-400 dark:text-zinc-500">
                  Created {{ formatDateTime(k.createdAt) }}<template v-if="k.revokedAt"> · revoked {{ formatDateTime(k.revokedAt) }}</template>
                </span>
              </span>
              <button
                v-if="!k.revokedAt"
                type="button"
                class="text-[11px] font-bold text-rose-600 dark:text-rose-400 hover:underline"
                :data-test="`key-revoke-${k.id}`"
                @click="revoking = { product: s.name, key: k }"
              >
                Revoke
              </button>
            </li>
          </ul>
        </div>
      </div>
    </section>

    <DeleteModal
      :open="revoking !== null"
      title="Revoke API key?"
      :message="revoking ? `${revoking.key.prefix}… stops working for ${revoking.product} at once.` : ''"
      confirm-label="Revoke"
      :busy="busy.startsWith('revoke:')"
      @confirm="confirmRevoke"
      @cancel="revoking = null"
    />
  </div>
</template>
