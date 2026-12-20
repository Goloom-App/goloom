import { test, expect } from '@playwright/test'
import { e2eBootstrapToken } from './constants'
import { createAITeam, signIn } from './helpers'

test('AI Generator reports a job that fails after submission', async ({ page, baseURL }) => {
  const teamId = await createAITeam(baseURL!, e2eBootstrapToken())
  let jobStatus: 'pending' | 'failed' = 'pending'
  const job = () => ({
    id: 'failed-generation', team_id: teamId, author_user_id: 'user', type: 'voice_engine',
    status: jobStatus, payload: { params: { target_account_ids: ['test-account'] } },
    result: null, error_message: jobStatus === 'failed' ? 'provider returned internal details' : '',
    created_at: new Date().toISOString(), updated_at: new Date().toISOString(), completed_at: null,
  })

  await page.route(`**/v1/teams/${teamId}/accounts`, (route) => route.fulfill({ json: { items: [
    { id: 'test-account', team_id: teamId, provider: 'mastodon', username: 'test', instance_url: 'https://example.com' },
  ] } }))
  await page.route(`**/v1/teams/${teamId}/ai-jobs`, (route) => route.fulfill({ json: { items: jobStatus === 'pending' ? [] : [job()] } }))
  await page.route(`**/v1/teams/${teamId}/ai-trigger`, (route) => route.fulfill({ status: 202, json: { job_id: 'failed-generation', status: 'pending' } }))

  await signIn(page)
  await page.goto(`/?team=${teamId}`)
  await page.getByRole('button', { name: 'AI Generator', exact: true }).click()
  await page.getByTestId('gen-occasion').fill('A test announcement')
  await page.getByTestId('gen-dest-test-account').click()
  await page.getByTestId('gen-generate').click()
  await expect(page.getByTestId('gen-status-success')).toHaveText('Generierung gestartet')

  jobStatus = 'failed'
  await expect(page.getByTestId('gen-status-error')).toBeVisible({ timeout: 10_000 })
  await expect(page.getByTestId('gen-status-error')).toHaveText('Generierung fehlgeschlagen. Bitte AI-Einstellungen prüfen und erneut versuchen.')
  await expect(page.getByTestId('gen-status-success')).toHaveCount(0)
  await expect(page.getByText('provider returned internal details')).toHaveCount(0)
})
