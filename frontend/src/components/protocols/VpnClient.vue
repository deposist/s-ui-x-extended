<template>
  <v-card subtitle="VPN Client">
    <v-row>
      <v-col cols="12" sm="6" md="4">
        <v-text-field
          v-model="data.address"
          :label="$t('types.vpn.address')"
          :placeholder="'10.0.0.2'"
          hide-details>
          <template #append-inner>
            <FieldHint :field-hints="fieldHints" field="address" />
          </template>
        </v-text-field>
      </v-col>
      <v-col cols="12" sm="6">
        <v-text-field
          v-model="data.key" type="password" autocomplete="new-password"
          :label="$t('types.vpn.key')"
          hide-details
          append-icon="mdi-refresh"
          @click:append="data.key = genKey()">
          <template #append-inner>
            <FieldHint :field-hints="fieldHints" field="vpn_user" />
          </template>
        </v-text-field>
      </v-col>
    </v-row>

    <v-row>
      <v-col cols="12" sm="6" md="4">
        <v-text-field
          v-model="data.default_gateway"
          :label="$t('types.vpn.defaultGateway')"
          :placeholder="'10.0.0.1'"
          hide-details>
          <template #append-inner>
            <FieldHint :field-hints="fieldHints" field="default_gateway" />
          </template>
        </v-text-field>
      </v-col>
    </v-row>

    <v-card :subtitle="$t('types.vpn.outbound')" class="mt-2">
      <v-card-text>
        <ProtocolJson
          v-model="data.outbound"
          :label="$t('types.vpn.outbound')"
          :hint="$t('types.vpn.outboundHint')"
          :invalid-message="$t('types.vpn.outboundObjectError')"
          :rows="8"
          @invalid="$emit('invalid', $event)"
        />
      </v-card-text>
    </v-card>
  </v-card>
</template>

<script lang="ts">
import ProtocolJson from '@/components/protocols/ProtocolJson.vue'
import RandomUtil from '@/plugins/randomUtil'
import FieldHint from '@/components/FieldHint.vue'

export default {
  emits: ['invalid'],
  props: {
    data: { type: Object, required: true },
    fieldHints: { type: Object, default: () => ({}) },
  },
  methods: {
    genKey(): string {
      return RandomUtil.randomUUID()
    },
  },
  components: { FieldHint, ProtocolJson },
}
</script>
