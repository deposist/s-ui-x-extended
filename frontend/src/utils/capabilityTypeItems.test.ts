import { beforeAll, describe, it, expect } from 'vitest'
import { loadLocaleMessages } from '@/locales'
import { capabilityRows, capabilityTypeItems, unavailableReason } from './capabilityTypeItems'

// The app loads locale messages asynchronously before mounting; the unit test has
// to do the same, otherwise i18n returns the raw key and the labels below would
// assert nothing about what a user actually reads.
beforeAll(async () => {
  await loadLocaleMessages('en')
})

const types = { Wireguard: 'wireguard', OpenVPNClient: 'openvpn-client', Redirect: 'redirect' }

describe('editor type picker hides unavailable types', () => {
  it('lists only types that this binary can run', () => {
    const rows = capabilityRows([
      { type: 'wireguard', available: true },
      { type: 'openvpn-client', available: false },
    ])
    const items = capabilityTypeItems(types, rows)

    expect(items.map((i) => i.value)).toEqual(['wireguard', 'redirect'])
    expect(items.find((i) => i.value === 'wireguard')?.props).toBeUndefined()
    expect(items.find((i) => i.value === 'openvpn-client')).toBeUndefined()
  })

  it('omits a platform-restricted type', () => {
    const rows = capabilityRows([{ type: 'redirect', available: false, platforms: ['linux', 'darwin'] }])
    expect(capabilityTypeItems(types, rows).find((i) => i.value === 'redirect')).toBeUndefined()
  })

  it('falls back to the build reason when no platform list is reported', () => {
    const rows = capabilityRows([{ type: 'openvpn-client', available: false }])
    expect(unavailableReason(rows, 'openvpn-client')).toBeTruthy()
    expect(capabilityTypeItems(types, rows).find((i) => i.value === 'openvpn-client')).toBeUndefined()
  })

  it('treats a missing or malformed capabilities response as "everything available"', () => {
    for (const payload of [undefined, null, [], 'nonsense', [{ available: false }]]) {
      const rows = capabilityRows(payload)
      expect(unavailableReason(rows, 'redirect')).toBe('')
      expect(capabilityTypeItems(types, rows).every((i) => i.props === undefined)).toBe(true)
    }
  })
})
