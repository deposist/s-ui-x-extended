import platforms from '../../../core/capabilities/call.json'

export type CallDirection = 'in' | 'out'
type Platform = keyof typeof platforms
type CallSettings = {
  platform?: string
  mode?: string
  cookies?: { name: string, value?: string }[]
  email?: string
  password?: string
  join_link?: string
  credentials_path?: string
  max_buffered_amount?: number
  read_buffer?: number
}

export function callPlatforms(direction: CallDirection) {
  return (Object.keys(platforms) as Platform[]).filter(key => direction === 'out' || platforms[key].creator)
}

export function callOptions(platform: string | undefined, direction: CallDirection) {
  const config = platform && Object.hasOwn(platforms, platform) ? platforms[platform as Platform] : undefined
  return {
    modes: (direction === 'in' && platform === 'vk' ? [] : config?.modes ?? []) as string[],
    buffered: !!config?.buffered,
    credentials: platform === 'blink',
    login: direction === 'in' && platform === 'dion',
    cookies: direction === 'in' || platform === 'blink',
  }
}

// Session credentials and meeting invitations belong to one provider only.
export function selectCallPlatform(data: CallSettings, platform: string) {
  if (data.platform === platform) return
  data.platform = platform
  delete data.mode
  delete data.cookies
  delete data.password
  delete data.email
  delete data.credentials_path
  delete data.join_link
  delete data.max_buffered_amount
}

export function callError(data: CallSettings, direction: CallDirection): string {
  if (!callPlatforms(direction).includes(data.platform as Platform)) return 'platformRequired'
  if (direction === 'out' && !data.join_link?.trim()) return 'joinLinkRequired'
  const opts = callOptions(data.platform, direction)
  if (data.mode && !opts.modes.includes(data.mode)) return 'modeInvalid'
  if (opts.login && Boolean(data.email) !== Boolean(data.password)) return 'loginRequired'
  if (opts.credentials && data.credentials_path && !/^[a-zA-Z0-9][a-zA-Z0-9._-]{0,119}\.json$/.test(data.credentials_path)) return 'credentialsInvalid'
  const token = (name: string) => data.cookies?.some(cookie => cookie.name === name && cookie.value?.trim())
  if (opts.credentials && !data.credentials_path && !token('blink_access_token') && !token('blink_refresh_token')) return 'blinkRequired'
  if (direction === 'in' && data.platform === 'wbstream' && !token('wb_access_token')) return 'wbRequired'
  if (data.cookies?.some(cookie => !cookie.name?.trim() || /[;=\r\n]/.test(cookie.name) || /[;\r\n]/.test(cookie.value ?? ''))) return 'cookieInvalid'
  if ([data.read_buffer, data.max_buffered_amount].some(n => n != null && (!Number.isSafeInteger(n) || n < 0))) return 'bufferInvalid'
  return ''
}
