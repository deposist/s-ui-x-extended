import type { XHTTP, XHTTPBase } from '@/types/transport'

export const sessionAlphabets = ['ALPHABET', 'Alphabet', 'BASE36', 'Base62', 'HEX', 'alphabet', 'base36', 'hex', 'number']

export function rangeText(value: unknown): string {
  if (value == null) return ''
  if (typeof value === 'object' && 'from' in value && 'to' in value) {
    return value.from === value.to ? String(value.from) : String(value.from) + '-' + String(value.to)
  }
  return String(value)
}

function validRange(value: unknown, min: number) {
  const text = rangeText(value)
  if (!/^\d+(-\d+)?$/.test(text)) return false
  const [from, to = from] = text.split('-').map(Number)
  return Number.isSafeInteger(from) && Number.isSafeInteger(to) && from >= min && to >= from
}

function checkConnection(data: XHTTPBase, mode: string) {
  if (!validRange(data.x_padding_bytes, 1)) return 'xhttpInvalidPadding'
  if (Object.keys(data.headers ?? {}).some(key => key.toLowerCase() === 'host')) return 'xhttpDuplicateHost'
  if (mode !== 'packet-up' && (data.uplink_http_method?.toUpperCase() === 'GET' ||
    ['cookie', 'header'].includes(data.uplink_data_placement ?? ''))) return 'xhttpPacketMode'
  const positive = (value: unknown) => Number(rangeText(value).split('-').at(-1)) > 0
  if (positive(data.xmux?.max_connections) && positive(data.xmux?.max_concurrency)) return 'xhttpXmuxConflict'
  return ''
}

export function xhttpError(transport: unknown) {
  const data = transport as XHTTP | undefined
  if (data?.type !== 'xhttp') return ''
  if (data.session_id_table) {
    if (Array.from(data.session_id_table).some(char => char.charCodeAt(0) > 127) || !validRange(data.session_id_length, 1)) return 'xhttpInvalidSession'
  } else if (data.session_id_length && rangeText(data.session_id_length) !== '0') {
    return 'xhttpInvalidSession'
  }
  const mode = data.mode || 'auto'
  if (data.download && mode === 'stream-one') return 'xhttpDownloadConflict'
  return checkConnection(data, mode) || (data.download ? checkConnection(data.download, mode) : '')
}
