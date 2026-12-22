<template>
  <v-card :loading="loading">
    <v-card-title>{{ $t('telegram.title') }}</v-card-title>
    <v-divider></v-divider>
    <v-card-text>
      <v-alert v-if="!loading && !oldSettings" type="error" variant="tonal" class="mb-4">
        {{ $t('setting.loadFailed') }}
        <v-btn variant="text" @click="loadData">{{ $t('setting.retry') }}</v-btn>
      </v-alert>
      <fieldset :inert="loading || !oldSettings" class="border-0">
      <v-alert type="warning" variant="tonal" density="compact" class="mb-4">
        {{ $t('telegram.securityWarning') }}
      </v-alert>
      <v-row align="start">
        <v-col cols="12" sm="6" md="4">
          <v-switch color="primary" v-model="telegramEnabled" data-setting="telegramEnabled" :label="$t('telegram.enabled')" :hint="$t('telegram.hint.enabled')" persistent-hint />
        </v-col>
        <v-col cols="12" sm="6" md="4">
          <v-switch color="primary" v-model="telegramNotifyCpu" data-setting="telegramNotifyCpu" :label="$t('telegram.notifyCpu')" :hint="$t('telegram.hint.notifyCpu')" persistent-hint />
        </v-col>
        <v-col cols="12" sm="6" md="4">
          <v-switch color="primary" v-model="telegramNotifyNodes" data-setting="telegramNotifyNodes" :label="$t('telegram.notifyNodes')" :hint="$t('telegram.hint.notifyNodes')" persistent-hint />
        </v-col>
        <v-col cols="12" sm="6" md="4">
          <v-switch color="primary" v-model="telegramReport" data-setting="telegramReport" :label="$t('telegram.report')" :hint="$t('telegram.hint.report')" persistent-hint />
        </v-col>
      </v-row>
      <v-row>
        <v-col cols="12" sm="6" md="4">
          <SettingsSecretField
            v-model="settings.telegramBotToken" data-setting="telegramBotToken"
            :has-secret="settings.telegramBotTokenHasSecret"
            :label="$t('telegram.botToken')"
            :hint="$t('telegram.hint.botToken')" persistent-hint
          />
        </v-col>
        <v-col cols="12" sm="6" md="4">
          <v-text-field v-model="settings.telegramChatID" data-setting="telegramChatID" :label="$t('telegram.chatId')" placeholder="123456789" persistent-placeholder hide-details>
            <template v-slot:append-inner>
              <SettingInfo :text="$t('telegram.hint.chatId')" />
            </template>
          </v-text-field>
          <v-btn
            class="mt-2"
            size="small"
            variant="text"
            color="primary"
            :loading="detectChatLoading"
            :disabled="detectChatLoading"
            @click="detectTelegramChat"
          >
            <v-icon icon="mdi-magnify" class="me-1" />
            {{ $t('telegram.detectChatId') }}
          </v-btn>
        </v-col>
        <v-col cols="12" sm="6" md="4">
          <v-text-field
            v-model="settings.telegramCpuThreshold" data-setting="telegramCpuThreshold"
            :error-messages="thresholdError"
            type="number"
            min="1"
            max="100"
            :label="$t('telegram.cpuThreshold')"
            suffix="%"
            placeholder="90"
            persistent-placeholder
            hide-details="auto"
          >
            <template v-slot:append-inner><SettingInfo :text="$t('telegram.hint.cpuThreshold')" /></template>
          </v-text-field>
        </v-col>
      </v-row>
      <v-row>
        <v-col cols="12" sm="6" md="4">
          <v-select
            v-model="settings.telegramTransportMode" data-setting="telegramTransportMode"
            :items="transportModes"
            item-title="title"
            item-value="value"
            :label="$t('telegram.transport')"
            hide-details
          >
            <template v-slot:append><SettingInfo :text="$t('telegram.hint.transport')" /></template>
          </v-select>
        </v-col>
        <v-col v-if="settings.telegramTransportMode === 'outbound'" cols="12" sm="6" md="8">
          <v-select
            v-model="settings.telegramOutboundTag" data-setting="telegramOutboundTag"
            :items="outboundOptions"
            item-title="title"
            item-value="value"
            :label="$t('telegram.outboundLabel')"
            :hint="outboundOptions.length === 0 ? $t('telegram.noOutbounds') : $t('telegram.hint.outbound')"
            persistent-hint
          />
        </v-col>
      </v-row>
      <v-row v-if="settings.telegramTransportMode !== 'outbound'">
        <v-col cols="12" sm="6" md="4">
          <SettingsSecretField
            v-model="settings.telegramProxyURL" data-setting="telegramProxyURL"
            :has-secret="settings.telegramProxyURLHasSecret"
            :label="$t('telegram.proxyUrl')"
            :hint="$t('telegram.hint.proxyUrl')" persistent-hint
          />
        </v-col>
        <v-col cols="12" sm="6" md="4">
          <SettingsSecretField
            v-model="settings.telegramProxyUsername" data-setting="telegramProxyUsername"
            :has-secret="settings.telegramProxyUsernameHasSecret"
            :label="$t('telegram.proxyUsername')"
            :hint="$t('telegram.hint.proxyUsername')" persistent-hint
          />
        </v-col>
        <v-col cols="12" sm="6" md="4">
          <SettingsSecretField
            v-model="settings.telegramProxyPassword" data-setting="telegramProxyPassword"
            :has-secret="settings.telegramProxyPasswordHasSecret"
            :label="$t('telegram.proxyPassword')"
            :hint="$t('telegram.hint.proxyPassword')" persistent-hint
          />
        </v-col>
      </v-row>
      <v-row>
        <v-col cols="12" md="8">
          <v-text-field v-model="settings.telegramReportCron" data-setting="telegramReportCron" :label="$t('telegram.reportCron')" placeholder="0 9 * * *" persistent-placeholder hide-details>
            <template v-slot:append-inner><SettingInfo :text="$t('telegram.hint.reportCron')" /></template>
          </v-text-field>
        </v-col>
      </v-row>
      <v-divider class="my-4"></v-divider>
      <section :class="{ 'telegram-backup-disabled': !telegramEnabled }">
        <div class="text-subtitle-1 mb-2">{{ $t('telegram.backup.title') }}</div>
        <v-row align="center">
          <v-col cols="12" sm="6" md="4">
            <v-switch
              color="primary"
              v-model="telegramBackupEnabled" data-setting="telegramBackupEnabled"
              :label="$t('telegram.backup.enabled')"
              :disabled="!telegramEnabled"
              :hint="$t('telegram.hint.backupEnabled')" persistent-hint
            />
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field
              v-model="settings.telegramBackupMaxSizeMB" data-setting="telegramBackupMaxSizeMB"
              :error-messages="sizeError"
              type="number"
              min="1"
              max="50"
              :label="$t('telegram.backup.maxSize')"
              suffix="MB"
              placeholder="45"
              persistent-placeholder
              :disabled="!telegramEnabled"
              hide-details="auto"
            >
              <template v-slot:append-inner><SettingInfo :text="$t('telegram.hint.backupMaxSize')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-btn
              variant="outlined"
              color="primary"
              :loading="backupRunLoading"
              :disabled="!telegramEnabled"
              @click="sendTelegramBackupNow"
            >
              <v-icon icon="mdi-cloud-upload-outline" class="me-2" />
              {{ $t('telegram.backup.sendNow') }}
            </v-btn>
          </v-col>
        </v-row>
        <v-row>
          <v-col cols="12" md="6">
            <SettingsSecretField
              v-model="settings.telegramBackupPassphrase" data-setting="telegramBackupPassphrase"
              :has-secret="settings.telegramBackupPassphraseHasSecret"
              :label="$t('telegram.backup.passphrase')"
              :disabled="!telegramEnabled || removePassphrase"
              :error-messages="telegramBackupPassphraseErrors"
              :hide-details="telegramBackupPassphraseErrors.length === 0"
            />
            <div class="text-caption text-medium-emphasis mt-1">
              {{ $t('telegram.backup.passphraseHint') }}
            </div>
            <v-checkbox
              v-if="settings.telegramBackupPassphraseHasSecret === 'true'"
              v-model="removePassphrase" :disabled="!telegramEnabled || telegramBackupEnabled"
              :label="$t('telegram.backup.removePassphrase')"
              :hint="$t('telegram.backup.removePassphraseHint')" persistent-hint color="warning"
            />
          </v-col>
          <v-col cols="12" md="6">
            <v-row>
              <v-col cols="12" md="6">
                <v-select
                  v-model="telegramBackupScheduleMode" data-setting="telegramBackupCron"
                  :items="telegramBackupScheduleOptions"
                  item-title="title"
                  item-value="value"
                  :label="$t('telegram.backup.schedule.title')"
                  :disabled="!telegramEnabled"
                  :hint="$t('telegram.hint.backupSchedule')" persistent-hint
                  @update:model-value="handleTelegramBackupScheduleModeChange"
                />
              </v-col>
              <v-col v-if="telegramBackupScheduleMode === 'custom'" cols="12" md="3">
                <v-text-field
                  v-model.number="telegramBackupCustomValue"
                  type="number"
                  min="1"
                  :max="telegramBackupCustomMax"
                  :label="$t('telegram.backup.schedule.customValue')"
                  :hint="$t('telegram.hint.backupInterval')" persistent-hint
                  :disabled="!telegramEnabled"
                  :error-messages="telegramBackupScheduleErrors"
                  hide-details="auto"
                  @update:model-value="updateTelegramBackupCronFromSchedule"
                />
              </v-col>
              <v-col v-if="telegramBackupScheduleMode === 'custom'" cols="12" md="3">
                <v-select
                  v-model="telegramBackupCustomUnit"
                  :items="telegramBackupScheduleUnitOptions"
                  item-title="title"
                  item-value="value"
                  :label="$t('telegram.backup.schedule.customUnit')"
                  :disabled="!telegramEnabled"
                  :hint="$t('telegram.hint.backupUnit')" persistent-hint
                  @update:model-value="updateTelegramBackupCronFromSchedule"
                />
              </v-col>
              <v-col v-if="telegramBackupScheduleMode === 'advanced'" cols="12">
                <v-text-field
                  v-model="telegramBackupAdvancedCron"
                  :label="$t('telegram.backup.schedule.advancedCron')"
                  :hint="$t('telegram.hint.backupCron')" persistent-hint
                  :disabled="!telegramEnabled"
                  :error-messages="telegramBackupScheduleErrors"
                  hide-details="auto"
                  @update:model-value="updateTelegramBackupCronFromSchedule"
                />
              </v-col>
            </v-row>
          </v-col>
        </v-row>
        <v-row data-setting="telegramBackupExcludeTables" role="group" :aria-label="$t('telegram.backup.excludeTables')">
          <v-col cols="12">
            <div class="text-caption text-medium-emphasis mb-1">{{ $t('telegram.backup.excludeTables') }}</div>
            <p class="text-body-2">{{ $t('telegram.hint.excludeTables') }}</p>
          </v-col>
          <v-col v-for="table in telegramBackupExcludeTableOptions" :key="table" cols="12" sm="6" md="3">
            <v-checkbox
              v-model="telegramBackupExcludeTables"
              :value="table"
              :label="$t('telegram.backup.tables.' + table)"
              :disabled="!telegramEnabled"
              hide-details
            />
          </v-col>
        </v-row>
        <v-row v-if="backupRunStatus">
          <v-col cols="12" md="6">
            <v-chip :color="backupRunStatus.success ? 'success' : 'warning'" label>
              {{ backupRunStatus.timestamp }} · {{ backupRunStatus.success ? $t('success') : backupRunStatus.errorClass }}
            </v-chip>
          </v-col>
        </v-row>
      </section>
      <v-row align="center">
        <v-col cols="auto">
          <v-btn
            color="primary"
            :loading="loading"
            :disabled="!hasUnsavedChanges || !!thresholdError || !!sizeError || telegramBackupScheduleErrors.length > 0 || telegramBackupPassphraseErrors.length > 0"
            @click="save"
          >
            {{ $t('actions.save') }}
          </v-btn>
        </v-col>
        <v-col cols="auto">
          <v-btn variant="outlined" color="primary" :loading="testLoading" @click="testTelegram">
            <v-icon icon="mdi-send-check-outline" class="me-2" />
            {{ $t('actions.test') }}
          </v-btn>
        </v-col>
        <v-col cols="12" md="6" class="text-caption text-medium-emphasis">{{ $t('telegram.hint.test') }}</v-col>
        <v-col cols="12" md="6" v-if="testResult">
          <v-chip :color="testResult.success ? 'success' : 'warning'" label>
            {{ testResult.success ? $t('success') : testResult.errorClass }}
          </v-chip>
        </v-col>
      </v-row>
      </fieldset>
    </v-card-text>
  </v-card>
