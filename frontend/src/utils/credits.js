// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

// Class lists the credit admin screens share.
export const INPUT =
  'w-full rounded-lg border border-gray-200 dark:border-zinc-800 bg-white dark:bg-zinc-900 px-3 py-2 text-sm text-gray-900 dark:text-zinc-100 placeholder:text-gray-400 dark:placeholder:text-zinc-500 focus:border-gray-400 dark:focus:border-zinc-500 focus:outline-none'
export const LABEL = 'block text-[11px] font-bold text-gray-500 dark:text-zinc-400 mb-1'
export const PRIMARY =
  'rounded-lg bg-black dark:bg-white px-4 py-2 text-[11px] font-black uppercase tracking-widest text-white dark:text-zinc-900 hover:bg-gray-800 dark:hover:bg-zinc-200 disabled:opacity-50 transition-colors'
export const SECONDARY =
  'rounded-lg border border-gray-200 dark:border-zinc-800 bg-white dark:bg-zinc-900 px-3 py-2 text-[11px] font-black uppercase tracking-widest text-gray-900 dark:text-zinc-100 hover:border-gray-300 dark:hover:border-zinc-700 disabled:opacity-50 transition-colors'
export const CARD = 'bg-white dark:bg-zinc-900 border border-gray-200 dark:border-zinc-800 rounded-xl'
export const HEADING = 'text-[10px] font-black uppercase tracking-widest text-gray-400 dark:text-zinc-500'

// The choices of a plan limit, in the API's words.
export const SCOPES = ['user', 'org']
export const WINDOWS = ['fixed', 'session']
export const UNITS = ['hour', 'day', 'week', 'month']

// MAX_LIMITS is how many limits a plan may have.
export const MAX_LIMITS = 16

// parseCount reads a whole number input of 0 or more; anything else,
// blank included, is undefined.
export function parseCount(text) {
  const s = String(text ?? '').trim()
  return /^\d+$/.test(s) ? Number(s) : undefined
}

export function formatCredits(n) {
  return Number(n).toLocaleString('en-US')
}

const EVERY_ONE = { hour: 'Hourly', day: 'Daily', week: 'Weekly', month: 'Monthly' }

// periodText is a window's length: "1 week", "5 hours".
export function periodText({ unit, count }) {
  return `${count} ${unit}${count === 1 ? '' : 's'}`
}

// windowLabel names a limit's window: "Weekly" or "Every 5 hours" for a
// fixed window, "5-hour session" for a session window.
export function windowLabel(limit) {
  if (limit.window === 'session') return `${limit.count}-${limit.unit} session`
  return limit.count === 1 ? EVERY_ONE[limit.unit] : `Every ${periodText(limit)}`
}

// limitLabel is a limit in a line: "User · 5-hour session · 200".
export function limitLabel(limit) {
  return `${limit.scope === 'org' ? 'Org' : 'User'} · ${windowLabel(limit)} · ${formatCredits(limit.credits)}`
}

// usedPercent is how full a window is, for its bar; a 0 credit window is
// always full.
export function usedPercent(w) {
  return w.credits > 0 ? Math.min(100, Math.round((w.used / w.credits) * 100)) : 100
}

export function formatDateTime(iso) {
  return new Date(iso).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })
}
