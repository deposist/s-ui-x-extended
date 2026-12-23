import { expect, test, type Page } from '@playwright/test'
import { csrfToken, login } from './helpers'
import { panelDefaults } from '../../src/views/panelSettings'
import { telegramSettingKeys } from '../../src/views/telegramSettingsPayload'
import { paidDefaults } from '../../src/views/paidsub/paidSettings'
import { panelSections, settingGuide } from '../../src/views/settingsGuide'

type Settings = Record<string, string>
const getSettings = async (page: Page): Promise<Settings> => {
  const result = await (await page.request.get('api/settings')).json()
  expect(result.success).toBe(true)
  return result.obj
}

const patch = async (page: Page, values: Settings) => {
  const response = await page.request.post('api/save', {
    headers: { 'X-CSRF-Token': await csrfToken(page) },
    form: { object: 'settings', action: 'set', data: JSON.stringify(values) },
  })
  expect((await response.json()).success).toBe(true)
}

const save = async (page: Page, expected: Settings) => {
  const button = page.getByRole('button', { name: 'Save', exact: true })
  await expect(button).toBeEnabled()
  const pending = page.waitForResponse(r => r.url().endsWith('/api/save') && r.request().method() === 'POST')
  await button.click()
  const response = await pending
  expect((await response.json()).success).toBe(true)
  const form = new URLSearchParams(response.request().postData() ?? '')
  expect(JSON.parse(form.get('data') ?? '{}')).toEqual(expected)
  await expect(button).toBeDisabled()
}

test('every active settings key returned by the panel has an editor', async ({ page }) => {
  test.setTimeout(150_000)
  await login(page)
  const settings = await getSettings(page)
  // The nine global AmneziaWG settings are retained for older clients only.
  // Their replacements live in each managed endpoint.
  const legacy = new Set(['awgEnabled', 'awgEndpointTag', 'awgPublicEndpoint', 'awgSubnet', 'awgDNS',
    'awgDefaultDeviceLimit', 'awgReconcileIntervalSec', 'awgStatsIntervalSec', 'awgMTU'])
  const keys = (fields: string[]) => Array.from(new Set(fields.map(key => key.replace(/HasSecret$/, '')))).sort()
  const editable = keys([
    ...Object.keys(panelDefaults), ...telegramSettingKeys, ...Object.keys(paidDefaults),
    'updateChannel', 'ruleSetDownloadMode', 'ruleSetDownloadOutbound',
  ])
  expect(keys(Object.keys(settings).filter(key => !legacy.has(key)))).toEqual(editable)

  const checkSection = async (target: string) => {
    const entries = settingGuide.filter(entry => entry.target === target)
    for (const { key } of entries) {
      if (key === 'telegramOutboundTag' || key === 'paidSubOutboundTag') continue
      const field = key === 'ruleSetDownloadOutbound' ? 'ruleSetDownloadMode' : key
      await expect(page.locator('[data-setting="' + field + '"]:visible'), key).toHaveCount(1)
    }
    // The outbound picker replaces the proxy credentials. Inspect both
    // variants without saving a change to either bot's connection.
    if (target === 'telegram' || target === 'bot') {
      const prefix = target === 'telegram' ? 'telegram' : 'paidSub'
      await page.locator('[data-setting="' + prefix + 'TransportMode"] .v-field').click()
      await page.getByRole('option', { name: 'Outbound (sing-box)', exact: true }).click()
      await expect(page.locator('[data-setting="' + prefix + 'OutboundTag"]')).toBeVisible()
    }
  }

  await page.goto('settings')
  for (const [index, section] of panelSections.entries()) {
    if (!settingGuide.some(entry => entry.target === section.value)) continue
    await page.getByRole('tab').nth(index).click()
    await checkSection(section.value)
  }
  await page.goto('telegram')
  await checkSection('telegram')
  await page.goto('paid-subscriptions')
  for (const [target, name] of Object.entries({ autoreg: 'Auto-registration', payments: 'Payments', messages: 'Messages', bot: 'Bot' })) {
    await page.getByRole('tab', { name, exact: true }).click()
    await checkSection(target)
  }
  await page.goto('rules?preset=regional')
  await checkSection('rules')
})

