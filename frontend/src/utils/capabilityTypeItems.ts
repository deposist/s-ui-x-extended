import { i18n } from '@/locales'

// The server reports build and platform availability for each registered type.
export type CapabilityRow = {
  type: string
  available: boolean
  platforms?: string[]
}

export type TypeItem = {
  title: string
  value: string
  props?: { disabled: boolean }
}

/** Normalize the optional capabilities response into typed rows. */
export function capabilityRows(entries: unknown): CapabilityRow[] {
  if (!Array.isArray(entries)) return []
  const rows: CapabilityRow[] = []
  for (const entry of entries) {
    if (!entry || typeof entry !== 'object') continue
    const row = entry as { type?: unknown; available?: unknown; platforms?: unknown }
    if (typeof row.type !== 'string') continue
    rows.push({
      type: row.type,
      available: row.available !== false,
      platforms: Array.isArray(row.platforms) ? row.platforms.filter((p): p is string => typeof p === 'string') : [],
    })
  }
  return rows
}

/** The reason a type is unusable here, or an empty string when it is usable. */
export function unavailableReason(rows: CapabilityRow[], type: string): string {
  const row = rows.find((r) => r.type === type)
  if (!row || row.available) return ''
  if (row.platforms && row.platforms.length > 0) {
    return i18n.global.t('capability.platformOnly', { platforms: row.platforms.join('/') })
  }
  return i18n.global.t('capability.notInBuild')
}

export function capabilityTypeItems(types: Record<string, string>, rows: CapabilityRow[]): TypeItem[] {
  return Object.entries(types)
    .filter(([, value]) => !rows.some(row => row.type === value && !row.available))
    .map(([title, value]) => ({ title, value }))
}
