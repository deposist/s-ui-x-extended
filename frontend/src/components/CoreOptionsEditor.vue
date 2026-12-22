<template>
  <v-expansion-panels v-if="show" v-model="opened" class="core-options-editor my-4" variant="accordion"
    :data-core-scope="scope || 'Global'">
    <v-expansion-panel value="options">
      <v-expansion-panel-title>
        <span class="text-subtitle-2">{{ title || $t('types.coreOptions.title') }}</span>
      </v-expansion-panel-title>
      <v-expansion-panel-text>
        <v-progress-linear v-if="loading" indeterminate color="primary" />
        <v-alert v-else-if="error" density="compact" type="error" variant="tonal">
          {{ $t('types.coreOptions.schemaUnavailable') }}
          <v-btn variant="text" size="small" @click="load">{{ $t('types.coreOptions.retry') }}</v-btn>
        </v-alert>
        <template v-else-if="doc && schema">
          <p class="text-body-2 text-medium-emphasis mb-4">{{ $t('types.coreOptions.description') }}</p>
          <CoreOptionField :key="scope + '.' + (modelValue.type || '')" :schema="schema" :doc="doc"
            :value="modelValue" :path="scope || 'config'" :config="scope ? store.config : modelValue"
            :name="scope" :depth="0" @update="update" />
        </template>
        <p v-else-if="doc">{{ $t('types.coreOptions.noOptions') }}</p>
      </v-expansion-panel-text>
    </v-expansion-panel>
  </v-expansion-panels>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, ref, shallowRef, watch } from 'vue'
import Data from '@/store/modules/data'
import { loadSchema } from './coreOptions/catalog'
import { schemaFor, type Document, type Scope, type Value } from './coreOptions/schema'

const CoreOptionField = defineAsyncComponent(() => import('./coreOptions/CoreOptionField.vue'))
const props = withDefaults(defineProps<{ modelValue: Value, scope?: Scope, exclude?: string[], title?: string }>(), {
  scope: '', exclude: () => [],
})
const emit = defineEmits<{ 'update:modelValue': [value: Value] }>()
const store = computed(() => Data())
const doc = shallowRef<Document>()
const loading = ref(false)
const error = ref(false)
const opened = ref<string>()
const show = computed(() => {
  if (!props.modelValue) return false
  const type = props.modelValue.type
  if (props.scope === 'Service' && ['manager', 'node'].includes(type)) return false
  if (props.scope === 'Inbound' && ['bond', 'core-failover'].includes(type)) return false
  return props.scope !== 'Outbound' || !['block', 'bond', 'subscription', 'failover'].includes(type)
})
const schema = computed(() => doc.value && schemaFor(doc.value, props.scope, props.modelValue, props.exclude))

async function load() {
  if (loading.value || doc.value) return
  loading.value = true
  error.value = false
  try { doc.value = await loadSchema() }
  catch { error.value = true }
  finally { loading.value = false }
}
watch(opened, value => { if (value === 'options') void load() })

function update(value: Value) {
  if (!props.scope) {
    // The other settings controls bind directly into these two objects.
    value.log ??= {}
    value.experimental ??= {}
  }
  emit('update:modelValue', value)
}
</script>
