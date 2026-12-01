// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

// The Go server injects the base path the app is served under.
export const BASE_PATH = (window.__TOPUPSH_BASE_PATH__ || '').replace(/\/$/, '')

export const API_BASE_URL = `${BASE_PATH}/api/v1`

// ADMIN_BASE_URL is the root-only admin API, apart from the public one.
export const ADMIN_BASE_URL = `${BASE_PATH}/admin/v1`

let userCache = null
let userPromise = null

// fetchUser returns the signed-in user, or null when there is no session.
// The result is cached until clearUserCache() so route changes don't refetch.
export function fetchUser() {
  if (userCache) return Promise.resolve(userCache)
  if (userPromise) return userPromise
  userPromise = (async () => {
    try {
      const res = await fetch(`${API_BASE_URL}/users/me`, { credentials: 'same-origin' })
      if (res.status === 401) return null
      if (!res.ok) throw new Error(`Failed to load user (${res.status})`)
      const body = await res.json()
      userCache = body.user
      return userCache
    } finally {
      userPromise = null
    }
  })()
  return userPromise
}

export function clearUserCache() {
  userCache = null
}

// fetchAuthConfig lists the sign-in providers the server has enabled.
export async function fetchAuthConfig() {
  const res = await fetch(`${BASE_PATH}/auth/config`)
  if (!res.ok) throw new Error(`Failed to load sign-in options (${res.status})`)
  const body = await res.json()
  return body.providers
}

// providerLoginUrl is the server route that starts an OAuth round trip.
// redirect is an in-app path to land on afterwards.
export function providerLoginUrl(provider, redirect) {
  const url = `${BASE_PATH}/auth/${encodeURIComponent(provider)}/login`
  return redirect ? `${url}?redirect_url=${encodeURIComponent(redirect)}` : url
}

export async function logout() {
  try {
    await fetch(`${BASE_PATH}/auth/logout`, { method: 'POST', credentials: 'same-origin' })
  } finally {
    clearUserCache()
  }
}

// httpError builds an Error from an API error body, keeping the status so
// callers can tell an expired session (401) from other failures.
async function httpError(res, fallback) {
  let message = fallback
  try {
    const body = await res.json()
    if (body && body.error) message = body.error
  } catch {
    // Not JSON; use the fallback.
  }
  const err = new Error(message)
  err.status = res.status
  return err
}

// setupLogin exchanges the root access token for a root session cookie.
export async function setupLogin(token) {
  const res = await fetch(`${API_BASE_URL}/setup/login`, {
    method: 'POST',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ token }),
  })
  if (!res.ok) throw await httpError(res, `Sign-in failed (${res.status})`)
}

export async function setupLogout() {
  await fetch(`${API_BASE_URL}/setup/logout`, { method: 'POST', credentials: 'same-origin' })
}

// fetchSettings returns { settings, secretsSet, restartRequired }, or null
// without a root session.
export async function fetchSettings() {
  const res = await fetch(`${API_BASE_URL}/setup/settings`, { credentials: 'same-origin' })
  if (res.status === 401) return null
  if (!res.ok) throw await httpError(res, `Failed to load settings (${res.status})`)
  return res.json()
}

// saveSettings replaces the settings. Blank secrets keep their stored value.
export async function saveSettings(settings) {
  const res = await fetch(`${API_BASE_URL}/setup/settings`, {
    method: 'PUT',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ settings }),
  })
  if (!res.ok) throw await httpError(res, `Failed to save settings (${res.status})`)
  return res.json()
}

// request sends a GET for root (base ADMIN_BASE_URL) or the signed-in user
// and returns the parsed body. Failures throw an Error carrying the HTTP
// status.
async function request(path, { fallback, base = API_BASE_URL }) {
  const res = await fetch(`${base}${path}`, { method: 'GET', credentials: 'same-origin' })
  if (!res.ok) throw await httpError(res, `${fallback} (${res.status})`)
  return res.json()
}

// fetchAdminStats returns root's stats over every account: { users, signups,
// days: [{ date, signups }] }.
export async function fetchAdminStats() {
  const { stats } = await request('/stats', { fallback: 'Failed to load stats', base: ADMIN_BASE_URL })
  return stats
}

// listAdminUsers returns a page of users, newest first, as { users, next }:
// q searches emails and names, or names one user ID; pass next back as
// before for the next page.
export function listAdminUsers({ q = '', before = '' } = {}) {
  const query = new URLSearchParams({ limit: String(ADMIN_USERS_PAGE_SIZE) })
  if (q) query.set('q', q)
  if (before) query.set('before', before)
  return request(`/users?${query}`, { fallback: 'Failed to load users', base: ADMIN_BASE_URL })
}

// ADMIN_USERS_PAGE_SIZE is how many users a page of the admin list shows.
export const ADMIN_USERS_PAGE_SIZE = 50

// fetchAdminUser returns one user, as root.
export async function fetchAdminUser(id) {
  const { user } = await request(`/users/${encodeURIComponent(id)}`, { fallback: 'Failed to load user', base: ADMIN_BASE_URL })
  return user
}

