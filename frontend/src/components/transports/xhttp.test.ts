import { describe, expect, it } from 'vitest'
import { rangeText, xhttpError } from './xhttp'

const main = { type: 'xhttp', x_padding_bytes: '100-1000' }

describe('XHTTP transport', () => {
  it('accepts the range formats supported by the core without changing the imported object', () => {
    for (const value of [100, '100', '100-1000', { from: 100, to: 1000 }]) {
      expect(xhttpError({ ...main, x_padding_bytes: value })).toBe('')
    }
    expect(rangeText({ from: 16, to: 24 })).toBe('16-24')
    expect(rangeText({ from: 16, to: 16 })).toBe('16')
    expect(rangeText(null)).toBe('')
    expect(xhttpError({ type: 'quic' })).toBe('')
    expect(xhttpError(undefined)).toBe('')
  })

  it('requires an ASCII alphabet and a positive length together', () => {
    const profile = { ...main, session_id_table: 'Base62' }
    expect(xhttpError(main)).toBe('')
    expect(xhttpError(profile)).toBe('xhttpInvalidSession')
    expect(xhttpError({ ...profile, session_id_length: '16-24' })).toBe('')
    expect(xhttpError({ ...profile, session_id_length: '24-16' })).toBe('xhttpInvalidSession')
    expect(xhttpError({ ...profile, session_id_table: 'я', session_id_length: 16 })).toBe('xhttpInvalidSession')
    expect(xhttpError({ ...main, session_id_length: 16 })).toBe('xhttpInvalidSession')
  })

  it('checks both directions and explains incompatible options', () => {
    const download = { x_padding_bytes: 200 }
    expect(xhttpError({ ...main, download })).toBe('')
    expect(xhttpError({ ...main, download, mode: 'stream-one' })).toBe('xhttpDownloadConflict')
    expect(xhttpError({ ...main, download: { x_padding_bytes: '0-10' } })).toBe('xhttpInvalidPadding')
    expect(xhttpError({ ...main, headers: { HOST: 'example.org' } })).toBe('xhttpDuplicateHost')
    expect(xhttpError({ ...main, download: { ...download, uplink_http_method: 'GET' } })).toBe('xhttpPacketMode')
    expect(xhttpError({ ...main, uplink_data_placement: 'cookie', mode: 'packet-up' })).toBe('')
    expect(xhttpError({ ...main, xmux: { max_connections: '1-5', max_concurrency: '2' } })).toBe('xhttpXmuxConflict')
  })
})
