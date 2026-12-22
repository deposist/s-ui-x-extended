import { describe, expect, it } from 'vitest'
import en from './en'
import ru from './ru'
import { coreGuide, guideMatches, settingGuide } from '@/views/settingsGuide'
import { panelDefaults } from '@/views/panelSettings'
import { telegramSettingKeys } from '@/views/telegramSettingsPayload'
import { paidDefaults } from '@/views/paidsub/paidSettings'

describe('settings explanations', () => {
  for (const [locale, messages] of Object.entries({ en, ru })) {
    it('explains every advanced collection field in ' + locale, () => {
      const hints: Record<string, string> = messages.collectionForms.hint
      for (const key of Object.keys(messages.collectionForms.fields)) {
        expect(hints[key], key).toBeTruthy()
        expect(hints[key]).not.toBe(key)
      }
    })

    const translate = (path: string): string => {
      const message = path.split('.').reduce<any>((object, key) => object?.[key], messages)
      if (typeof message !== 'string' || !message) throw new Error('Missing ' + locale + ' translation for ' + path)
      return message
    }

    it('provides a name, explanation and location for every searchable setting in ' + locale, () => {
      for (const entry of [...settingGuide, ...coreGuide]) {
        expect(translate(entry.label), entry.key).not.toBe(translate(entry.hint))
      }
      expect(guideMatches('', translate)).toHaveLength(settingGuide.length + coreGuide.length - 1)
      expect(guideMatches('webPort', translate)[0].target).toBe('t1')
      expect(guideMatches('paidSubRefundRevoke', translate)[0].target).toBe('payments')
      expect(guideMatches(locale === 'ru' ? 'история IP' : 'IP history', translate)[0].key).toBe('ipHistoryRetentionDays')
    })
  }

  it('indexes all active panel, Telegram, payment and maintenance fields once', () => {
    const fields = [
      ...Object.keys(panelDefaults), ...telegramSettingKeys, ...Object.keys(paidDefaults).filter(key => !key.endsWith('HasSecret')),
      'ruleSetDownloadMode', 'ruleSetDownloadOutbound', 'updateChannel',
    ]
    expect(settingGuide.map(entry => entry.key).sort()).toEqual(fields.sort())
  })

  it('uses Russian explanations for subscription and core controls', () => {
    const groups = [
      ru.setting.hint, ru.paidSub.hint, ru.telegram.hint, ru.collectionForms.hint, ru.basic.hint, ru.dial.hint,
      ru.types.inbound.hint, ru.types.outbound.hint, ru.types.service.hint, ru.types.endpoint.hint,
      ru.types.tls.hint, ru.types.dns.hint, ru.types.dnsRule.hint, ru.types.rule.hint,
    ]
    for (const group of groups) {
      for (const [key, hint] of Object.entries(group)) {
        expect(hint, key).not.toMatch(/Recommended:|Рекомендация:\s*[A-Z]/)
        expect(hint, key).toMatch(/[а-яё]{3}/i)
      }
    }
  })
})
