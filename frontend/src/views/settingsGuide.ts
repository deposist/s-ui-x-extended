import { nextTick } from 'vue'
import { cacheStores } from './coreSettings'

export const panelSections = [
  { value: 't1', query: undefined, label: 'setting.interface' },
  { value: 't8', query: 'security', label: 'setting.runtime.title' },
  { value: 't2', query: 'subscription', label: 'setting.sub' },
  { value: 't3', query: 'json', label: 'setting.jsonSub' },
  { value: 't4', query: 'clash', label: 'setting.clashSub' },
  { value: 't6', query: 'basics', label: 'setting.basics' },
  { value: 't7', query: 'awg', label: 'setting.awg.title' },
  { value: 't5', query: 'maintenance', label: 'setting.maintenance' },
] as const

type Target = typeof panelSections[number]['value'] | 'telegram' | 'payments' | 'bot' | 'messages' | 'autoreg' | 'rules'

export type GuideEntry = { key: string, label: string, hint: string, target: Target }

function fields(target: Target, prefix: string, hints: string, rows: [string, string, string?][]): GuideEntry[] {
  return rows.map(([key, name, hint]) => ({
    target, key, label: prefix + name, hint: hints + (hint ?? name),
  }))
}

// The index contains translation keys only. Never search or display saved values.
export const settingGuide: GuideEntry[] = [
  ...fields('t1', 'setting.', 'setting.hint.', [
    ['webListen', 'addr', 'webListen'], ['webPort', 'port', 'webPort'], ['webPath', 'webPath'],
    ['webDomain', 'domain', 'webDomain'], ['webURI', 'webUri'], ['webCertFile', 'sslCert'],
    ['webKeyFile', 'sslKey'], ['sessionMaxAge', 'sessionAge'], ['trafficAge', 'trafficAge'], ['timeLocation', 'timeLoc'],
  ]),
  ...['forceCookieSecure', 'sessionSameSiteStrict', 'ipShowRaw', 'auditRetentionDays',
    'ipHistoryRetentionDays', 'observabilityMemoryCapMB', 'ipCertEnabled', 'ipCertTargetIP',
    'ipCertEmail', 'ipCertChallengePort', 'ipCertApplyTarget'].map(key => ({
    target: 't8' as const, key, label: 'setting.runtime.' + key, hint: 'setting.hint.' + key,
  })),
  ...fields('t2', 'setting.', 'setting.hint.', [
    ['subListen', 'addr', 'subListen'], ['subPort', 'port', 'subPort'], ['subPath', 'path', 'subPath'],
    ['subDomain', 'domain', 'subDomain'], ['subCertFile', 'sslCert', 'subCertFile'], ['subKeyFile', 'sslKey', 'subKeyFile'],
    ['subUpdates', 'update'], ['subEncode', 'subEncode'], ['subShowInfo', 'subInfo'], ['subSecretRequired', 'subSecretRequired'],
    ['subRateLimitPerIP', 'subRateLimitPerIP'], ['subLinkEnable', 'subLinkEnable'], ['subJsonEnable', 'subJsonEnable'],
    ['subClashEnable', 'subClashEnable'], ['subURI', 'subUri'], ['subTitle', 'subTitle'], ['subSupportUrl', 'subSupportUrl'],
    ['subProfileUrl', 'subProfileUrl'], ['subAnnounce', 'subAnnounce'], ['subNameInRemark', 'subNameInRemark'],
  ]),
  ...fields('t3', 'setting.', 'setting.hint.', [
    ['subJsonPath', 'jsonPath'], ['subJsonURI', 'subUri', 'subJsonURI'], ['subJsonExt', 'jsonSubOptions', 'subJsonOptions'],
    ['subJsonFragment', 'subJsonFragment'], ['subJsonNoises', 'subJsonNoises'], ['subJsonMux', 'subJsonMux'],
    ['subJsonDirectRules', 'subJsonDirectRules'],
  ]),
  ...fields('t4', 'setting.', 'setting.hint.', [
    ['subClashPath', 'clashPath'], ['subClashURI', 'subUri', 'subClashURI'], ['subClashExt', 'jsonSubOptions', 'subClashOptions'],
  ]),
  ...fields('telegram', 'telegram.', 'telegram.hint.', [
    ['telegramEnabled', 'enabled'], ['telegramBotToken', 'botToken'], ['telegramChatID', 'chatId'],
    ['telegramTransportMode', 'transport'], ['telegramProxyURL', 'proxyUrl'], ['telegramProxyUsername', 'proxyUsername'],
    ['telegramProxyPassword', 'proxyPassword'], ['telegramOutboundTag', 'outboundLabel', 'outbound'],
    ['telegramCpuThreshold', 'cpuThreshold'], ['telegramNotifyCpu', 'notifyCpu'], ['telegramNotifyNodes', 'notifyNodes'],
    ['telegramReport', 'report'], ['telegramReportCron', 'reportCron'], ['telegramBackupEnabled', 'backup.enabled', 'backupEnabled'],
    ['telegramBackupCron', 'backup.schedule.title', 'backupSchedule'], ['telegramBackupExcludeTables', 'backup.excludeTables', 'excludeTables'],
    ['telegramBackupMaxSizeMB', 'backup.maxSize', 'backupMaxSize'],
  ]),
  { key: 'telegramBackupPassphrase', target: 'telegram', label: 'telegram.backup.passphrase', hint: 'telegram.backup.passphraseHint' },
  ...fields('autoreg', 'paidSub.autoreg.', 'paidSub.hint.', [
    ['paidSubAutoRegister', 'enable', 'autoRegister'], ['paidSubAutoInbounds', 'inbounds', 'autoInbounds'],
    ['paidSubTrialDays', 'trialDays'], ['paidSubTrialVolumeGB', 'trialVolume'], ['paidSubMaxClients', 'maxClients'],
    ['paidSubStartRateLimitPerMin', 'rateLimit'],
  ]),
  ...fields('bot', 'paidSub.bot.', 'paidSub.hint.', [
    ['paidSubEnabled', 'enable', 'bot'], ['paidSubBotToken', 'token', 'botToken'], ['paidSubBotPollSeconds', 'pollTimeout', 'poll'],
    ['paidSubTransportMode', 'transport'], ['paidSubOutboundTag', 'outbound'], ['paidSubProxyURL', 'proxyUrl'],
    ['paidSubProxyUsername', 'proxyUser', 'proxyUsername'], ['paidSubProxyPassword', 'proxyPass', 'proxyPassword'],
  ]),
  ...fields('payments', 'paidSub.payments.', 'paidSub.hint.', [
    ['paidSubCurrency', 'currency'], ['paidSubOrderTTLMinutes', 'orderTtl'], ['paidSubStarsEnabled', 'stars'],
    ['paidSubYooKassaEnabled', 'yookassa', 'provider'], ['paidSubYooKassaToken', 'yookassaToken', 'providerToken'],
    ['paidSubStripeEnabled', 'stripe', 'provider'], ['paidSubStripeToken', 'stripeToken', 'providerToken'],
    ['paidSubPayMasterEnabled', 'paymaster', 'provider'], ['paidSubPayMasterToken', 'paymasterToken', 'providerToken'],
    ['paidSubCryptoBotEnabled', 'crypto'], ['paidSubCryptoBotToken', 'cryptoToken'],
    ['paidSubExternalEnabled', 'external'], ['paidSubExternalUrlTemplate', 'externalTemplate'],
  ]),
  { key: 'paidSubGreeting', target: 'messages', label: 'paidSub.messages.greetingLabel', hint: 'paidSub.messages.greetingHint' },
  { key: 'paidSubRefundRevoke', target: 'payments', label: 'paidSub.payments.refundRevoke', hint: 'paidSub.payments.refundRevokeHint' },
  { key: 'updateChannel', target: 't5', label: 'update.title', hint: 'update.channelHint' },
  { key: 'ruleSetDownloadMode', target: 'rules', label: 'regionalPresets.ruleSetDownload.label', hint: 'regionalPresets.ruleSetDownload.hint' },
  { key: 'ruleSetDownloadOutbound', target: 'rules', label: 'regionalPresets.ruleSetDownload.label', hint: 'regionalPresets.ruleSetDownload.hint' },
]

