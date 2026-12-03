import { expect, test } from '@playwright/test'

import { E2E_SEEDED_POST_TITLE } from './constants'
import { signIn } from './helpers'

test('calendar distinguishes drafts from scheduled posts in both themes and labels drafts in the list', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 })
  const scheduledTitle = 'Calendar scheduled fixture'

  await page.route('**/v1/teams/*/posts', async (route) => {
    const response = await route.fetch()
    const body = await response.json() as { items?: Array<{ id: string; title: string; status: string }> }
    const draft = body.items?.find((post) => post.title === E2E_SEEDED_POST_TITLE)
    if (draft) {
      body.items?.push({ ...draft, id: 'calendar-scheduled-fixture', title: scheduledTitle, status: 'pending' })
    }
    await route.fulfill({ response, json: body })
  })

  await signIn(page)
  await page.getByRole('button', { name: 'Calendar', exact: true }).click()
  const grid = page.getByRole('grid')
  const draft = grid.getByRole('button', { name: new RegExp(E2E_SEEDED_POST_TITLE) })
  const scheduled = grid.getByRole('button', { name: new RegExp(scheduledTitle) })

  await expect(draft.getByText('Draft', { exact: true })).toBeVisible()
  await expect(scheduled.getByText('Draft', { exact: true })).toHaveCount(0)

  for (const theme of ['light', 'dark']) {
    await page.evaluate((value) => document.documentElement.setAttribute('data-theme', value), theme)
    const scheduledBackground = await scheduled.evaluate((element) => getComputedStyle(element).backgroundColor)
    await expect(draft).not.toHaveCSS('background-color', scheduledBackground)
  }

  await page.getByRole('tab', { name: 'List', exact: true }).click()
  await expect(page.getByRole('article').filter({ hasText: E2E_SEEDED_POST_TITLE }).getByText('Draft', { exact: true })).toBeVisible()
})
