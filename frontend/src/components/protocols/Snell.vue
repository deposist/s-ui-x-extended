<template>
  <v-card subtitle="Snell">
    <v-row>
      <v-col cols="12" sm="6">
        <v-select :model-value="data.version" :items="inbound ? [5, 6] : [4, 6]" :label="$t('types.snell.version')"
          :hint="$t('types.snell.versionHint')" persistent-hint @update:model-value="changeVersion" />
      </v-col>
      <v-col cols="12" sm="6">
        <v-text-field v-model="data.psk" :type="showPSK ? 'text' : 'password'" autocomplete="new-password"
          :label="$t('types.snell.psk')" :hint="$t('types.snell.pskHint')" persistent-hint
          :error-messages="validPSK ? [] : [$t('types.snell.pskRequired')]"
          :append-inner-icon="showPSK ? 'mdi-eye-off' : 'mdi-eye'" @click:append-inner="showPSK = !showPSK">
          <template #append>
            <v-btn icon="mdi-refresh" size="x-small" variant="text" :aria-label="$t('actions.generate')"
              @click="data.psk = RandomUtil.randomShadowsocksPassword(32)" />
          </template>
        </v-text-field>
      </v-col>
      <v-col v-if="inbound" cols="12">
        <v-switch v-model="data.snell_psk_only" :label="$t('types.snell.shared')"
          :hint="$t('types.snell.sharedHint')" persistent-hint color="primary" />
      </v-col>
      <template v-else>
        <v-col cols="12" sm="6">
          <v-text-field v-model="data.userkey" type="password" autocomplete="new-password"
            :label="$t('types.snell.userkey')" :hint="$t('types.snell.keyHint')" persistent-hint />
        </v-col>
        <v-col cols="12" sm="6">
          <v-select :model-value="data.network" clearable :items="['tcp', 'udp']" :label="$t('types.snell.network')"
            :hint="$t('types.snell.networkHint')" persistent-hint @update:model-value="v => v ? data.network = v : delete data.network" />
        </v-col>
        <v-col cols="12" sm="6">
          <v-switch color="primary" v-model="data.reuse" :label="$t('types.snell.reuse')"
            :hint="$t('types.snell.reuseHint')" persistent-hint />
        </v-col>
      </template>
      <template v-if="data.version !== 6">
        <v-col cols="12" sm="6">
          <v-select :model-value="data.obfs_mode ?? 'none'" :label="$t('types.snell.obfsMode')" :items="['none', 'http', 'tls']"
            :hint="$t('types.snell.obfsHint')" persistent-hint @update:model-value="setObfs" />
        </v-col>
        <v-col v-if="!inbound && data.obfs_mode && data.obfs_mode !== 'none'" cols="12" sm="6">
          <v-text-field v-model="data.obfs_host" :label="$t('types.snell.obfsHost')" :hint="$t('types.snell.hostHint')" persistent-hint />
        </v-col>
      </template>
      <v-col v-else cols="12" sm="6">
        <v-select v-model="data.mode" :items="['default', 'unshaped', 'unsafe-raw']" :label="$t('types.snell.mode')"
          :hint="$t('types.snell.modeHint')" persistent-hint />
      </v-col>
    </v-row>
  </v-card>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import RandomUtil from '@/plugins/randomUtil'

const props = defineProps<{ data: Record<string, any>, inbound?: boolean }>()
const showPSK = ref(false)
const validPSK = computed(() => {
  const length = new TextEncoder().encode(props.data.psk ?? '').length
  return props.data.version === 6 ? length >= 12 && length <= 255 : length > 0
})

function setObfs(mode: string) {
  props.data.obfs_mode = mode
  if (mode === 'none') delete props.data.obfs_host
}
function changeVersion(version: number) {
  props.data.version = version
  if (version === 6) {
    delete props.data.obfs_mode
    delete props.data.obfs_host
  } else {
    delete props.data.mode
  }
}
</script>
