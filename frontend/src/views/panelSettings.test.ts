import { describe, expect, it } from 'vitest'
import { panelChanges, panelDefaults, panelErrors, panelTabForField, selectPanelSettings } from './panelSettings'
import { settingsPatch } from './settingsForm'
import { STORED_SECRET_PLACEHOLDER } from '@/components/settingsSecretField'

const t = (key: string) => key

describe('panel settings', () => {
  it('locates the session and format switches separately from their detail fields', () => {
    expect(panelTabForField('forceCookieSecure')).toBe('t8')
    expect(panelTabForField('sessionSameSiteStrict')).toBe('t8')
    expect(panelTabForField('subJsonEnable')).toBe('t2')
    expect(panelTabForField('subClashEnable')).toBe('t2')
  })

  it('never writes defaults after a failed load or settings owned by other screens', () => {
    const all = { webPort: '9443', paidSubEnabled: 'true', telegramBotToken: 'hidden', updateChannel: 'beta' }
    expect(panelChanges(panelDefaults, null)).toEqual({})
    const saved = selectPanelSettings(all)
    expect(saved.webPort).toBe('9443')
    expect(saved).not.toHaveProperty('telegramBotToken')
    expect(panelChanges({ ...saved, ...all, auditRetentionDays: '0' }, saved)).toEqual({ auditRetentionDays: '0' })
  })

  it('preserves an unchanged legacy traffic setting and accepts zero for the two cleanup jobs', () => {
    const saved = { ...panelDefaults, trafficAge: '0' }
    const draft = { ...saved, ipHistoryRetentionDays: '0', auditRetentionDays: '0' }
    expect(panelErrors(draft, panelChanges(draft, saved), t)).toEqual({})
    expect(panelChanges(draft, saved)).not.toHaveProperty('trafficAge')
  })

  it.each([
    ['trafficAge', '0', 't1'], ['webPort', '', 't1'], ['sessionMaxAge', '-1', 't1'],
    ['subRateLimitPerIP', '0', 't2'], ['subRateLimitPerIP', '10001', 't2'], ['subPort', '65536', 't2'],
    ['auditRetentionDays', '106752', 't8'], ['ipHistoryRetentionDays', '-1', 't8'],
    ['observabilityMemoryCapMB', '1025', 't8'], ['ipCertChallengePort', '1.5', 't8'],
    ['subJsonFragment', 'null', 't3'], ['subJsonFragment', '[]', 't3'], ['subJsonFragment', '{', 't3'],
    ['subJsonNoises', '{}', 't3'], ['subJsonNoises', 'false', 't3'], ['subJsonNoises', 'null', 't3'],
  ])('flags %s = %s on the correct tab', (field, value, tab) => {
    const draft = { ...panelDefaults, [field]: value }
    expect(panelErrors(draft, panelChanges(draft, panelDefaults), t)).toHaveProperty(field)
    expect(panelTabForField(field)).toBe(tab)
  })

  it('allows optional JSON only in its expected shape', () => {
    const draft = { ...panelDefaults, subJsonFragment: '{}', subJsonNoises: '[]' }
    expect(panelErrors(draft, panelChanges(draft, panelDefaults), t)).toEqual({})
    expect(panelErrors(panelDefaults, panelChanges(panelDefaults, draft), t)).toEqual({})
  })

  it('distinguishes listener addresses, domain names and base URLs', () => {
    const valid = {
      webListen: '::1', subListen: 'fe80::1%eth0', webDomain: 'пример.рф', subDomain: 'sub.example.net',
      webURI: 'https://[::1]:8443/app/', subURI: 'http://127.0.0.1:2096/sub/',
      subSupportUrl: 'https://example.org/help?lang=ru', subJsonURI: 'https://example.org/profiles/',
    }
    expect(panelErrors({ ...panelDefaults, ...valid }, valid, t)).toEqual({})
    const invalid = {
      webListen: 'localhost:2095', subListen: 'http://localhost', webDomain: 'https://example.org', subDomain: 'example.org:2096',
      webURI: 'example.net', subURI: 'https://example.net/sub?client=', subJsonURI: 'https://example.net/#profile',
      subClashURI: 'https://127.0.0.1/clash/', subSupportUrl: 'mailto:admin', subProfileUrl: 'https://user@example.net/',
    }
    expect(Object.keys(panelErrors({ ...panelDefaults, ...invalid }, invalid, t)).sort()).toEqual(Object.keys(invalid).sort())
  })

  it('requires a target for automatic certificate issuance', () => {
    const draft = { ...panelDefaults, ipCertEnabled: 'true' }
    expect(panelErrors(draft, panelChanges(draft, panelDefaults), t)).toEqual({ ipCertTargetIP: 'setting.ipRequired' })
  })

  it.each(['127.0.0.1', '192.168.1.2', '::1', '::ffff:10.0.0.1', 'fe80::1', 'ip.example', '8.8.8.8:80', '256.0.0.1'])(
    'rejects an invalid certificate target %s', ipCertTargetIP => {
      const draft = { ...panelDefaults, ipCertTargetIP }
      expect(panelErrors(draft, panelChanges(draft, panelDefaults), t)).toEqual({ ipCertTargetIP: 'setting.invalidPublicIP' })
    })

  it.each(['93.184.216.34', '2606:4700:4700::1111'])('accepts a public IP %s', ipCertTargetIP => {
    const draft = { ...panelDefaults, ipCertTargetIP, ipCertEnabled: 'true' }
    expect(panelErrors(draft, panelChanges(draft, panelDefaults), t)).toEqual({})
  })

  it('compares both listener addresses when a port or an address changes', () => {
    const saved = { ...panelDefaults, webListen: '127.0.0.1', subListen: '127.0.0.2', webPort: panelDefaults.subPort }
    expect(panelErrors(saved, panelChanges(saved, panelDefaults), t)).toEqual({})
    for (const subListen of ['', '0.0.0.0', '::', '::ffff:127.0.0.1']) {
      const draft = { ...saved, subListen }
      expect(panelErrors(draft, panelChanges(draft, saved), t)).toEqual({ subPort: 'setting.listenerConflict' })
    }
  })

  it('indicates which half of a TLS pair is missing', () => {
    const draft = { ...panelDefaults, webKeyFile: '/server.key', subCertFile: '/subscription.crt' }
    expect(panelErrors(draft, panelChanges(draft, panelDefaults), t)).toEqual({
      webCertFile: 'setting.certificatePair', subKeyFile: 'setting.certificatePair',
    })
    expect(panelTabForField('subClashPath')).toBe('t4')
  })

  it('omits secret markers and preserves an explicit passphrase reset', () => {
    const saved = { telegramBackupPassphrase: STORED_SECRET_PLACEHOLDER, telegramBackupPassphraseHasSecret: 'true' }
    expect(settingsPatch({ ...saved, telegramReport: 'true' }, saved)).toEqual({ telegramReport: 'true' })
    expect(settingsPatch({ ...saved, telegramBackupPassphrase: '' }, saved)).toEqual({ telegramBackupPassphrase: '' })
  })
})
