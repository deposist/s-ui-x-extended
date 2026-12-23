<template>
  <v-row>
    <v-col cols="12" sm="6">
      <v-autocomplete
        v-model="selected"
        :items="tags"
        :label="$t('types.failover.providers')"
        :disabled="data.use_all_providers"
        chips multiple closable-chips hide-details
      />
    </v-col>
    <v-col cols="12" sm="6">
      <v-switch
        v-model="data.use_all_providers"
        :label="$t('types.failover.useAllProviders')"
        color="primary" hide-details
      />
    </v-col>
  </v-row>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import Data from '@/store/modules/data'

const props = defineProps<{ data: { providers?: string | string[], use_all_providers?: boolean } }>()
const store = Data()
const tags = computed(() => store.providers.map(item => item.tag))
const selected = computed({
  get: () => typeof props.data.providers === 'string'
    ? [props.data.providers]
    : props.data.providers ?? [],
  set: (value: string[]) => {
    if (value.length) props.data.providers = value
    else delete props.data.providers
  },
})
</script>
