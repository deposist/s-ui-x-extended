import { integerInRange, settingsPatch } from './settingsForm'
import { settingGuide } from './settingsGuide'

// The settings endpoint also returns bot credentials and preferences owned by
// other screens. Keep this form and its update payload scoped to its own keys.
export const panelDefaults: Record<string, string> = {
  webListen: "",
  webDomain: "",
  webPort: "2095",
  webCertFile: "",
  webKeyFile: "",
  webPath: "/app/",
  webURI: "",
  sessionMaxAge: "0",
  trafficAge: "30",
  timeLocation: "Europe/Moscow",
  subListen: "",
  subPort: "2096",
  subPath: "/sub/",
  subDomain: "",
  subCertFile: "",
  subKeyFile: "",
  subUpdates: "12",
  subEncode: "true",
  subShowInfo: "false",
  subSecretRequired: "true",
  subRateLimitPerIP: "60",
  subLinkEnable: "true",
  subJsonEnable: "true",
  subClashEnable: "true",
  subURI: "",
  subJsonPath: "/json/",
  subClashPath: "/clash/",
  subJsonURI: "",
  subClashURI: "",
  subTitle: "",
  subSupportUrl: "",
  subProfileUrl: "",
  subAnnounce: "",
  subNameInRemark: "false",
  subJsonExt: "",
  subClashExt: "",
  forceCookieSecure: "false",
  sessionSameSiteStrict: "false",
  auditRetentionDays: "30",
  ipShowRaw: "false",
  ipHistoryRetentionDays: "30",
  observabilityMemoryCapMB: "32",
  subJsonFragment: "",
  subJsonNoises: "",
  subJsonMux: "false",
  subJsonDirectRules: "false",
  ipCertEnabled: "false",
  ipCertTargetIP: "",
  ipCertEmail: "",
  ipCertChallengePort: "80",
  ipCertApplyTarget: "panel",
}

export const restartKeys = new Set([
  'webListen', 'webPort', 'webDomain', 'webPath', 'webCertFile', 'webKeyFile',
  'subListen', 'subPort', 'subDomain', 'subCertFile', 'subKeyFile', 'subPath',
  'subJsonPath', 'subClashPath', 'timeLocation', 'trafficAge',
])

type Settings = Record<string, string>

export function selectPanelSettings(source: Settings): Settings {
  const result = { ...panelDefaults }
  for (const key of Object.keys(result)) {
    if (typeof source[key] === 'string') result[key] = source[key]
  }
  if (!result.ipCertApplyTarget) result.ipCertApplyTarget = 'panel'
  return result
}

export function panelChanges(current: Settings, saved: Settings | null): Settings {
  return settingsPatch(current, saved, Object.keys(panelDefaults))
}

export function panelTabForField(key: string): string {
  return settingGuide.find(entry => entry.key === key)?.target ?? 't1'
}

const bounds: Record<string, [number, number]> = {
  webPort: [1, 65535], subPort: [1, 65535], ipCertChallengePort: [1, 65535],
  sessionMaxAge: [0, 35791394], trafficAge: [1, 106751], subUpdates: [0, 2147483647],
  subRateLimitPerIP: [1, 10000], observabilityMemoryCapMB: [1, 1024],
  auditRetentionDays: [0, 106751], ipHistoryRetentionDays: [0, 106751],
}

function matchesJSON(value: string, array: boolean): boolean {
  if (!value.trim()) return true
  try {
    const parsed = JSON.parse(value)
    return parsed !== null && typeof parsed === 'object' && Array.isArray(parsed) === array
  } catch {
    return false
  }
}

function ipLiteral(value: string): string | undefined {
  if (value.includes(':')) {
    if (!/^[0-9a-f:.]+$/i.test(value)) return undefined
    try {
      const host = new URL('http://[' + value + ']/').hostname.slice(1, -1)
      const mapped = /^::ffff:([\da-f]+):([\da-f]+)$/.exec(host)
      if (!mapped) return host
      return mapped.slice(1).flatMap(part => {
        const word = parseInt(part, 16)
        return [word >> 8, word & 255]
      }).join('.')
    } catch {
      return undefined
    }
  }
  const parts = value.split('.')
  if (parts.length === 4 && parts.every(part => /^(0|[1-9]\d{0,2})$/.test(part) && Number(part) <= 255)) {
    return value
  }
  return undefined
}

