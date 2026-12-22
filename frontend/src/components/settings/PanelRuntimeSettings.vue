<template>
  <div class="runtime-grid">
    <v-card variant="outlined" class="runtime-card">
      <h3>{{ $t('setting.runtime.sessionTitle') }}</h3>
      <v-switch
        v-model="settings.forceCookieSecure" data-setting="forceCookieSecure" true-value="true" false-value="false"
        :label="$t('setting.runtime.forceCookieSecure')"
        :hint="$t('setting.hint.forceCookieSecure')" persistent-hint color="primary"
      />
      <v-alert v-if="usingHttp && settings.forceCookieSecure === 'true'" type="warning" variant="tonal" density="compact">
        {{ $t('setting.runtime.httpWarning') }}
      </v-alert>
      <v-switch
        v-model="settings.sessionSameSiteStrict" data-setting="sessionSameSiteStrict" true-value="true" false-value="false"
        :label="$t('setting.runtime.sessionSameSiteStrict')"
        :hint="$t('setting.hint.sessionSameSiteStrict')" persistent-hint color="primary"
      />
      <v-switch
        v-model="settings.ipShowRaw" data-setting="ipShowRaw" true-value="true" false-value="false"
        :label="$t('setting.runtime.ipShowRaw')"
        :hint="$t('setting.hint.ipShowRaw')" persistent-hint color="warning"
      />
    </v-card>

    <v-card variant="outlined" class="runtime-card">
      <h3>{{ $t('setting.runtime.retentionTitle') }}</h3>
      <v-text-field
        v-for="key of retentionKeys" :key="key" v-model="settings[key]" :data-setting="key"
        type="number" min="0" max="106751" :error-messages="errors[key]"
        :label="$t('setting.runtime.' + key)" :suffix="$t('setting.unit.days')"
        :hint="$t('setting.hint.' + key)" persistent-hint
      />
      <v-text-field
        v-model="settings.observabilityMemoryCapMB" data-setting="observabilityMemoryCapMB" type="number" min="1" max="1024"
        :error-messages="errors.observabilityMemoryCapMB"
        :label="$t('setting.runtime.observabilityMemoryCapMB')" :suffix="$t('setting.unit.megabytes')"
        :hint="$t('setting.hint.observabilityMemoryCapMB')" persistent-hint
      />
    </v-card>

    <v-card variant="outlined" class="runtime-card certificate">
      <h3>{{ $t('setting.runtime.ipCertificateTitle') }}</h3>
      <p class="text-body-2 text-medium-emphasis">{{ $t('setting.hint.ipCertificate') }}</p>
      <v-switch
        v-model="settings.ipCertEnabled" data-setting="ipCertEnabled" true-value="true" false-value="false"
        :label="$t('setting.runtime.ipCertEnabled')"
        :hint="$t('setting.hint.ipCertEnabled')" persistent-hint color="primary"
      />
      <div class="certificate-fields">
        <v-text-field
          v-model.trim="settings.ipCertTargetIP" data-setting="ipCertTargetIP" :error-messages="errors.ipCertTargetIP"
          :label="$t('setting.runtime.ipCertTargetIP')"
          :hint="$t('setting.hint.ipCertTargetIP')" persistent-hint
        />
        <v-text-field
          v-model.trim="settings.ipCertEmail" data-setting="ipCertEmail" type="email" :error-messages="errors.ipCertEmail"
          :label="$t('setting.runtime.ipCertEmail')"
          :hint="$t('setting.hint.ipCertEmail')" persistent-hint
        />
        <v-text-field
          v-model="settings.ipCertChallengePort" data-setting="ipCertChallengePort" type="number" min="1" max="65535"
          :error-messages="errors.ipCertChallengePort"
          :label="$t('setting.runtime.ipCertChallengePort')"
          :hint="$t('setting.hint.ipCertChallengePort')" persistent-hint
        />
        <v-select
          v-model="settings.ipCertApplyTarget" data-setting="ipCertApplyTarget" :items="targets"
          :label="$t('setting.runtime.ipCertApplyTarget')"
          :hint="$t('setting.hint.ipCertApplyTarget')" persistent-hint
        />
      </div>
      <v-alert v-if="settings.ipCertEnabled === 'true'" type="warning" variant="tonal" density="compact">
        {{ $t(settings.ipCertApplyTarget.startsWith('inbound:') ? 'setting.runtime.profileWarning' : 'setting.runtime.panelWarning') }}
      </v-alert>
    </v-card>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Data from '@/store/modules/data'
import type { tls } from '@/types/tls'

const props = defineProps<{ settings: Record<string, string>, errors: Record<string, string> }>()
const { t } = useI18n()
const usingHttp = typeof window !== 'undefined' && window.location.protocol === 'http:'
const retentionKeys = ['auditRetentionDays', 'ipHistoryRetentionDays']
const targets = computed(() => {
  const selected = props.settings.ipCertApplyTarget
  const items = [
    { title: t('setting.runtime.panel'), value: 'panel' },
    ...Data().tlsConfigs.filter((profile: tls) => profile.id).map((profile: tls) => ({
      title: t('setting.runtime.tlsProfile', { name: profile.name || profile.id }), value: 'inbound:' + profile.id,
    })),
  ]
  if (selected && !items.some(item => item.value === selected)) {
    items.push({ title: t('setting.runtime.missingProfile', { id: selected.replace(/^inbound:/, '') }), value: selected })
  }
  return items
})
</script>

<style scoped>
.runtime-grid, .certificate-fields {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, max(23rem, 45%)), 1fr));
  gap: 1rem;
}
.runtime-card {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  padding: clamp(1rem, 2vw, 1.5rem);
  min-width: 0;
  border-color: rgba(var(--v-theme-on-surface), 0.14);
}
.runtime-card h3 {
  margin: 0;
  overflow-wrap: anywhere;
  font-size: 1rem;
  font-weight: 600;
  line-height: 1.4;
}
.runtime-card :deep(.v-input) {
  flex: none;
  min-width: 0;
}
.runtime-card :deep(.v-messages__message) {
  font-size: 0.8125rem;
  line-height: 1.45;
  overflow-wrap: anywhere;
  hyphens: none;
}
.runtime-card :deep(.v-selection-control .v-label) {
  white-space: normal;
  opacity: 1;
}
.certificate {
  grid-column: 1 / -1;
}
.certificate-fields {
  gap: 1.25rem;
}
</style>