export const coreGuide: GuideEntry[] = [
  ...fields('t6', '', 'basic.hint.', [
    ['log.disabled', 'basic.log.title', 'logDisabled'], ['log.level', 'basic.log.level', 'logLevel'],
    ['log.timestamp', 'basic.log.timestamp', 'logTimestamp'], ['log.output', 'basic.log.output', 'logOutput'],
    ['ntp.enabled', 'setting.ntpTitle', 'ntpEnabled'], ['ntp.server', 'out.addr', 'ntpServer'],
    ['ntp.server_port', 'out.port', 'ntpPort'], ['ntp.interval', 'ruleset.interval', 'ntpInterval'],
    ['ntp.write_to_system', 'singbox.writeSystemClock', 'ntpClock'],
    ['certificate', 'singbox.certificateTrust', 'trustMode'],
    ['certificate.store', 'tls.store', 'trustStore'], ['certificate.certificate_path', 'singbox.caFilePaths', 'trustFile'],
    ['certificate.certificate_directory_path', 'singbox.caDirectoryPaths', 'trustDirectory'],
    ['certificate.certificate', 'singbox.pemCertificates', 'trustPem'],
    ['experimental.cache_file.enabled', 'singbox.cacheFile', 'cacheEnabled'], ['experimental.cache_file.cache_id', 'singbox.cacheId', 'cacheId'],
    ['experimental.cache_file.path', 'transport.path', 'cachePath'],
    ['experimental.cache_file.store_fakeip', 'basic.exp.storeFakeIp', 'storeFakeIp'],
    ['experimental.cache_file.store_dns', 'singbox.storeRdrc', 'storeDns'],
    ['experimental.unified_delay.enabled', 'basic.unifiedDelay', 'unifiedDelay'],
    ['experimental.debug', 'singbox.debug', 'debugEnabled'],
    ['experimental.debug.listen', 'objects.listen', 'debugListen'],
    ['experimental.debug.gc_percent', 'singbox.gcPercent', 'gcPercent'],
    ['experimental.debug.memory_limit', 'singbox.memoryLimit', 'memoryLimit'],
    ['experimental.debug.max_stack', 'singbox.maxStack', 'maxStack'],
    ['experimental.debug.max_threads', 'singbox.maxThreads', 'maxThreads'],
    ['experimental.debug.panic_on_fault', 'singbox.panicOnFault', 'panicOnFault'],
    ['experimental.debug.trace_back', 'singbox.traceback', 'traceback'],
    ['experimental.clash_api', 'setting.clashApi', 'clashApi'],
    ['experimental.clash_api.external_ui', 'basic.exp.extUi', 'clashExtUi'],
    ['experimental.clash_api.external_ui_download_url', 'basic.exp.extUiDownloadUrl', 'clashExtUiUrl'],
    ['experimental.clash_api.external_ui_download_detour', 'basic.exp.extUiDownloadDetour', 'clashDetour'],
    ['experimental.clash_api.default_mode', 'basic.exp.defaultMode', 'clashDefaultMode'],
    ['experimental.clash_api.access_control_allow_origin', 'basic.exp.allowOrigin', 'clashAllowOrigin'],
    ['experimental.clash_api.access_control_allow_private_network', 'basic.exp.allowPrivate', 'clashPrivate'],
    ['experimental.clash_api.external_controller', 'basic.exp.extController', 'clashController'],
    ['experimental.clash_api.secret', 'basic.exp.secret', 'clashSecret'],
    ['experimental.v2ray_api', 'setting.v2rayApi', 'v2rayApi'],
    ['experimental.v2ray_api.listen', 'objects.listen', 'v2rayListen'],
    ['experimental.v2ray_api.stats.inbounds', 'pages.inbounds', 'v2rayInbounds'],
    ['experimental.v2ray_api.stats.outbounds', 'pages.outbounds', 'v2rayOutbounds'],
    ['experimental.v2ray_api.stats.users', 'pages.clients', 'v2rayUsers'],
    ['experimental.v2ray_api.stats.enabled', 'stats.enable', 'v2rayStats'],
  ]),
  ...cacheStores.map(key => ({
    target: 't6' as const, key: 'experimental.cache_file.' + key, label: 'basic.' + key, hint: 'basic.hint.' + key,
  })),
]

