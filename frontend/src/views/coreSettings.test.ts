import { describe, expect, it } from 'vitest'
import { certificateLines, trustOptions, trustPreset } from './coreSettings'

describe('core trust settings', () => {
  it.each(['file', 'directory', 'pem', 'custom', 'system', 'mozilla', 'chrome', 'off'] as const)(
    'keeps the %s preset before the first value is entered', mode => {
      expect(trustPreset(trustOptions(mode))).toBe(mode)
    },
  )

  it('preserves custom sources and shows all of them when editing an existing configuration', () => {
    const options = { certificate_path: ['/srv/ca.pem'], certificate_directory_path: ['/srv/trust'] }
    expect(trustPreset(options)).toBe('custom')
    expect(trustOptions('custom', options)).toMatchObject(options)
  })

  it('accepts paths serialized as a string or a list by the core', () => {
    expect(certificateLines('ca.pem')).toBe('ca.pem')
    expect(certificateLines(['one', 'two'])).toBe('one\ntwo')
    expect(certificateLines(undefined)).toBe('')
  })
})