</template>

<script lang="ts" setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { i18n } from '@/locales'
import { useRoute } from 'vue-router'
import { focusSetting } from './settingsGuide'
import HttpUtils from '@/plugins/httputil'
import { integerInRange, settingsPatch } from './settingsForm'
import { push } from 'notivue'
import SettingsSecretField from '@/components/SettingsSecretField.vue'
import SettingInfo from '@/components/SettingInfo.vue'
import { normalizeSecretFields } from '@/components/settingsSecretField'
import {
  parseTelegramBackupSchedule,
  serializeTelegramBackupSchedule,
  validateTelegramBackupSchedule,
  type TelegramBackupScheduleMode,
  type TelegramBackupScheduleUnit,
} from '@/views/telegramBackupSchedule'
import {
  hasWeakTelegramBackupPassphrase,
  pickTelegramSettings,
  type TelegramSettingsMap,
} from '@/views/telegramSettingsPayload'

type TelegramResult = {
  success: boolean
  errorClass?: string
}

type BackupRunStatus = {
  success: boolean
  timestamp: string
  errorClass?: string
}

type TelegramChatDetectionResult = {
  success: boolean
  chatID?: string
  chatType?: string
  title?: string
  username?: string
  errorClass?: string
}

const defaultTelegramSettings: TelegramSettingsMap = {
  telegramEnabled: 'false',
  telegramBotToken: '',
  telegramBotTokenHasSecret: 'false',
  telegramChatID: '',
  telegramProxyURL: '',
  telegramProxyURLHasSecret: 'false',
  telegramProxyUsername: '',
  telegramProxyUsernameHasSecret: 'false',
  telegramProxyPassword: '',
  telegramProxyPasswordHasSecret: 'false',
  telegramTransportMode: 'proxy',
  telegramOutboundTag: '',
  telegramCpuThreshold: '90',
  telegramNotifyCpu: 'false',
  telegramNotifyNodes: 'false',
  telegramReport: 'false',
  telegramReportCron: '',
  telegramBackupEnabled: 'false',
  telegramBackupPassphrase: '',
  telegramBackupPassphraseHasSecret: 'false',
  telegramBackupCron: '',
  telegramBackupExcludeTables: 'stats,client_ips,audit_events,changes',
  telegramBackupMaxSizeMB: '45',
}