test('security settings validate edits and preserve a concurrent change after saving', async ({ page }) => {
  await login(page)
  const before = await getSettings(page)
  const auditRetentionDays = before.auditRetentionDays === '0' ? '7' : '0'
  const ipHistoryRetentionDays = before.ipHistoryRetentionDays === '12' ? '15' : '12'
  try {
    await page.goto('settings?tab=security')
    const audit = page.getByRole('spinbutton', { name: 'Activity log' })
    const saveButton = page.getByRole('button', { name: 'Save', exact: true })
    await expect(audit).toHaveValue(before.auditRetentionDays)
    await expect(saveButton).toBeDisabled()
    await audit.fill('-1')
    await expect(page.getByText('Enter a whole number from 0 to 106751.')).toBeVisible()
    await expect(saveButton).toBeDisabled()
    await audit.fill(auditRetentionDays)
    await patch(page, { ipHistoryRetentionDays })
    await save(page, { auditRetentionDays })
    await page.reload()
    await expect(audit).toHaveValue(auditRetentionDays)
    await expect(page.getByRole('spinbutton', { name: 'IP address history' })).toHaveValue(ipHistoryRetentionDays)
    await page.getByText('Issue and renew automatically', { exact: true }).click()
    await expect(page.getByText(/Automatic issuance requires/)).toBeVisible()
    await expect(page.getByText(/After issuance the panel/)).toBeVisible()
    const target = page.getByRole('textbox', { name: 'Public IP address' })
    await target.fill('127.0.0.1')
    await expect(page.getByText(/Local addresses are not eligible/)).toBeVisible()
    await expect(saveButton).toBeDisabled()
  } finally {
    await patch(page, { auditRetentionDays: before.auditRetentionDays, ipHistoryRetentionDays: before.ipHistoryRetentionDays })
  }
})

test('JSON subscriptions reject invalid shapes and save only the edited fields', async ({ page }) => {
  await login(page)
  const before = await getSettings(page)
  try {
    await page.goto('settings?tab=json')
    const fragment = page.getByRole('textbox', { name: 'Fragmentation (fragment)' })
    const noises = page.getByRole('textbox', { name: 'Extra packets (noises)' })
    await expect(fragment).toBeVisible()
    await fragment.fill('null')
    await noises.fill('{}')
    await expect(page.getByText(/Enter a JSON object/)).toBeVisible()
    await expect(page.getByText(/Enter a JSON array/)).toBeVisible()
    await expect(page.getByRole('button', { name: 'Save', exact: true })).toBeDisabled()
    await fragment.fill('{}')
    await noises.fill('[]')
    await save(page, { subJsonFragment: '{}', subJsonNoises: '[]' })
    await page.reload()
    await expect(fragment).toHaveValue('{}')
    await expect(noises).toHaveValue('[]')
  } finally {
    await patch(page, { subJsonFragment: before.subJsonFragment, subJsonNoises: before.subJsonNoises })
  }
})

test('Stars refund policy is saved independently of payment tokens', async ({ page }) => {
  await login(page)
  const before = await getSettings(page)
  try {
    await page.goto('paid-subscriptions')
    await page.getByRole('tab', { name: 'Payments', exact: true }).click()
    await expect(page.getByText(/Administrators choose separately/)).toBeVisible()
    await page.getByText('Reverse benefits on Stars refunds', { exact: true }).click()
    const paidSubRefundRevoke = before.paidSubRefundRevoke === 'true' ? 'false' : 'true'
    await save(page, { paidSubRefundRevoke })
    expect((await getSettings(page)).paidSubRefundRevoke).toBe(paidSubRefundRevoke)
  } finally {
    await patch(page, { paidSubRefundRevoke: before.paidSubRefundRevoke })
  }
})

test('a failed settings load never enables saving placeholder defaults', async ({ page }) => {
  await login(page)
  await page.route('**/api/settings', route => route.fulfill({ json: { success: false, msg: 'test' } }))
  await page.goto('settings?tab=security')
  await expect(page.getByText(/The settings could not be loaded/)).toBeVisible()
  const button = page.getByRole('button', { name: 'Save', exact: true })
  await expect(button).toBeDisabled()
  await page.unroute('**/api/settings')
  await page.getByRole('button', { name: 'Retry' }).click()
  await expect(page.getByText(/The settings could not be loaded/)).toHaveCount(0)
  await expect(button).toBeDisabled()
})

