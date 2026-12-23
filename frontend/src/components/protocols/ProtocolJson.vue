<template>
  <v-textarea
    :model-value="draft"
    :label="label"
    :hint="hint"
    :error-messages="invalid ? [invalidMessage] : []"
    persistent-hint
    variant="outlined"
    auto-grow
    :rows="rows"
    style="font-family: monospace"
    @update:model-value="edit"
  />
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'

const props = defineProps<{
  modelValue: unknown
  multiple?: boolean
  rows: number
  label: string
  hint: string
  invalidMessage: string
}>()
const emit = defineEmits<{
  'update:modelValue': [value: unknown]
  invalid: [value: boolean]
}>()
const draft = ref('')
const invalid = ref(false)

function isProtocol(value: unknown) {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
    && 'type' in value && typeof value.type === 'string' && value.type.trim() !== ''
}
function validate(value: unknown) {
  const valid = props.multiple ? Array.isArray(value) && value.every(isProtocol) : isProtocol(value)
  invalid.value = !valid
  emit('invalid', !valid)
  return valid
}

// Keep incomplete input visible. Only replace it when another editor changes the model.
let lastEdit: string | undefined
watch(() => JSON.stringify(props.modelValue), serialized => {
  if (serialized !== undefined && serialized === lastEdit) return
  const value = props.modelValue ?? (props.multiple ? [] : {})
  draft.value = JSON.stringify(value, null, 2)
  validate(value)
  lastEdit = undefined
}, { immediate: true })

function edit(text: string) {
  draft.value = text
  let value: unknown
  try {
    value = props.multiple && !text.trim() ? [] : JSON.parse(text)
  } catch {
    validate(null)
    return
  }
  if (validate(value)) {
    lastEdit = JSON.stringify(value)
    emit('update:modelValue', value)
  }
}
</script>