const loading = ref(false)
const testLoading = ref(false)
const detectChatLoading = ref(false)
const backupRunLoading = ref(false)
const settings = ref<TelegramSettingsMap>({ ...defaultTelegramSettings })
const oldSettings = ref<TelegramSettingsMap | null>(null)
const removePassphrase = ref(false)
const testResult = ref<TelegramResult | null>(null)
const backupRunStatus = ref<BackupRunStatus | null>(null)
const backupRunController = ref<AbortController | null>(null)
const telegramBackupExcludeTableOptions = ['stats', 'client_ips', 'audit_events', 'changes']
const telegramBackupScheduleMode = ref<TelegramBackupScheduleMode>('manual')
const telegramBackupCustomValue = ref(15)
const telegramBackupCustomUnit = ref<TelegramBackupScheduleUnit>('minutes')
const telegramBackupAdvancedCron = ref('')

const loadData = async () => {
  loading.value = true
  const msg = await HttpUtils.get('api/settings')
  if (msg.success && msg.obj) setData(msg.obj)
  loading.value = false
}

const transportModes = computed(() => [
  { title: i18n.global.t('telegram.transportProxy'), value: 'proxy' },
  { title: i18n.global.t('telegram.transportOutbound'), value: 'outbound' },
])
const outboundOptions = ref<{ title: string; value: string }[]>([])
const loadOutbounds = async () => {
  const msg = await HttpUtils.get('api/outbounds')
  const list = msg?.obj?.outbounds
  if (msg.success && Array.isArray(list)) {
    outboundOptions.value = list.map((o: any) => ({ title: `${o.tag} (${o.type})`, value: o.tag }))
  }
}

