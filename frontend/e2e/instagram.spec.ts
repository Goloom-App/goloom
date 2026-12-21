import { expect, test } from '@playwright/test'
import { colorForProvider } from '../src/mappers'
import { e2eBootstrapToken } from './constants'
import { signIn } from './helpers'

test('start Professional Instagram authorization with selected operator app', async ({ page }) => {
  await page.route('**/v1/provider-instances*', route => route.fulfill({ json: { items: [{
    id: 'ig-app', provider: 'instagram', name: 'Team app', instance_url: 'https://graph.instagram.com', scopes: [],
  }] } }))
  await page.route('**/accounts/oauth/instagram/start', route => route.fulfill({
    json: { authorization_url: 'https://www.instagram.com/oauth/authorize' },
  }))
  await page.route('https://www.instagram.com/oauth/authorize', route => route.fulfill({ body: 'Test login' }))
  await signIn(page)
  await page.getByRole('button', { name: 'Accounts', exact: true }).click()
  const form = page.locator('.glass-panel').filter({ has: page.getByRole('heading', { name: 'Connect an account' }) })
  await form.getByRole('combobox', { name: 'Provider', exact: true }).selectOption('instagram')
  await form.getByLabel('Registered instance').selectOption('ig-app')
  const start = page.waitForRequest('**/accounts/oauth/instagram/start')
  await form.getByRole('button', { name: 'Authorize in browser' }).click()
  expect((await start).postDataJSON().provider_instance_id).toBe('ig-app')
  await expect(page).toHaveURL('https://www.instagram.com/oauth/authorize')
})

test('schedule one Instagram JPEG after destination validation', async ({ page, request: api }) => {
  const otherTeam = await api.post('/v1/teams', {
    headers: { Authorization: `Bearer ${e2eBootstrapToken()}` },
    data: { name: `E2E Instagram secondary ${Date.now()}` },
  })
  expect(otherTeam.ok()).toBeTruthy()
  await page.route('**/v1/teams/*/accounts', route => {
    const teamId = new URL(route.request().url()).pathname.split('/')[3]
    return route.fulfill({ json: { items: [{
      id: `ig-${teamId}`, provider: 'instagram', username: 'test.creator', instance_url: 'https://graph.instagram.com',
      auth_type: 'oauth_token', team_id: teamId,
    }] } })
  })
  let publicMediaConfigured = false
  await page.route('**/posts/validate', route => route.fulfill({ json: {
    valid: publicMediaConfigured,
    destinations: publicMediaConfigured ? [] : [{ media_error: 'instagram_public_media_required' }],
  } }))
  await page.route('**/v1/teams/*/posts', route => route.request().method() === 'POST'
    ? route.fulfill({ json: { ...route.request().postDataJSON(), id: 'scheduled-ig', status: 'scheduled' } })
    : route.continue())
  await signIn(page)
  await page.getByRole('button', { name: 'Calendar', exact: true }).click()
  await page.getByRole('button', { name: 'New Post' }).click()
  const composer = page.getByTestId('composer-view')
  const chip = composer.getByTestId('composer-destination-toggle').filter({ hasText: 'test.creator' })
  if ((await chip.getAttribute('aria-pressed')) !== 'true') await chip.click()
  await composer.getByLabel(/message.*all destinations/i).fill('Photo caption')
  const schedule = composer.getByRole('button', { name: /schedule post/i })
  await expect(schedule).toBeDisabled()
  const jpeg = await page.evaluate(() => { const canvas = document.createElement('canvas'); canvas.height = canvas.width; return canvas.toDataURL('image/jpeg').split(',')[1] })
  await composer.locator('input[type=file]').first().setInputFiles({
    name: 'photo.jpg', mimeType: 'image/jpeg', buffer: Buffer.from(jpeg, 'base64'),
  })
  await schedule.click()
  await expect(composer.getByRole('alert')).toContainText('public HTTPS media URL')
  publicMediaConfigured = true
  const created = page.waitForRequest(request => /\/teams\/[^/]+\/posts$/.test(request.url()) && request.method() === 'POST')
  await schedule.click()
  const request = await created
  const teamId = new URL(request.url()).pathname.split('/')[3]
  const payload = request.postDataJSON()
  expect(payload.target_accounts).toEqual([`ig-${teamId}`])
  expect(payload.media_ids).toHaveLength(1)
  expect(payload.content).toBe('Photo caption')
})

test('Instagram avatar fallback follows team brand', () => {
  expect(colorForProvider('instagram')).toBe('var(--brand-primary)')
})

test('account editor shows manual credentials only for supported providers', async ({ page }) => {
  await page.route('**/v1/teams/*/accounts', route => {
    const teamId = new URL(route.request().url()).pathname.split('/')[3]
    return route.fulfill({ json: { items: ['instagram', 'mastodon'].map(provider => ({
      id: `${provider}-${teamId}`, provider, username: `${provider}.editor`, team_id: teamId,
      instance_url: 'https://example.org', auth_type: 'oauth_token',
    })) } })
  })
  await signIn(page)
  await page.getByRole('button', { name: 'Accounts', exact: true }).click()
  const edit = (provider: string) => page.locator('.account-card').filter({ hasText: `${provider}.editor` })
    .getByRole('button', { name: 'Edit', exact: true }).click()
  const form = page.locator('.edit-account-form')
  await edit('instagram')
  await expect(form).toBeVisible()
  await expect(form.getByLabel('Access token (manual)')).toHaveCount(0)
  await expect(form.getByLabel('Refresh token (optional)')).toHaveCount(0)
  await edit('mastodon')
  await form.getByText('Advanced configuration').click()
  await expect(form.getByLabel('Access token (manual)')).toBeVisible()
  await expect(form.getByLabel('Refresh token (optional)')).toBeVisible()
})
