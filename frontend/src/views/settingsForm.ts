import { SECRET_MARKER_SUFFIX, STORED_SECRET_PLACEHOLDER } from '@/components/settingsSecretField'

type Settings = Record<string, string>

// Compare only the fields owned by this form. A stale tab must not resubmit
// other settings or echo secret markers received from the server.
export function settingsPatch(current: Settings, saved: Settings | null, fields = Object.keys(current)): Settings {
  const patch: Settings = {}
  if (!saved) return patch
  for (const key of fields) {
    if (key.endsWith(SECRET_MARKER_SUFFIX)) continue
    const value = String(current[key] ?? '')
    if (value === saved[key]) continue
    if (value === STORED_SECRET_PLACEHOLDER && key + SECRET_MARKER_SUFFIX in saved) continue
    patch[key] = value
  }
  return patch
}

export function integerInRange(value: string, min: number, max: number): boolean {
  return /^\d+$/.test(value) && Number(value) >= min && Number(value) <= max
}