const route = useRoute()
onMounted(async () => {
  await Promise.all([loadData(), loadOutbounds()])
  const key = route.query.setting
  if (typeof key === 'string' && Object.hasOwn(defaultTelegramSettings, key)) void focusSetting(key)
})
onUnmounted(() => {
  backupRunController.value?.abort()
})

const setData = (data: TelegramSettingsMap) => {
  removePassphrase.value = false
  const normalized = normalizeSecretFields({ ...defaultTelegramSettings, ...data })
  settings.value = pickTelegramSettings(normalized)
  syncTelegramBackupScheduleFromCron(settings.value.telegramBackupCron)
  oldSettings.value = { ...settings.value }
}

const boolSetting = (key: string) => computed({
  get: () => settings.value[key] === 'true',
  set: (value: boolean) => { settings.value[key] = value ? 'true' : 'false' },
})

const telegramEnabled = boolSetting('telegramEnabled')
const telegramNotifyCpu = boolSetting('telegramNotifyCpu')
const telegramNotifyNodes = boolSetting('telegramNotifyNodes')
const telegramReport = boolSetting('telegramReport')
const telegramBackupEnabled = boolSetting('telegramBackupEnabled')
watch([telegramEnabled, telegramBackupEnabled], () => { removePassphrase.value = false })