test('Russian security help stays readable on a phone and settings info works from the keyboard', async ({ page, context }, testInfo) => {
  await login(page)
  const mobile = await context.newPage()
  await mobile.setViewportSize({ width: 360, height: 800 })
  await mobile.addInitScript(() => {
    window.localStorage.setItem('locale', 'ru')
    window.localStorage.setItem('sui:ui:mode', 'nexus')
  })
  await mobile.goto('settings?tab=security')
  await expect(mobile.getByRole('spinbutton', { name: 'Журнал действий' })).toBeVisible()
  await expect(mobile.getByText(/Значение 0 отключает автоматическую очистку/)).toBeVisible()
  await expect(mobile.getByText(/На этот TCP-порт должны приходить запросы/)).toBeVisible()
  const overflow = await mobile.locator('.runtime-grid, .runtime-card, .runtime-card .v-messages__message')
    .evaluateAll(nodes => nodes.filter(n => n.scrollWidth > n.clientWidth + 1).map(n => n.className))
  expect(overflow).toEqual([])
  await mobile.screenshot({ path: testInfo.outputPath('security-ru-mobile.png'), fullPage: true })
  const actionOverflow = await mobile.locator('.settings-actions button').evaluateAll(nodes =>
    nodes.some(button => button.scrollWidth > button.clientWidth + 1))
  expect(actionOverflow).toBe(false)
  await mobile.locator('.settings-section-picker .v-field').click()
  await mobile.getByRole('option', { name: 'Интерфейс', exact: true }).click()
  const info = mobile.getByRole('button', { name: /На каком адресе принимать подключения/ })
  await mobile.getByRole('textbox', { name: 'Адрес', exact: true }).focus()
  await mobile.keyboard.press('Tab')
  await expect(info).toBeFocused()
  await expect(mobile.locator('.v-tooltip .v-overlay__content:visible')).toContainText('127.0.0.1 для доступа только с этого сервера')
  await mobile.keyboard.press('Escape')
  await mobile.close()
})

test('core trust presets keep the input visible before and after editing', async ({ page }, testInfo) => {
  await login(page)
  await page.goto('settings?tab=basics')
  const classic = await page.locator('html').getAttribute('data-ui-mode') === 'classic'
  if (classic) await page.getByRole('button', { name: 'Certificate Trust', exact: true }).click()
  const preset = page.locator('.v-select').filter({ has: page.getByRole('combobox', { name: 'Preset' }) })
  await expect(preset).toContainText('Default')
  await expect(preset).toContainText('checks server certificates')
  await preset.locator('.v-field').click()
  await page.getByRole('option', { name: 'Custom CA file', exact: true }).click()
  const paths = page.getByRole('textbox', { name: /CA file paths/i })
  await expect(paths).toBeVisible()
  await paths.fill('/srv/ca.pem')
  await paths.fill('')
  await expect(paths).toBeVisible()
  if (classic) await page.getByRole('button', { name: 'Experimental features', exact: true }).click()
  await expect(page.getByText('Measure delay with a second request', { exact: true })).toBeVisible()
  const clipped = await page.locator('.settings-section-card:visible').evaluateAll(cards =>
    cards.filter(card => card.scrollHeight > card.clientHeight + 2)
      .map(card => card.querySelector('.v-card-title')?.textContent))
  expect(clipped).toEqual([])
  await page.screenshot({ path: testInfo.outputPath('core.png'), fullPage: true })
})

test('Telegram settings reject an invalid CPU threshold and leave credentials untouched', async ({ page }) => {
  await login(page)
  const before = await getSettings(page)
  try {
    await page.goto('telegram')
    const threshold = page.getByRole('spinbutton', { name: 'CPU Threshold' })
    await expect(threshold).toHaveValue(before.telegramCpuThreshold)
    await threshold.fill('101')
    await expect(page.getByText('Enter a whole number from 1 to 100.')).toBeVisible()
    await expect(page.getByRole('button', { name: 'Save', exact: true })).toBeDisabled()
    const telegramCpuThreshold = before.telegramCpuThreshold === '85' ? '88' : '85'
    await threshold.fill(telegramCpuThreshold)
    await save(page, { telegramCpuThreshold })
    await page.reload()
    await expect(threshold).toHaveValue(telegramCpuThreshold)
  } finally {
    await patch(page, { telegramCpuThreshold: before.telegramCpuThreshold })
  }
})

