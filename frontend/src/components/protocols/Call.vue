<template>
  <v-card subtitle="Call">
    <v-row>
      <v-col cols="12" sm="6">
        <v-select :model-value="data.platform" :items="platforms"
          :label="$t('types.call.platform')" :hint="$t('types.call.platformHint')" persistent-hint
          @update:model-value="selectCallPlatform(data, $event)" />
      </v-col>
      <v-col v-if="options.modes.length" cols="12" sm="6">
        <v-select :model-value="data.mode" :items="options.modes" clearable
          :label="$t('types.call.mode')" :hint="$t('types.call.modeHint')" persistent-hint
          @update:model-value="value => value ? data.mode = value : delete data.mode" />
      </v-col>
      <v-col cols="12">
        <v-text-field v-model.trim="data.join_link" :label="$t('types.call.joinLink')"
          :hint="$t(direction === 'out' ? 'types.call.joinLinkOutboundHint' : 'types.call.joinLinkHint')"
          persistent-hint autocomplete="off" />
      </v-col>
      <v-col v-if="options.credentials" cols="12">
        <v-text-field :model-value="data.credentials_path" placeholder="blink.json"
          :label="$t('types.call.credentialsPath')" :hint="$t('types.call.credentialsHint')" persistent-hint
          @update:model-value="value => value?.trim() ? data.credentials_path = value.trim() : delete data.credentials_path" />
      </v-col>
      <template v-if="options.login">
        <v-col cols="12" sm="6">
          <v-text-field v-model.trim="data.email" autocomplete="off" type="email"
            :label="$t('types.call.email')" :hint="$t('types.call.loginHint')" persistent-hint />
        </v-col>
        <v-col cols="12" sm="6">
          <v-text-field v-model="data.password" type="password" autocomplete="new-password"
            :label="$t('types.call.password')" :hint="$t('types.call.passwordHint')" persistent-hint />
        </v-col>
      </template>
    </v-row>
    <v-card v-if="options.cookies" border density="compact" color="background" class="mt-4">
      <v-card-subtitle class="pt-2">{{ $t('types.call.cookies') }}</v-card-subtitle>
      <v-card-text>
        <p class="text-body-2 mb-3">{{ $t(options.credentials ? 'types.call.blinkCookies' : 'types.call.cookiesHint') }}</p>
        <v-row v-for="(cookie, index) in data.cookies" :key="index" align="center">
          <v-col cols="12" sm="5">
            <v-combobox v-model="cookie.name" :label="$t('types.call.cookieName')" :items="cookieNames" hide-details="auto" />
          </v-col>
          <v-col cols="10" sm="5">
            <v-text-field v-model="cookie.value" type="password" autocomplete="new-password" hide-details="auto" :label="$t('types.call.cookieValue')" />
          </v-col>
          <v-col cols="2">
            <v-btn icon="mdi-delete" :aria-label="$t('actions.del')" variant="text" color="error" size="small" @click="removeCookie(Number(index))" />
          </v-col>
        </v-row>
        <v-btn class="mt-2" color="primary" variant="tonal" size="small" prepend-icon="mdi-plus" @click="addCookie">
          {{ $t('types.call.addCookie') }}
        </v-btn>
      </v-card-text>
    </v-card>
    <v-row class="mt-2">
      <v-col cols="12" sm="6">
        <v-text-field type="number" min="0" step="1" :model-value="data.read_buffer" :label="$t('types.call.readBuffer')"
          :hint="$t('types.call.readBufferHint')" persistent-hint @update:model-value="setSize('read_buffer', $event)" />
      </v-col>
      <v-col v-if="options.buffered" cols="12" sm="6">
        <v-text-field type="number" min="0" step="1" :model-value="data.max_buffered_amount" :label="$t('types.call.maxBufferedAmount')"
          :hint="$t('types.call.maxBufferHint')" persistent-hint @update:model-value="setSize('max_buffered_amount', $event)" />
      </v-col>
    </v-row>
    <v-alert v-if="error" density="compact" variant="tonal" type="warning" class="mt-2" role="alert">
      {{ $t('types.call.' + error) }}
    </v-alert>
    <Dial v-if="direction === 'in'" :dial="data" :field-hints="fieldHints" />
  </v-card>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import Dial from '@/components/Dial.vue'
import { callError, callOptions, callPlatforms, selectCallPlatform, type CallDirection } from '@/utils/callOptions'

const props = defineProps<{ direction: CallDirection, data: Record<string, any>, fieldHints?: Record<string, string> }>()
const platforms = computed(() => callPlatforms(props.direction))
const options = computed(() => callOptions(props.data.platform, props.direction))
const error = computed(() => callError(props.data, props.direction))
const cookieNames = computed(() => {
  if (options.value.credentials) return ['blink_access_token', 'blink_refresh_token', 'blink_access_token_expires_at']
  return props.data.platform === 'wbstream' ? ['wb_access_token'] : []
})

function addCookie() {
  const cookies = props.data.cookies ??= []
  const name = cookieNames.value.find(name => !cookies.some((cookie: { name: string }) => cookie.name === name))
  cookies.push({ name: name ?? '', value: '' })
}
function removeCookie(index: number) {
  props.data.cookies.splice(index, 1)
  if (props.data.cookies.length === 0) delete props.data.cookies
}
function setSize(key: string, value: string | null) {
  if (value == null || value === '') delete props.data[key]
  else props.data[key] = Number(value)
}
</script>