const numericError = (value: string, max: number) =>
  integerInRange(value, 1, max) ? '' : i18n.global.t('setting.integerRange', { min: 1, max })
const thresholdError = computed(() => numericError(settings.value.telegramCpuThreshold, 100))
const sizeError = computed(() => telegramEnabled.value ? numericError(settings.value.telegramBackupMaxSizeMB, 50) : '')

const telegramBackupExcludeTables = computed({
  get: () => settings.value.telegramBackupExcludeTables
    .split(',')
    .map(item => item.trim())
    .filter(item => telegramBackupExcludeTableOptions.includes(item)),
  set: (value: string[]) => {
    settings.value.telegramBackupExcludeTables = telegramBackupExcludeTableOptions
      .filter(item => value.includes(item))
      .join(',')
  },
})

const telegramBackupScheduleOptions = computed(() => [
  { title: i18n.global.t('telegram.backup.schedule.manual'), value: 'manual' },
  { title: i18n.global.t('telegram.backup.schedule.every15m'), value: 'every15m' },
  { title: i18n.global.t('telegram.backup.schedule.every30m'), value: 'every30m' },
  { title: i18n.global.t('telegram.backup.schedule.hourly'), value: 'hourly' },
  { title: i18n.global.t('telegram.backup.schedule.every6h'), value: 'every6h' },
  { title: i18n.global.t('telegram.backup.schedule.every12h'), value: 'every12h' },
  { title: i18n.global.t('telegram.backup.schedule.daily3'), value: 'daily3' },
  { title: i18n.global.t('telegram.backup.schedule.custom'), value: 'custom' },
  { title: i18n.global.t('telegram.backup.schedule.advanced'), value: 'advanced' },
])

const telegramBackupScheduleUnitOptions = computed(() => [
  { title: i18n.global.t('telegram.backup.schedule.minutes'), value: 'minutes' },
  { title: i18n.global.t('telegram.backup.schedule.hours'), value: 'hours' },
])

const telegramBackupCustomMax = computed(() => telegramBackupCustomUnit.value === 'hours' ? 23 : 59)

const telegramBackupScheduleState = computed(() => ({
  mode: telegramBackupScheduleMode.value,
  customValue: Number(telegramBackupCustomValue.value),
  customUnit: telegramBackupCustomUnit.value,
  advancedCron: telegramBackupAdvancedCron.value,
}))

const telegramBackupScheduleErrors = computed(() => {
  return validateTelegramBackupSchedule(telegramBackupScheduleState.value)
    .map(error => i18n.global.t('telegram.backup.schedule.errors.' + error))
})

const telegramBackupPassphraseErrors = computed(() => {
  if (removePassphrase.value || !telegramEnabled.value || !hasWeakTelegramBackupPassphrase(settings.value.telegramBackupPassphrase)) {
    return []
  }
  return [i18n.global.t('telegram.backup.passphraseMinLength')]
})

const syncTelegramBackupScheduleFromCron = (cron: string) => {
  const schedule = parseTelegramBackupSchedule(cron)
  telegramBackupScheduleMode.value = schedule.mode
  telegramBackupCustomValue.value = schedule.customValue
  telegramBackupCustomUnit.value = schedule.customUnit
  telegramBackupAdvancedCron.value = schedule.advancedCron
}