export function guideSection(target: Target, t: (key: string) => string): string {
  const tab = panelSections.find(item => item.value === target)
  if (tab) return t(tab.label)
  if (target === 'telegram') return t('pages.telegram')
  if (target === 'rules') return t('pages.rules') + ' › ' + t('regionalPresets.open')
  return t('pages.paidSub') + ' › ' + t('paidSub.tabs.' + target)
}

function coreSection(key: string): string {
  const [group, part] = key.split('.')
  const sections: Record<string, string> = {
    log: 'basic.log.title', ntp: 'setting.ntpTitle', certificate: 'singbox.certificateTrust',
    cache_file: 'singbox.cacheFile', debug: 'singbox.debug', clash_api: 'setting.clashApi', v2ray_api: 'setting.v2rayApi',
  }
  return sections[group === 'experimental' ? part : group] ?? ''
}

export function guideMatches(query: string, t: (key: string) => string) {
  const words = query.trim().toLowerCase().split(/\s+/)
  const matches = [...settingGuide, ...coreGuide].map(entry => {
    const group = entry.target === 't6' ? coreSection(entry.key) : ''
    const section = guideSection(entry.target, t) + (group ? ' › ' + t(group) : '')
    const title = t(entry.label)
    const description = t(entry.hint)
    const label = (entry.key + ' ' + title).toLowerCase()
    const full = (label + ' ' + section + ' ' + description).toLowerCase()
    const rank = entry.key.toLowerCase() === query.trim().toLowerCase() ? 0 : words.every(word => label.includes(word)) ? 1 : 2
    return { ...entry, section, title, description, full, rank }
  }).filter(item => words.every(word => item.full.includes(word)))
  // The regional download mode and outbound share a single selector.
  const seen = new Set<string>()
  return matches.sort((a, b) => a.rank - b.rank).filter(item => {
    const id = item.section + item.hint + item.label
    if (seen.has(id)) return false
    seen.add(id)
    return true
  })
}

