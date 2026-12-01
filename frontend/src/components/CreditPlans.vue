<!--
  Copyright 2026 Contextual, Inc. https://topup.sh
  This notice may not be modified or removed.
  SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup>
// A service's plans: each one's limits, a form to create a plan or change
// one's limits, and deleting a plan nobody is on.
import { onMounted, reactive, ref } from 'vue'
import DeleteModal from './DeleteModal.vue'
import { deletePlan, listPlans, savePlan } from '../api'
import { useToasts } from '../composables/useToasts'
import { CARD, HEADING, INPUT, LABEL, MAX_LIMITS, PRIMARY, SECONDARY, SCOPES, UNITS, WINDOWS, limitLabel, parseCount } from '../utils/credits'

const props = defineProps({ service: { type: String, required: true } })
const emit = defineEmits(['error'])

const { notifyError, notifySuccess } = useToasts()

const NAME = /^[A-Za-z0-9._-]{1,64}$/
const MAX_COUNT = 1000
const SCOPE_LABEL = { user: 'Each user', org: 'Whole org' }
const WINDOW_LABEL = { fixed: 'Fixed', session: 'Session' }
const SELECT = `${INPUT} pr-8`

const plans = ref([])
const loading = ref(true)
const saving = ref(false)
// The plan being edited; empty for a new one.
const editing = ref('')
const form = reactive({ name: '', limits: [] })
// The plan the delete modal asks about.
const deleting = ref('')
const removing = ref(false)

function blankLimit() {
  return { scope: 'user', window: 'fixed', unit: 'week', count: '1', credits: '' }
}

async function load() {
  try {
    plans.value = await listPlans(props.service)
  } catch (err) {
    emit('error', err)
  } finally {
    loading.value = false
  }
}

function reset() {
  editing.value = ''
  form.name = ''
  form.limits = []
}

function edit(p) {
  editing.value = p.name
  form.name = p.name
  form.limits = p.limits.map((l) => ({ ...l, count: String(l.count), credits: String(l.credits) }))
}

// parsed is the form's limits as the API takes them, or null after telling
// what is wrong.
function parsed() {
  const limits = []
  for (const l of form.limits) {
    const count = parseCount(l.count)
    const credits = parseCount(l.credits)
    if (!count || count > MAX_COUNT || credits === undefined) {
      notifyError(`Each limit needs credits of 0 or more and a length of 1 to ${MAX_COUNT}`)
      return null
    }
    limits.push({ scope: l.scope, window: l.window, unit: l.unit, count, credits })
  }
  return limits
}

async function save() {
  const name = form.name.trim()
  if (!NAME.test(name)) {
    notifyError('A plan name is 1 to 64 letters, digits, dots, dashes or underscores')
    return
  }
  const limits = parsed()
  if (!limits) return
  saving.value = true
  try {
    await savePlan(props.service, name, limits)
    notifySuccess(`Saved the ${name} plan`)
    reset()
    await load()
  } catch (err) {
    emit('error', err)
  } finally {
    saving.value = false
  }
}

async function confirmDelete() {
  const name = deleting.value
  removing.value = true
  try {
    await deletePlan(props.service, name)
    notifySuccess(`Deleted the ${name} plan`)
    if (editing.value === name) reset()
    await load()
  } catch (err) {
    emit('error', err)
  } finally {
    removing.value = false
    deleting.value = ''
  }
}

onMounted(load)
</script>

