<!--
  Copyright 2026 Contextual, Inc. https://topup.sh
  This notice may not be modified or removed.
  SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup>
// A service's orgs: each one's plan and the org windows open now, with a
// form to put an org, or one user of it, on a plan.
import { onMounted, reactive, ref } from 'vue'
import CreditWindows from './CreditWindows.vue'
import { assignPlan, listOrgUsage, listPlans } from '../api'
import { useToasts } from '../composables/useToasts'
import { CARD, HEADING, INPUT, LABEL, PRIMARY } from '../utils/credits'

const props = defineProps({ service: { type: String, required: true } })
const emit = defineEmits(['error'])

const { notifySuccess } = useToasts()

// Columns: org, plan, org windows; an edit cue from md up.
const ROW = 'grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)] md:grid-cols-[minmax(0,1fr)_8rem_minmax(0,16rem)_3rem] items-center gap-x-3 gap-y-2 px-4'

const orgs = ref([])
const plans = ref([])
const loading = ref(true)
const saving = ref(false)
// The assign form, filled from a row by edit(); an empty plan takes the org
// or user off its own.
const form = reactive({ org: '', user: '', plan: '' })

async function load() {
  try {
    const [o, p] = await Promise.all([listOrgUsage(props.service), listPlans(props.service)])
    orgs.value = o
    plans.value = p
  } catch (err) {
    emit('error', err)
  } finally {
    loading.value = false
  }
}

function edit(o) {
  form.org = o.org
  form.user = ''
  form.plan = o.custom ? o.plan : ''
}

async function save() {
  const org = form.org.trim()
  const user = form.user.trim()
  const who = user ? `${user} of ${org}` : org
  saving.value = true
  try {
    await assignPlan(props.service, { org, user, plan: form.plan })
    notifySuccess(form.plan ? `Put ${who} on ${form.plan}` : `Took ${who} off their own plan`)
    Object.assign(form, { org: '', user: '', plan: '' })
    await load()
  } catch (err) {
    emit('error', err)
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="flex flex-col gap-4" data-test="credit-orgs">
    <form :class="[CARD, 'p-4 flex flex-col gap-3']" data-test="org-plan-form" @submit.prevent="save">
      <div>
        <h2 :class="HEADING">Assign a plan</h2>
        <p class="mt-1 text-[11px] text-gray-500 dark:text-zinc-400">
          An org's plan sets its whole-org limits and the limits of each user who has no plan of their own. Name a user to put just them on a plan.
          Pick an org below to change its plan.
        </p>
      </div>
      <div class="grid grid-cols-1 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_12rem_auto] sm:items-end gap-3">
        <div>
          <label for="org-plan-org" :class="LABEL">Org</label>
          <input id="org-plan-org" v-model="form.org" required maxlength="64" placeholder="The service's org ID" :class="INPUT" data-test="org-plan-org" />
        </div>
        <div>
          <label for="org-plan-user" :class="LABEL">User (optional)</label>
          <input id="org-plan-user" v-model="form.user" maxlength="64" placeholder="Everyone in the org" :class="INPUT" data-test="org-plan-user" />
        </div>
        <div>
          <label for="org-plan-plan" :class="LABEL">Plan</label>
          <select id="org-plan-plan" v-model="form.plan" :class="[INPUT, 'pr-8']" data-test="org-plan-plan">
            <option value="">{{ form.user.trim() ? "The org's plan" : 'The default plan' }}</option>
            <option v-for="p in plans" :key="p.name" :value="p.name">{{ p.name }}</option>
          </select>
        </div>
        <button type="submit" :class="PRIMARY" :disabled="saving || !form.org.trim()" data-test="org-plan-save">Save</button>
      </div>
    </form>

    <section :class="[CARD, 'overflow-hidden']">
      <div :class="[ROW, HEADING, 'py-2.5 border-b border-gray-100 dark:border-zinc-800']">
        <span>Org</span>
        <span>Plan</span>
        <span class="hidden md:block">Org limits</span>
        <span class="hidden md:block" />
      </div>
      <p v-if="loading" class="px-4 py-6 text-[10px] font-black text-gray-300 dark:text-zinc-500 animate-pulse" data-test="orgs-loading">Loading...</p>
      <p v-else-if="orgs.length === 0" class="px-4 py-6 text-xs text-gray-400 dark:text-zinc-500" data-test="orgs-empty">
        No org has a plan of its own or usage in an open window. Orgs are on the service's default plan until you assign theirs.
      </p>
      <ul v-else class="divide-y divide-gray-100 dark:divide-zinc-800">
        <li v-for="o in orgs" :key="o.org">
          <button
            type="button"
            :class="[ROW, 'group w-full py-2.5 text-left text-xs hover:bg-zinc-50 dark:hover:bg-zinc-800/50 transition-colors']"
            :data-test="`org-${o.org}`"
            @click="edit(o)"
          >
            <span class="min-w-0 truncate font-mono font-semibold text-gray-900 dark:text-zinc-100">{{ o.org }}</span>
            <span class="min-w-0 flex items-center gap-2">
              <span v-if="o.plan" class="truncate font-mono text-gray-900 dark:text-zinc-100">{{ o.plan }}</span>
              <span v-else class="text-gray-400 dark:text-zinc-500">No plan</span>
              <span v-if="!o.custom" class="shrink-0 rounded bg-gray-100 dark:bg-zinc-800 px-1.5 py-0.5 text-[9px] font-black uppercase tracking-widest text-gray-500 dark:text-zinc-400">Default</span>
            </span>
            <span class="col-span-2 md:col-span-1 min-w-0">
              <CreditWindows :windows="o.windows" :empty="o.plan ? 'No org limits' : 'Grants only'" />
            </span>
            <span class="hidden md:block text-right text-[11px] font-bold text-gray-400 dark:text-zinc-500 group-hover:text-gray-900 dark:group-hover:text-zinc-100">Edit</span>
          </button>
        </li>
      </ul>
    </section>
  </div>
</template>