// The requested field may depend on a switch. Focus its parent control if
// the dependent field is hidden, leaving the configuration unchanged.
export async function focusSetting(key: string) {
  await nextTick()
  const fallbacks: Record<string, string> = {
    telegramProxy: 'telegramTransportMode', telegramOutbound: 'telegramTransportMode',
    paidSubProxy: 'paidSubTransportMode', paidSubOutbound: 'paidSubTransportMode',
    'experimental.cache_file.': 'experimental.cache_file.enabled',
    'experimental.clash_api.': 'experimental.clash_api', 'experimental.v2ray_api.': 'experimental.v2ray_api',
    'certificate.': 'certificate', 'ntp.': 'ntp.enabled', 'experimental.debug.': 'experimental.debug',
  }
  const parent = Object.keys(fallbacks).find(prefix => key.startsWith(prefix))
  const controls = Array.from(document.querySelectorAll<HTMLElement>('[data-setting]'))
  const find = (id: string) => controls.find(node => node.dataset.setting === id && node.getClientRects().length)
  const wrapper = find(key) ?? (parent ? find(fallbacks[parent]) : undefined)
  if (!wrapper) return
  wrapper.scrollIntoView({ block: 'center' })
  const input = wrapper.matches('button') ? wrapper : wrapper.querySelector<HTMLElement>('input, textarea, button')
  input?.focus({ preventScroll: true })
  if (!window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    wrapper.animate([
      { backgroundColor: 'rgba(var(--v-theme-primary), 0.2)' },
      { backgroundColor: 'transparent' },
    ], { duration: 1400 })
  }
}
