<!--
  Copyright 2026 Contextual, Inc. https://topup.sh
  This notice may not be modified or removed.
  SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup>
// The windows of a plan in an admin row: each one's name, what was used of
// it and a bar, with when it resets on hover.
import { formatCredits, formatDateTime, usedPercent, windowLabel } from '../utils/credits'

defineProps({
  windows: { type: Array, required: true },
  // empty is shown when there are no windows.
  empty: { type: String, default: 'No limits' },
})

function resetText(w) {
  return w.resetsAt ? `Resets ${formatDateTime(w.resetsAt)}` : 'Starts at the next charge'
}
</script>

<template>
  <span v-if="windows.length === 0" class="text-[11px] text-gray-400 dark:text-zinc-500" data-test="windows-empty">{{ empty }}</span>
  <span v-else class="flex flex-col gap-1.5 min-w-0">
    <span v-for="(w, i) in windows" :key="i" class="block min-w-0" :title="resetText(w)" data-test="window">
      <span class="flex items-baseline gap-2 text-[11px]">
        <span class="grow truncate text-gray-500 dark:text-zinc-400">{{ windowLabel(w) }}</span>
        <span class="shrink-0 tabular-nums">
          <span :class="w.used >= w.credits ? 'text-rose-600 dark:text-rose-400' : 'text-gray-900 dark:text-zinc-100'">{{ formatCredits(w.used) }}</span>
          <span class="text-gray-400 dark:text-zinc-500"> / {{ formatCredits(w.credits) }}</span>
        </span>
      </span>
      <span class="block mt-0.5 h-1 rounded-full bg-gray-100 dark:bg-zinc-800 overflow-hidden">
        <span
          class="block h-full rounded-full"
          :class="usedPercent(w) >= 100 ? 'bg-rose-500' : 'bg-gray-900 dark:bg-zinc-100'"
          :style="{ width: `${usedPercent(w)}%` }"
          data-test="window-bar"
        />
      </span>
    </span>
  </span>
</template>
