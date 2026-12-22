import type { Certificate } from '@/types/config'

export type TrustPreset = 'system' | 'mozilla' | 'chrome' | 'file' | 'directory' | 'pem' | 'custom' | 'off'

export function trustPreset(cert?: Certificate): TrustPreset {
  if (!cert) return 'off'
  const sources = [
    cert.certificate && 'pem',
    cert.certificate_path && 'file',
    cert.certificate_directory_path && 'directory',
  ].filter(Boolean) as TrustPreset[]
  if (cert.store === 'none' || sources.length > 1) return 'custom'
  return sources[0] ?? cert.store ?? 'system'
}

export function trustOptions(mode: TrustPreset, current?: Certificate): Certificate | undefined {
  switch (mode) {
    case 'off': return undefined
    case 'pem': return { certificate: current?.certificate ?? [] }
    case 'file': return { certificate_path: current?.certificate_path ?? [] }
    case 'directory': return { certificate_directory_path: current?.certificate_directory_path ?? [] }
    case 'custom': return { store: 'none', ...current }
    default: return { store: mode }
  }
}

export function certificateLines(value?: string | string[]): string {
  return Array.isArray(value) ? value.join('\n') : value ?? ''
}

export const cacheStores = ['store_warp_config', 'store_masque_config', 'store_subscriptions'] as const
