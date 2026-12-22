import { expect, test } from '@playwright/test'
import { csrfToken, login } from './helpers'

test('manual servers keep their disabled state and can clear the published address on mobile', async ({ page }) => {
  await login(page)
  await page.setViewportSize({ width: 320, height: 812 })
  const load = page.waitForRequest(request => new URL(request.url()).pathname.endsWith('/api/load'))
  await page.goto('nodes')
  expect(new URL((await load).url()).searchParams.get('clients')).toBe('none')

  await page.getByRole('button', { name: 'Pair panels', exact: true }).click()
  await expect(page.getByText('Current role: Standalone', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'Panel pairing and roles', exact: true }).click()
  await page.getByRole('button', { name: 'Add server manually' }).click()
  const name = `Manual node ${Date.now()}`
  const host = 'very-long-address-for-mobile-layout.example.org'
  const dialog = page.getByRole('dialog')
  const address = dialog.getByRole('textbox', { name: 'Address for clients' })
  const save = dialog.getByRole('button', { name: 'Save', exact: true })
  await dialog.getByRole('textbox', { name: 'Name' }).fill(name)
  await address.fill(host)
  await dialog.getByText('Enable', { exact: true }).click()
  const created = page.waitForResponse(reply => reply.request().method() === 'POST' && reply.url().endsWith('/api/nodes'))
  await save.click()
  const body = await (await created).json()
  expect(body.success).toBe(true)
  const uuid = body.obj.uuid as string
  try {
    const row = page.getByRole('row').filter({ hasText: name })
    await expect(row).toContainText('Disabled')
    await expect(row).toContainText(host)
    const table = page.locator('.nodes-page .nexus-dense-table')
    await expect.poll(() => table.evaluate(el => el.scrollWidth - el.clientWidth)).toBeLessThanOrEqual(1)
    await row.getByRole('button', { name: 'Edit', exact: true }).click()
    await expect(address).toHaveValue(host)
    await address.clear()
    await save.click()
    await expect(dialog).toBeHidden()
    await expect(row.locator('[data-column-key="linkHost"]')).toContainText('—')
    await expect(row).toContainText('Disabled')
  } finally {
    const removed = await page.request.delete(`api/nodes/${uuid}`, { headers: { 'X-CSRF-Token': await csrfToken(page) } })
    expect((await removed.json()).success).toBe(true)
  }
})