test('panel listeners and TLS files are checked together before a restart', async ({ page }) => {
  await login(page)
  const before = await getSettings(page)
  await page.goto('settings')
  const port = page.getByRole('spinbutton', { name: 'Port', exact: true })
  const saveButton = page.getByRole('button', { name: 'Save', exact: true })
  await expect(port).toHaveValue(before.webPort)
  const address = page.getByRole('textbox', { name: 'Panel URI', exact: true })
  await address.fill('https://panel.example/app/?client=')
  await expect(page.getByText(/Enter a full HTTP or HTTPS address/)).toBeVisible()
  await expect(saveButton).toBeDisabled()
  await address.fill(before.webURI)
  await port.fill(before.subPort)
  await expect(page.getByText(/cannot share this address and port/)).toBeVisible()
  await expect(saveButton).toBeDisabled()
  await port.fill(before.webPort)
  await page.getByRole('textbox', { name: 'SSL Certificate Path', exact: true }).fill('/srv/panel.crt')
  await expect(page.getByText(/requires both the certificate and its private key/)).toBeVisible()
  await expect(saveButton).toBeDisabled()
  await page.getByRole('textbox', { name: 'SSL Key Path', exact: true }).fill('/srv/panel.key')
  await expect(saveButton).toBeEnabled()
})

test('editing a saved backup passphrase cannot silently delete it', async ({ page }) => {
  await login(page)
  const saved = {
    ...await getSettings(page), telegramEnabled: 'true', telegramBackupEnabled: 'false',
    telegramBackupPassphrase: '••• stored •••', telegramBackupPassphraseHasSecret: 'true',
  }
  await page.route('**/api/settings', route => route.fulfill({ json: { success: true, msg: '', obj: saved } }))
  await page.route('**/api/save', async route => {
    const form = new URLSearchParams(route.request().postData() ?? '')
    const patch = JSON.parse(form.get('data') ?? '{}')
    Object.assign(saved, patch)
    if (patch.telegramBackupPassphrase === '') saved.telegramBackupPassphraseHasSecret = 'false'
    await route.fulfill({ json: { success: true, msg: '', obj: { settings: saved } } })
  })
  await page.goto('telegram')
  const button = page.getByRole('button', { name: 'Save', exact: true })
  await page.getByRole('button', { name: 'Edit Backup passphrase' }).click()
  await expect(button).toBeDisabled()
  const input = page.getByLabel('Backup passphrase', { exact: true })
  await expect(input).toHaveValue('')
  await input.fill('short')
  await expect(page.getByText('Use at least 12 characters.', { exact: true })).toBeVisible()
  await input.fill('')
  await expect(button).toBeDisabled()
  await page.getByRole('spinbutton', { name: 'CPU Threshold' }).fill('87')
  await save(page, { telegramCpuThreshold: '87' })
  await page.getByText('Remove the stored passphrase when saving', { exact: true }).click()
  await save(page, { telegramBackupPassphrase: '' })
  await expect(page.getByText('Remove the stored passphrase when saving', { exact: true })).toHaveCount(0)
})

test('settings search opens the right controls and protects unsaved edits', async ({ page }, testInfo) => {
  await login(page)
  await page.goto('settings')
  const open = page.getByRole('button', { name: 'Find a setting', exact: true })
  const query = page.getByRole('textbox', { name: 'Search settings' })
  const dialog = page.getByRole('dialog')
  await open.click()
  await query.fill('ipHistoryRetentionDays')
  await expect(dialog.getByText('IP address history', { exact: true })).toBeVisible()
  await query.press('Enter')
  const history = page.getByRole('spinbutton', { name: 'IP address history' })
  await expect(history).toBeFocused()
  await expect(page).toHaveURL(/tab=security/)
  const before = await history.inputValue()
  await history.fill('47')
  await open.click()
  await query.fill('paidSubRefundRevoke')
  const payments = dialog.getByRole('button', { name: /Reverse benefits on Stars refunds/ })
  await expect(payments).toBeDisabled()
  await expect(dialog.getByText(/Save your changes before leaving/)).toBeVisible()
  await query.press('Escape')
  await expect(history).toHaveValue('47')
  await history.fill(before)
  await open.click()
  await query.fill('Stars')
  await expect(payments).toBeEnabled()
  await page.screenshot({ animations: 'disabled', path: testInfo.outputPath('guide.png') })
  await payments.click()
  await expect(page).toHaveURL(/paid-subscriptions.*tab=payments/)
  await expect(page.getByRole('checkbox', { name: 'Reverse benefits on Stars refunds' })).toBeFocused()
})