// Catch common local addresses while typing. The server checks all reserved ranges.
function publicIPCandidate(value: string): boolean {
  const address = ipLiteral(value)
  if (!address) return false
  if (address.includes(':')) {
    return !/^(::(?:1)?$|f[cd][0-9a-f]{2}:|fe[89ab][0-9a-f]:|ff[0-9a-f]{2}:|2001:db8:)/.test(address)
  }
  const [a, b] = address.split('.').map(Number)
  return a !== 0 && a !== 10 && a !== 127 && a < 224 &&
    !(a === 169 && b === 254) && !(a === 172 && b >= 16 && b <= 31) &&
    !(a === 192 && b === 168) && !(a === 100 && b >= 64 && b <= 127)
}

const baseAddresses = new Set(['webURI', 'subURI', 'subJsonURI', 'subClashURI'])
const profileLinks = new Set(['subSupportUrl', 'subProfileUrl'])

function validAddress(key: string, value: string): boolean {
  if (!value) return true
  if (!/^https?:\/\/[^/]/i.test(value) || /[\s\\#]|%(?:0[\da-f]|1[\da-f]|7f)/i.test(value)) return false
  if (baseAddresses.has(key) && value.includes('?')) return false
  try {
    const url = new URL(value)
    if (!url.hostname || url.username || url.password || url.port === '0') return false
    const host = url.hostname.replace(/^\[|\]$/g, '')
    return key === 'webURI' || key === 'subURI' || !ipLiteral(host) || publicIPCandidate(host)
  } catch {
    return false
  }
}

function validHost(value: string, listener: boolean): boolean {
  if (!value) return true
  if (listener && ipLiteral(value)) return true
  if (listener && value.includes('%')) {
    const [ip, zone, extra] = value.split('%')
    if (ip.includes(':') && ipLiteral(ip) && zone && !extra && /^[\w.-]+$/.test(zone)) return true
  }
  if (/[\s/\\:?#@%[\]]/.test(value)) return false
  try {
    const host = new URL('http://' + (listener ? value.replace(/\.$/, '') : value)).hostname
    return host.length <= 253 && host.split('.').every(label => /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/i.test(label))
  } catch {
    return false
  }
}

function listenersOverlap(settings: Settings): boolean {
  if (Number(settings.webPort) !== Number(settings.subPort)) return false
  const hosts = [settings.webListen, settings.subListen].map(host => ipLiteral(host) ?? host.toLowerCase().replace(/\.$/, ''))
  return hosts.some(host => ['', '0.0.0.0', '::'].includes(host)) || hosts[0] === hosts[1]
}

// Only validate edits. Legacy installations may still have trafficAge=0,
// which is readable but cannot be submitted as a new retention period.
export function panelErrors(current: Settings, changed: Settings, t: (key: string, args?: Record<string, number>) => string): Settings {
  const errors: Settings = {}
  for (const [key, value] of Object.entries(changed)) {
    if (bounds[key]) {
      const [min, max] = bounds[key]
      if (!integerInRange(value, min, max)) {
        errors[key] = t('setting.integerRange', { min, max })
      }
    }
    if ((baseAddresses.has(key) || profileLinks.has(key)) && !validAddress(key, value)) {
      errors[key] = t(baseAddresses.has(key) ? 'setting.invalidBaseURL' : 'setting.invalidProfileURL')
    }
    if (key === 'subJsonFragment' && !matchesJSON(value, false)) errors[key] = t('setting.invalidObject')
    if (key === 'subJsonNoises' && !matchesJSON(value, true)) errors[key] = t('setting.invalidArray')
    if (key === 'ipCertEmail' && value && !/^[^\s@]+@[^\s@]+$/.test(value)) errors[key] = t('setting.invalidEmail')
  }
  if ('ipCertEnabled' in changed || 'ipCertTargetIP' in changed) {
    const target = current.ipCertTargetIP.trim()
    if (current.ipCertEnabled === 'true' && !target) errors.ipCertTargetIP = t('setting.ipRequired')
    if (target && (current.ipCertEnabled === 'true' || 'ipCertTargetIP' in changed) && !publicIPCandidate(target)) {
      errors.ipCertTargetIP = t('setting.invalidPublicIP')
    }
  }
  for (const prefix of ['web', 'sub']) {
    const cert = prefix + 'CertFile'
    const key = prefix + 'KeyFile'
    if ((cert in changed || key in changed) && !!current[cert] !== !!current[key]) {
      errors[current[cert] ? key : cert] = t('setting.certificatePair')
    }
    const listen = prefix + 'Listen'
    if (listen in changed && !validHost(current[listen], true)) errors[listen] = t('setting.invalidListen')
    const domain = prefix + 'Domain'
    if (domain in changed && !validHost(current[domain], false)) errors[domain] = t('setting.invalidDomain')
    const port = prefix + 'Port'
    if ((port in changed || listen in changed) && !errors[port] && listenersOverlap(current)) {
      errors[port] = t('setting.listenerConflict')
    }
  }
  return errors
}