// send makes a root call with a JSON body (when given) and returns the
// parsed body, or null for 204. Failures throw an Error carrying the HTTP
// status.
async function send(method, path, { body, fallback }) {
  const init = { method, credentials: 'same-origin' }
  if (body !== undefined) {
    init.headers = { 'Content-Type': 'application/json' }
    init.body = JSON.stringify(body)
  }
  const res = await fetch(`${API_BASE_URL}${path}`, init)
  if (!res.ok) throw await httpError(res, `${fallback} (${res.status})`)
  return res.status === 204 ? null : res.json()
}

function productPath(product) {
  return `/products/${encodeURIComponent(product)}`
}

// listProducts returns every credit product, with its switch, its API keys,
// its plans and its default plan, newest first.
export async function listProducts() {
  const { products } = await request('/products', { fallback: 'Failed to load products' })
  return products
}

// createProductKey issues an API key, creating the product when it is new.
// The returned { apiKey, key } is the only time the key itself is shown.
export function createProductKey(product) {
  return send('POST', `${productPath(product)}/keys`, { fallback: 'Failed to create API key' })
}

export async function revokeProductKey(product, id) {
  await send('DELETE', `${productPath(product)}/keys/${encodeURIComponent(id)}`, { fallback: 'Failed to revoke API key' })
}

// setProductEnabled switches credit limiting on or off for a product.
export function setProductEnabled(product, enabled) {
  return send('PUT', `${productPath(product)}/enabled`, { body: { enabled }, fallback: 'Failed to update product' })
}

// setProductDefaults sets the plan of the orgs on none of their own; an
// empty plan leaves them on none.
export function setProductDefaults(product, plan) {
  return send('PUT', `${productPath(product)}/defaults`, { body: { plan: plan || null }, fallback: 'Failed to save the default plan' })
}

// listPlans returns a product's plans with their limits, by name.
export async function listPlans(product) {
  const { plans } = await request(`${productPath(product)}/plans`, { fallback: 'Failed to load plans' })
  return plans
}

// savePlan creates the plan or replaces its limits: a list of { scope,
// window, unit, count, credits }, empty for an unlimited plan.
export function savePlan(product, name, limits) {
  return send('PUT', `${productPath(product)}/plans/${encodeURIComponent(name)}`, { body: { limits }, fallback: 'Failed to save the plan' })
}

// deletePlan deletes a plan no org or user is on.
export async function deletePlan(product, name) {
  await send('DELETE', `${productPath(product)}/plans/${encodeURIComponent(name)}`, { fallback: 'Failed to delete the plan' })
}

// assignPlan puts an org, or one user of it when user is set, on a plan; an
// empty plan takes it off its own, back to the default or the org's.
export function assignPlan(product, { org, user = '', plan }) {
  let path = `/orgs/${encodeURIComponent(org)}`
  if (user) path += `/users/${encodeURIComponent(user)}`
  return send('PUT', `${path}/plan`, { body: { product, plan: plan || null }, fallback: 'Failed to assign the plan' })
}

// listOrgUsage returns a product's orgs with their plans and the org
// windows open now.
export async function listOrgUsage(product) {
  const { orgs } = await request(`${productPath(product)}/orgs`, { fallback: 'Failed to load orgs' })
  return orgs
}

// listUserUsage returns { users, truncated }: a product's users with a plan
// of their own, an open window or grants, of one org when org is set.
export function listUserUsage(product, org = '') {
  const query = org ? `?${new URLSearchParams({ org })}` : ''
  return request(`${productPath(product)}/users${query}`, { fallback: 'Failed to load usage' })
}

// createGrant gives a user extra credits that expire in a month.
export function createGrant({ product, org, user, credits }) {
  return send('POST', '/grants', { body: { product, org, user, credits }, fallback: 'Failed to grant credits' })
}

// LEDGER_PAGE_SIZE is how many entries a page of the admin ledger shows.
export const LEDGER_PAGE_SIZE = 50

// listLedger returns a page of the ledger, newest first, as
// { entries, nextCursor }; empty filters match everything.
export function listLedger({ product = '', org = '', user = '', cursor = '' } = {}) {
  const query = new URLSearchParams({ limit: String(LEDGER_PAGE_SIZE) })
  for (const [k, v] of Object.entries({ product, org, user, cursor })) {
    if (v) query.set(k, v)
  }
  return request(`/ledger?${query}`, { fallback: 'Failed to load ledger' })
}

// viewerRequest reads as the user a product-issued view token names: the
// token alone says which product, org and user. Failures throw an Error
// carrying the HTTP status (401 once the token has expired).
async function viewerRequest(path, token, fallback) {
  const res = await fetch(`${API_BASE_URL}${path}`, { headers: { Authorization: `Bearer ${token}` } })
  if (!res.ok) throw await httpError(res, `${fallback} (${res.status})`)
  return res.json()
}

// fetchViewerBalance returns the view token's user's balance: { product,
// org, user, limited, balance, available, plan, windows, grants }.
export function fetchViewerBalance(token) {
  return viewerRequest('/balances', token, 'Failed to load your balance')
}

// listViewerLedger returns a page of the view token's user's history,
// newest first, as { entries, nextCursor }.
export function listViewerLedger(token, cursor = '') {
  const query = new URLSearchParams({ limit: String(LEDGER_PAGE_SIZE) })
  if (cursor) query.set('cursor', cursor)
  return viewerRequest(`/ledger?${query}`, token, 'Failed to load your history')
}
