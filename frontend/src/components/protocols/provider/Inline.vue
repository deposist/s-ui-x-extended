<template>
  <v-card subtitle="Inline">
    <v-card :subtitle="$t('types.provider.outbounds')" class="mt-2">
      <v-card-text>
        <ProtocolJson
          v-model="data.outbounds"
          :label="$t('types.provider.outbounds')"
          :hint="$t('types.provider.outboundsHint')"
          :invalid-message="$t('types.provider.outboundsArrayError')"
          :rows="10"
          multiple
          @invalid="$emit('invalid', $event)"
        />
      </v-card-text>
    </v-card>
    <v-row class="mt-1">
      <v-col cols="12" sm="6" md="4">
        <v-switch
          color="primary"
          hide-details
          :label="$t('types.provider.removeEmojis')"
          v-model="data.remove_emojis">
        </v-switch>
      </v-col>
    </v-row>
    <HealthCheck :data="data" />
  </v-card>
</template>

<script lang="ts">
import ProtocolJson from '@/components/protocols/ProtocolJson.vue'
import HealthCheck from './HealthCheck.vue'

export default {
  props: { data: { type: Object, required: true } },
  components: { HealthCheck, ProtocolJson },
  emits: ['invalid'],
  created() {
    if (this.$props.data.outbounds == null) this.$props.data.outbounds = []
  },
}
</script>
