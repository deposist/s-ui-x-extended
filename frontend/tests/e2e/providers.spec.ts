import { expect, test } from '@playwright/test'

import { login, pickType } from './helpers'

test('providers survive a reload and can supply a selector without static members', async ({ page }) => {
  test.setTimeout(90_000)
  const suffix = Date.now()
  const provider = 'list-' + suffix
  const group = 'choice-' + suffix
  await login(page)
  await page.getByRole('link', { name: 'Providers', exact: true }).click()
  await expect(page).toHaveURL(/\/providers$/)
  await page.getByRole('button', { name: 'Add', exact: true }).first().click()
  const dialog = page.getByRole('dialog')
  await pickType(page, dialog, 'Inline')
  await dialog.getByRole('textbox', { name: 'Tag', exact: true }).fill(provider)
  const list = dialog.locator('textarea:not([readonly])').first()
  const save = dialog.getByRole('button', { name: 'Save', exact: true })
  for (const bad of ['[{', '{}', '["tag"]']) {
    await list.fill(bad)
    await expect(list).toHaveValue(bad)
    await expect(save).toBeDisabled()
  }
  await list.fill(JSON.stringify([{ type: 'direct', tag: 'local-' + suffix }]))
  await save.click()
  await expect(page.getByText(provider, { exact: true })).toBeVisible()
  await page.reload()
  await expect(page.getByText(provider, { exact: true })).toBeVisible()

  await page.goto('outbounds')
  await page.getByRole('button', { name: 'Add', exact: true }).first().click()
  await pickType(page, dialog, 'Selector')
  await dialog.getByRole('textbox', { name: 'Tag', exact: true }).fill(group)
  await dialog.getByRole('combobox', { name: 'Providers', exact: true }).fill(provider)
  await page.getByRole('option', { name: provider, exact: true }).click()
  await page.keyboard.press('Tab')
  await save.click()
  await expect(page.getByText(group, { exact: true })).toBeVisible()
  await page.reload()
  const row = page.getByRole('row').filter({ hasText: group })
  await row.getByRole('button', { name: 'Edit' }).click()
  await expect(dialog.getByText(provider, { exact: true })).toBeVisible()
})