const updateTelegramBackupCronFromSchedule = () => {
  settings.value.telegramBackupCron = serializeTelegramBackupSchedule(telegramBackupScheduleState.value)
}

const handleTelegramBackupScheduleModeChange = () => {
  if (telegramBackupScheduleMode.value === 'advanced' && !telegramBackupAdvancedCron.value.trim()) {
    telegramBackupAdvancedCron.value = settings.value.telegramBackupCron.trim()
  }
  updateTelegramBackupCronFromSchedule()
}

const telegramSettingsPayload = () => {
  const payload = settingsPatch(pickTelegramSettings(settings.value), oldSettings.value)
  // An empty replacement means the operator cancelled editing. Only the
  // dedicated checkbox requests deletion of a saved backup passphrase.
  if (payload.telegramBackupPassphrase === '') delete payload.telegramBackupPassphrase
  if (removePassphrase.value && !telegramBackupEnabled.value) payload.telegramBackupPassphrase = ''
  if (settings.value.telegramEnabled !== 'true') {
    delete payload.telegramBackupEnabled
    delete payload.telegramBackupPassphrase
    delete payload.telegramBackupPassphraseHasSecret
    delete payload.telegramBackupCron
    delete payload.telegramBackupExcludeTables
    delete payload.telegramBackupMaxSizeMB
  }
  return payload
}

const persistTelegramSettings = async (showToast = true): Promise<boolean> => {
  if (!oldSettings.value || thresholdError.value || sizeError.value || telegramBackupScheduleErrors.value.length > 0 || telegramBackupPassphraseErrors.value.length > 0) {
    return false
  }
  loading.value = true
  const payload = telegramSettingsPayload()
  const msg = await HttpUtils.post('api/save', { object: 'settings', action: 'set', data: JSON.stringify(payload) })
  if (msg.success) {
    if (showToast) {
      push.success({
        title: i18n.global.t('success'),
        duration: 5000,
        message: i18n.global.t('actions.set') + ' ' + i18n.global.t('telegram.title'),
      })
    }
    setData(msg.obj.settings)
  }
  loading.value = false
  return msg.success
}

const save = async () => {
  await persistTelegramSettings(true)
}

const detectTelegramChat = async () => {
  detectChatLoading.value = true
  const token = settings.value.telegramBotToken.trim()
  const payload = token ? { telegramBotToken: token } : {}
  const msg = await HttpUtils.post('api/telegram/detect-chat', payload)
  if (msg.success) {
    const result = msg.obj as TelegramChatDetectionResult
    if (result.success && result.chatID) {
      settings.value.telegramChatID = result.chatID
      push.success({
        title: i18n.global.t('success'),
        duration: 5000,
        message: i18n.global.t('telegram.detectChatSuccess'),
      })
    } else {
      push.warning({
        title: i18n.global.t('telegram.detectChatFailed'),
        duration: 8000,
        message: i18n.global.t('telegram.detectChatErrors.' + (result.errorClass ?? 'unknown')),
      })
    }
  }
  detectChatLoading.value = false
}

const testTelegram = async () => {
  testLoading.value = true
  testResult.value = null
  if (hasUnsavedChanges.value) {
    const saved = await persistTelegramSettings(false)
    if (!saved) {
      testLoading.value = false
      return
    }
  }
  const msg = await HttpUtils.post('api/telegram/test', {})
  if (msg.success) {
    testResult.value = msg.obj as TelegramResult
  }
  testLoading.value = false
}

const sendTelegramBackupNow = async () => {
  backupRunController.value?.abort()
  const controller = new AbortController()
  backupRunController.value = controller
  backupRunLoading.value = true
  const msg = await HttpUtils.post('api/telegram/backup/run', {}, { signal: controller.signal })
  backupRunStatus.value = {
    success: msg.success,
    timestamp: new Date().toLocaleString(),
    errorClass: msg.success ? undefined : String(msg.obj?.errorClass ?? msg.msg),
  }
  backupRunLoading.value = false
  backupRunController.value = null
}

const hasUnsavedChanges = computed(() => {
  return Object.keys(telegramSettingsPayload()).length > 0
})
</script>

<style scoped>
:deep(.v-messages__message) {
  white-space: normal;
  overflow-wrap: anywhere;
  line-height: 1.45;
}
:deep(.v-switch .v-label) {
  white-space: normal;
}

.telegram-backup-disabled {
  opacity: 0.62;
}
</style>
