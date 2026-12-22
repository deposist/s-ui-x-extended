<template>
  <section class="my-4">
    <v-alert variant="tonal" density="compact" color="info" class="mb-4">
      {{ $t('types.control.' + description) }}
    </v-alert>
    <v-row v-if="data.type === SrvTypes.Manager">
      <v-col cols="12" md="4">
        <v-select :model-value="data.database.driver" :items="drivers" :label="text('driver')"
          :hint="text('driverHint')" persistent-hint @update:model-value="setDriver" />
      </v-col>
      <v-col cols="12" md="8">
        <v-text-field v-model="data.database.dsn" :type="sqlite ? 'text' : 'password'" autocomplete="new-password"
          :label="text(sqlite ? 'sqlite' : 'dsn')" :hint="text(sqlite ? 'sqliteHint' : 'dsnHint')" persistent-hint />
      </v-col>
    </v-row>
    <v-row v-if="isControlAPI(data.type)">
      <v-col cols="12" md="6">
        <v-select :model-value="data.api_type" :items="roles" :label="text('role')" :hint="text('roleHint')" persistent-hint
          @update:model-value="switchAPIRole(data, $event)" />
      </v-col>
      <v-col v-if="data.type === SrvTypes.ManagerAPI" cols="12" md="6">
        <v-select v-model="data.protocol_type" :items="protocols" :label="text('protocol')" :hint="text('protocolHint')"
          persistent-hint @update:model-value="value => { if (value !== 'http') delete data.cors }" />
      </v-col>
      <v-col cols="12">
        <v-text-field v-model="data.api_key" autocomplete="new-password" :type="showKey ? 'text' : 'password'"
          :label="text('apiKey')" :hint="text('apiKeyHint')" persistent-hint>
          <template #append-inner>
            <v-btn size="small" variant="text" :aria-label="text(showKey ? 'mask' : 'reveal')"
              :icon="showKey ? 'mdi-eye-off' : 'mdi-eye'" @click="showKey = !showKey" />
          </template>
        </v-text-field>
        <v-btn v-if="data.api_type === 'server'" size="small" class="mt-2" variant="tonal" color="primary"
          @click="data.api_key = RandomUtil.randomSeq(40)">{{ text('generate') }}</v-btn>
      </v-col>
      <template v-if="data.api_type === 'client'">
        <v-col cols="12" md="8">
          <v-text-field v-model.trim="data.server" :label="text('address')" :hint="text('addressHint')" persistent-hint />
        </v-col>
        <v-col cols="12" md="4">
          <v-text-field v-model.number="data.server_port" type="number" min="1" max="65535"
            :label="text('port')" :hint="text('portHint')" persistent-hint />
        </v-col>
      </template>
      <template v-else-if="data.protocol_type === 'http'">
        <v-col v-for="field in corsLists" :key="field.name" cols="12" md="6">
          <v-combobox :model-value="data.cors?.[field.name] ?? []" multiple chips closable-chips
            :label="text(field.label)" :hint="text(field.label + 'Hint')" persistent-hint
            @update:model-value="values => setCors(field.name, values.length ? values : undefined)" />
        </v-col>
        <v-col cols="12">
          <v-text-field :model-value="data.cors?.max_age" type="number" min="0" step="1"
            :label="text('maxAge')" :hint="text('maxAgeHint')" persistent-hint
            @update:model-value="value => setCors('max_age', value === '' || value == null ? undefined : Number(value))" />
        </v-col>
      </template>
      <template v-else-if="data.type === SrvTypes.NodeManagerAPI">
        <v-col v-for="field in intervals" :key="field.name" cols="12" md="6">
          <v-text-field :model-value="data[field.name]" :label="text(field.label)" :hint="text(field.label + 'Hint')"
            persistent-hint @update:model-value="value => value?.trim() ? data[field.name] = value.trim() : delete data[field.name]" />
        </v-col>
      </template>
    </v-row>
    <v-row v-if="data.type === SrvTypes.Node || data.api_type === 'server'">
      <v-col cols="12" :md="data.type === SrvTypes.Node ? 6 : 12">
        <v-combobox v-model="data.manager" :items="managers" :label="text('manager')" :hint="text('managerHint')" persistent-hint />
      </v-col>
      <template v-if="data.type === SrvTypes.Node">
        <v-col cols="12" md="6">
          <v-text-field v-model.trim="data.uuid" :label="text('uuid')" :hint="text('uuidHint')" persistent-hint />
        </v-col>
        <v-col cols="12">
          <v-autocomplete v-model="data.inbounds" :items="inboundTags" multiple chips closable-chips
            :label="text('inbounds')" :hint="text('inboundsHint')" persistent-hint />
        </v-col>
        <v-col v-for="(type, key) in limiters" :key="key" cols="12" md="6">
          <v-autocomplete v-model="data[key]" :items="tagsForLimiter(type)" multiple chips closable-chips
            :label="text(key)" :hint="text('limiterHint')" persistent-hint />
        </v-col>
      </template>
    </v-row>
    <template v-if="data.api_type === 'client'">
      <OutTLS v-if="data.tls" :outbound="data" />
      <Dial :dial="data" />
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { isControlAPI, SrvTypes, switchAPIRole } from '@/types/services'
import RandomUtil from '@/plugins/randomUtil'
import Data from '@/store/modules/data'
import OutTLS from '@/components/tls/OutTLS.vue'
import Dial from '@/components/Dial.vue'
import adapterTypes from '../../../../core/capabilities/node.json'

const props = defineProps<{ data: Record<string, any> }>()
const { t } = useI18n()
const text = (key: string) => t('types.control.' + key)
const showKey = ref(false)
const sqlite = computed(() => props.data.database?.driver === 'sqlite')
const drivers = [{ title: 'SQLite', value: 'sqlite' }, { title: 'PostgreSQL', value: 'postgresql' }]
const roles = computed(() => ['server', 'client'].map(value => ({ title: text(value), value })))
const protocols = [{ title: 'HTTP', value: 'http' }, { title: 'gRPC', value: 'grpc' }]
const corsLists = [{ name: 'allowed_origins', label: 'allowedOrigins' }, { name: 'exposed_headers', label: 'exposedHeaders' }]
const intervals = [{ name: 'keep_alive', label: 'keepAlive' }, { name: 'keep_alive_timeout', label: 'keepAliveTimeout' }]
const limiters = adapterTypes.limiters
const description = computed(() => ({
  'manager': 'managerInfo', 'node': 'nodeInfo', 'manager-api': 'apiInfo',
  'node-manager-api': 'nodeAPIInfo',
} as Record<string, string>)[props.data.type])
const managers = computed(() => {
  const clientType = props.data.type === SrvTypes.ManagerAPI ? SrvTypes.ManagerAPI : SrvTypes.NodeManagerAPI
  return Data().services.filter(row => row.id !== props.data.id &&
    (row.type === SrvTypes.Manager || (row.type === clientType && row.api_type === 'client'))).map(row => row.tag)
})
const inboundTags = computed(() => Data().inbounds.filter(i => adapterTypes.inbounds.includes(i.type)).map(i => i.tag))
const tagsForLimiter = (type: string) => Data().outbounds.filter(row => row.type === type).map(row => row.tag)
function setDriver(driver: string) {
  if (driver === props.data.database.driver) return
  props.data.database = { driver, dsn: driver === 'sqlite' ? 'fleet.db' : '' }
}
function setCors(key: string, value: unknown) {
  const options = { ...props.data.cors }
  if (value === undefined) delete options[key]
  else options[key] = value
  if (Object.keys(options).length) props.data.cors = options
  else delete props.data.cors
}
</script>
