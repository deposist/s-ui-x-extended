<template>
  <v-row density="compact">
    <v-col cols="12" class="v-card-subtitle" style="margin-top: -5px;">{{ label }} <SettingInfo :text="$t('setting.hint.simpleDns')" /></v-col>
    <v-col :cols="data.type == 'local' ? 12 : 4">
      <v-select
        hide-details
        :label="$t('type')"
        :items="['udp','tcp','local','tls','quic','h3']"
        @update:model-value="updateType($event)"
        density="compact"
        :class="data.type != 'local' ? 'noGutters' : ''"
        :model-value="data.type">
      </v-select>
    </v-col>
    <v-col cols="5" v-if="data.type != 'local'">
      <v-text-field
        :model-value="data.server"
        @update:model-value="$emit('update:data', { ...data, server: $event })"
        :label="$t('in.addr')"
        density="compact"
        class="noGutters"
        hide-details>
      </v-text-field>
    </v-col>
    <v-col cols="3" v-if="data.type != 'local'">
      <v-text-field
        :model-value="data.server_port"
        @update:model-value="$emit('update:data', { ...data, server_port: $event ? Number($event) : undefined })"
        :label="$t('in.port')"
        density="compact"
        type="number"
        class="noGutters"
        min="1" max="65535"
        hide-details>
      </v-text-field>
    </v-col>
  </v-row>
</template>

<script lang="ts">
import SettingInfo from './SettingInfo.vue'
export default {
  components: { SettingInfo },
  props: ['data', 'label'],
  emits: ['update:data'],
  methods: {
    updateType(t:string) {
      const server = { ...this.data, type: t }
      if (t === 'local') {
        delete server.server
        delete server.server_port
      }
      this.$emit('update:data', server)
    }
  }
}
</script>

<style>
.noGutters .v-field__input,
.noGutters .v-field {
  text-align: center !important;
  padding-inline-end: 0 !important;
}
</style>