test('settings search works on a narrow Russian screen', async ({ page, context }, testInfo) => {
  await login(page)
  const mobile = await context.newPage()
  await mobile.setViewportSize({ width: 320, height: 700 })
  await mobile.addInitScript(() => window.localStorage.setItem('locale', 'ru'))
  await mobile.goto('settings')
  await mobile.getByRole('button', { name: 'Найти настройку' }).click()
  const query = mobile.getByRole('textbox', { name: 'Поиск по настройкам' })
  await query.fill('история ip')
  const result = mobile.getByRole('button', { name: /Безопасность История IP-адресов/ })
  await expect(result).toBeVisible()
  const tooWide = await mobile.locator('.guide-result, .settings-navigation').evaluateAll(nodes =>
    nodes.filter(node => node.scrollWidth > node.clientWidth + 1).map(node => node.className))
  expect(tooWide).toEqual([])
  await mobile.screenshot({ animations: 'disabled', path: testInfo.outputPath('guide-ru-mobile.png') })
  await result.click()
  await expect(mobile.getByRole('spinbutton', { name: 'История IP-адресов' })).toBeFocused()
  await mobile.close()
})

test('settings search opens conditional core controls, Telegram and regional downloads', async ({ page }) => {
  await login(page)
  const go = async (key: string) => {
    await page.goto('settings')
    await page.getByRole('button', { name: 'Find a setting', exact: true }).click()
    const query = page.getByRole('textbox', { name: 'Search settings' })
    await query.fill(key)
    await query.press('Enter')
  }
  await go('experimental.cache_file.store_subscriptions')
  await expect(page).toHaveURL(/tab=basics/)
  await expect(page.locator('[data-setting="experimental.cache_file.enabled"] input')).toBeFocused()
  await expect(page.getByRole('button', { name: 'Save', exact: true })).toBeDisabled()
  await go('telegramCpuThreshold')
  await expect(page.getByRole('spinbutton', { name: 'CPU Threshold' })).toBeFocused()
  await go('ruleSetDownloadOutbound')
  await expect(page).toHaveURL(/rules.*preset=regional/)
  await expect(page.locator('.regional-preset-drawer__body')).toBeVisible()
  await expect(page.locator('[data-setting="ruleSetDownloadMode"] input').first()).toBeFocused()
})

test('installed release notes switch language and keep project links usable on mobile', async ({ page }) => {
  await login(page)
  const issue = 'https://github.com/deposist/s-ui-x-extended/issues/11'
  let notes = [
    '# S-UI-X Extended 1.1.2', '## Русский', '### Подписки', '- Форматы [#11](' + issue + ')',
    '## English', '### Subscriptions', '- Formats [#11](' + issue + ')',
    'A [plain link](https://example.org/other) and <b>literal markup</b>.',
  ].join('\n')
  await page.route('**/api/update/status', route => route.fulfill({ json: {
    success: true, msg: '', obj: {
      current: '1.1.2', latest: 'v1.1.2', channel: 'main', updateAvailable: false, releaseNotes: notes,
    },
  } }))
  await page.setViewportSize({ width: 360, height: 780 })
  await page.goto('settings?tab=maintenance')
  const region = page.getByRole('region', { name: 'Release notes' })
  await expect(region.getByText('Subscriptions', { exact: true })).toBeVisible()
  await expect(region.getByText('Подписки', { exact: true })).toHaveCount(0)
  await expect(region.getByText(/literal markup/)).toHaveText(/<b>literal markup<\/b>/)
  await expect(region.locator('a')).toHaveCount(1)
  await expect(region.getByRole('link', { name: '#11' })).toHaveAttribute('href', issue)
  await expect(region.getByRole('link', { name: '#11' })).toHaveAttribute('rel', 'noopener noreferrer')
  await page.getByRole('button', { name: 'Русский', exact: true }).click()
  await expect(region.getByText('Подписки', { exact: true })).toBeVisible()
  await expect(region.getByText('Subscriptions', { exact: true })).toHaveCount(0)
  await expect(region).toHaveAttribute('lang', 'ru')
  expect(await region.evaluate(node => node.scrollWidth <= node.clientWidth + 1)).toBe(true)
  notes = '## Changes\n\n- A previous single-language release.'
  await page.reload()
  await expect(region.getByText('A previous single-language release.')).toBeVisible()
  await expect(page.locator('.release-notes .v-btn-toggle')).toHaveCount(0)
})