<template>
  <div class="flex flex-col gap-4" data-test="credit-plans">
    <form :class="[CARD, 'p-4 flex flex-col gap-3']" data-test="plan-form" @submit.prevent="save">
      <div>
        <h2 :class="HEADING">{{ editing ? `Edit ${editing}` : 'New plan' }}</h2>
        <p class="mt-1 text-[11px] text-gray-500 dark:text-zinc-400">
          A charge must fit every limit: whole-org limits come from the org's plan, each-user limits from the user's. Fixed windows reset on UTC
          boundaries (the hour, midnight, Monday, the 1st); a session starts at a user's first charge and lasts its length. A plan without limits is
          unlimited. Grants are spent after the plan, outside its limits.
        </p>
      </div>
      <div class="sm:max-w-xs">
        <label for="plan-name" :class="LABEL">Name</label>
        <input id="plan-name" v-model="form.name" required maxlength="64" placeholder="e.g. pro" :readonly="editing !== ''" :class="INPUT" data-test="plan-name" />
      </div>

      <ul v-if="form.limits.length" class="flex flex-col gap-3 sm:gap-2" data-test="plan-limits">
        <li
          v-for="(l, i) in form.limits"
          :key="i"
          class="grid grid-cols-2 sm:grid-cols-[minmax(0,10rem)_minmax(0,9rem)_minmax(0,5rem)_minmax(0,8rem)_minmax(0,8rem)_auto] items-end gap-2 rounded-lg border border-gray-100 dark:border-zinc-800 p-2 sm:border-0 sm:p-0"
          :data-test="`plan-limit-${i}`"
        >
          <div>
            <label :for="`limit-scope-${i}`" :class="LABEL">Applies to</label>
            <select :id="`limit-scope-${i}`" v-model="l.scope" :class="SELECT" :data-test="`limit-scope-${i}`">
              <option v-for="s in SCOPES" :key="s" :value="s">{{ SCOPE_LABEL[s] }}</option>
            </select>
          </div>
          <div>
            <label :for="`limit-credits-${i}`" :class="LABEL">Credits</label>
            <input :id="`limit-credits-${i}`" v-model="l.credits" required inputmode="numeric" :class="INPUT" :data-test="`limit-credits-${i}`" />
          </div>
          <div>
            <label :for="`limit-count-${i}`" :class="LABEL">Every</label>
            <input :id="`limit-count-${i}`" v-model="l.count" required inputmode="numeric" :class="INPUT" :data-test="`limit-count-${i}`" />
          </div>
          <div>
            <label :for="`limit-unit-${i}`" :class="LABEL">Unit</label>
            <select :id="`limit-unit-${i}`" v-model="l.unit" :class="SELECT" :data-test="`limit-unit-${i}`">
              <option v-for="u in UNITS" :key="u" :value="u">{{ u }}s</option>
            </select>
          </div>
          <div>
            <label :for="`limit-window-${i}`" :class="LABEL">Window</label>
            <select :id="`limit-window-${i}`" v-model="l.window" :class="SELECT" :data-test="`limit-window-${i}`">
              <option v-for="w in WINDOWS" :key="w" :value="w">{{ WINDOW_LABEL[w] }}</option>
            </select>
          </div>
          <button
            type="button"
            class="justify-self-start sm:justify-self-auto py-2 text-[11px] font-bold text-rose-600 dark:text-rose-400 hover:underline"
            :aria-label="`Remove limit ${i + 1}`"
            :data-test="`limit-remove-${i}`"
            @click="form.limits.splice(i, 1)"
          >
            Remove
          </button>
        </li>
      </ul>
      <p v-else class="text-xs text-gray-400 dark:text-zinc-500" data-test="plan-unlimited">No limits: everyone on this plan can spend without limit.</p>

      <div class="flex flex-wrap gap-2">
        <button type="button" :class="SECONDARY" :disabled="form.limits.length >= MAX_LIMITS" data-test="limit-add" @click="form.limits.push(blankLimit())">Add limit</button>
        <span class="grow" />
        <button v-if="editing" type="button" :class="SECONDARY" data-test="plan-cancel" @click="reset">Cancel</button>
        <button type="submit" :class="PRIMARY" :disabled="saving || !form.name.trim()" data-test="plan-save">Save plan</button>
      </div>
    </form>

    <p v-if="loading" class="px-1 py-6 text-[10px] font-black text-gray-300 dark:text-zinc-500 animate-pulse" data-test="plans-loading">Loading...</p>
    <p v-else-if="plans.length === 0" :class="[CARD, 'px-4 py-6 text-xs text-gray-400 dark:text-zinc-500']" data-test="plans-empty">
      No plans yet. Until an org is on one, directly or through the service's default plan, it can spend only grants.
    </p>
    <ul v-else :class="[CARD, 'divide-y divide-gray-100 dark:divide-zinc-800']">
      <li v-for="p in plans" :key="p.name" class="flex flex-col sm:flex-row sm:items-center gap-2 px-4 py-3" :data-test="`plan-${p.name}`">
        <div class="grow min-w-0">
          <h3 class="text-sm font-bold font-mono text-gray-900 dark:text-zinc-100 truncate">{{ p.name }}</h3>
          <p class="mt-1 flex flex-wrap gap-1.5">
            <span v-if="p.limits.length === 0" class="text-[11px] text-gray-400 dark:text-zinc-500">Unlimited</span>
            <span
              v-for="(l, i) in p.limits"
              :key="i"
              class="rounded bg-gray-100 dark:bg-zinc-800 px-1.5 py-0.5 text-[10px] font-semibold text-gray-600 dark:text-zinc-300 tabular-nums"
            >
              {{ limitLabel(l) }}
            </span>
          </p>
        </div>
        <div class="flex gap-3 shrink-0">
          <button type="button" class="text-[11px] font-bold text-gray-500 dark:text-zinc-400 hover:text-gray-900 dark:hover:text-zinc-100" :data-test="`plan-edit-${p.name}`" @click="edit(p)">
            Edit
          </button>
          <button type="button" class="text-[11px] font-bold text-rose-600 dark:text-rose-400 hover:underline" :data-test="`plan-delete-${p.name}`" @click="deleting = p.name">Delete</button>
        </div>
      </li>
    </ul>

    <DeleteModal
      :open="deleting !== ''"
      title="Delete plan?"
      :message="`${deleting} goes away for ${service}. A plan that is the default, or that an org or user is on, can't be deleted.`"
      :busy="removing"
      @confirm="confirmDelete"
      @cancel="deleting = ''"
    />
  </div>
</template>
