<template>
  <section ref="host" class="core-field" :class="{ 'core-field--nested': depth > 0 }" :data-core-option="path">
    <div v-if="depth > 0" class="core-field__header">
      <button v-if="structured" type="button" class="core-field__toggle" :aria-expanded="open" @click="open = !open">
        <v-icon :icon="open ? 'mdi-chevron-down' : 'mdi-chevron-right'" size="small" aria-hidden="true" />
        <strong>{{ display }}</strong>
        <v-chip size="x-small" class="ml-1">{{ count }}</v-chip>
      </button>
      <strong v-else>{{ display }}</strong>
      <code v-if="!listItem && display !== name">{{ name }}</code>
      <span class="core-field__actions">
        <v-btn v-if="listItem" :aria-label="text('moveUp')" :disabled="first" icon="mdi-arrow-up" size="x-small"
          variant="text" @click="emit('move', -1)" />
        <v-btn v-if="listItem" :aria-label="text('moveDown')" :disabled="last" icon="mdi-arrow-down" size="x-small"
          variant="text" @click="emit('move', 1)" />
        <v-btn v-if="!required" :aria-label="text('remove') + ' ' + display" icon="mdi-delete-outline"
          color="error" size="small" variant="text" @click="emit('remove')" />
      </span>
    </div>
    <p v-if="depth && hint && !listItem" class="core-field__hint">{{ hint }}</p>

    <template v-if="!structured || open">
      <v-select v-if="form.variants.length > 1" class="my-2" density="compact"
        :label="text('format')" :items="formItems" :model-value="form.index"
        :hint="manyToOne ? text('simplify') : ''" :persistent-hint="manyToOne" hide-details="auto"
        @update:model-value="setForm" />
      <template v-if="shape.type === 'object'">
        <v-select v-for="choice in shape.choices" :key="choice.key" class="my-3" density="compact"
          :label="description(choice.key).label" :hint="description(choice.key).hint" persistent-hint
          :items="choice.values" :model-value="choice.selected" @update:model-value="setChoice(choice.key, $event)" />
        <div v-if="options.length" class="core-field__add">
          <v-autocomplete v-model="selection" :label="text('search')" :items="options" clearable
            :filter-keys="['title', 'raw.hint']" density="compact" variant="outlined" hide-details="auto">
            <template #item="{ props: itemProps, item }">
              <v-list-item v-bind="itemProps" :subtitle="item.hint" lines="three" />
            </template>
          </v-autocomplete>
          <v-btn :disabled="!selection" color="primary" variant="tonal" @click="pick">
            {{ selection && isSet(record, selection) ? text('locate') : text('add') }}
          </v-btn>
        </div>
        <p v-if="selection" class="core-field__hint">{{ description(selection).hint }}</p>
        <div v-if="dictionary" class="core-field__add">
          <v-select v-if="mapNames?.length" v-model="mapKey" :items="mapNames" :label="text('mapName')" hide-details="auto" />
          <v-text-field v-else v-model="mapKey" :label="text('mapName')" hide-details="auto"
            :error-messages="mapKey && !mapKeyValid ? text('mapError') : ''" @keydown.enter.prevent="addMapKey" />
          <v-btn :disabled="!mapKeyValid" color="primary" variant="tonal" @click="addMapKey">{{ text('add') }}</v-btn>
        </div>
        <CoreOptionField v-for="key in active" :key="key" :ref="el => setChild(key, el)"
          :doc="doc" :config="config" :schema="childSchema(key)" :path="path + '.' + key" :name="key"
          :value="record[key]" :depth="depth + 1" :required="shape.required?.includes(key)"
          :open-initially="key === justAdded" :map-entry="!!dictionary"
          @update="setKey(key, $event)" @remove="removeKey(key)" />
        <p v-if="!active.length && !dictionary && !shape.choices.length" class="core-field__hint">{{ text('empty') }}</p>
      </template>
      <template v-else-if="shape.type === 'array' && shape.items">
        <CoreOptionField v-for="(entry, index) in list" :key="index"
          :doc="doc" :config="config" :schema="shape.items" :path="path + '[' + index + ']'" :name="name"
          :value="entry" :depth="depth + 1" :position="index" :first="index === 0" :last="index === list.length - 1"
          :open-initially="index === addedIndex" @update="setIndex(index, $event)"
          @remove="removeIndex(index)" @move="move(index, $event)" />
        <v-btn variant="tonal" color="primary" size="small" class="my-2" prepend-icon="mdi-plus" @click="addIndex">
          {{ text('addItem') }}
        </v-btn>
      </template>
      <v-switch v-else-if="shape.type === 'boolean'" color="primary" :model-value="value === true"
        density="compact" hide-details :label="value === true ? text('on') : text('off')"
        :aria-label="display" @update:model-value="emit('update', !!$event)" />
      <v-select v-else-if="shape.enum" :model-value="value" :items="enumItems" :aria-label="display"
        density="compact" hide-details="auto" @update:model-value="emit('update', $event)" />
      <v-combobox v-else-if="shape['x-tag-reference']" :model-value="value" :items="tags"
        :label="text('reference')" :aria-label="display" density="compact" hide-details="auto"
        @update:model-value="emit('update', $event ?? '')" />
      <v-textarea v-else-if="multiline && (!secret || revealed)" :model-value="value ?? ''"
        :aria-label="display" rows="3" auto-grow hide-details="auto" density="compact"
        @update:model-value="emit('update', $event)" />
      <v-text-field v-else :type="secret && !revealed ? 'password' : numeric ? 'number' : 'text'"
        :model-value="value ?? ''" :aria-label="display" :min="shape.minimum" :max="shape.maximum" :step="shape.type === 'integer' ? 1 : 'any'"
        :hint="constraint" :persistent-hint="!!constraint" :error-messages="problem ? text(problem) : ''"
        :placeholder="example" :autocomplete="secret ? 'new-password' : 'off'" density="compact" hide-details="auto"
        @update:model-value="input" />
      <v-btn v-if="secret && !structured && !shape.enum" size="small" variant="text" class="mt-1"
        @click="revealed = !revealed">{{ text(revealed ? 'hide' : 'reveal') }}</v-btn>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Data from '@/store/modules/data'
import {
  asObject, changeForm, changeVariant, deref, initialValue, isSet, resolve, safeMapKey,
  scalarProblem, secretPath, selectedForm, tagChoices, type Document, type Scalar, type Schema, type Value,
} from './schema'
import { fieldText, shapeLabel } from './helpText'

const props = defineProps<{
  doc: Document, schema: Schema, config: Value, value?: any, path: string, name: string,
  required?: boolean, depth: number, position?: number, first?: boolean, last?: boolean,
  openInitially?: boolean, mapEntry?: boolean,
}>()
const emit = defineEmits<{ update: [value: any], remove: [], move: [delta: number] }>()
const { t, locale } = useI18n()
const text = (key: string) => t('types.coreOptions.' + key)
const selection = ref<string | null>(null)
const mapKey = ref('')
const open = ref(props.depth === 0 || !!props.openInitially)
const justAdded = ref('')
const addedIndex = ref(-1)
const revealed = ref(false)
const store = Data()
const form = computed(() => selectedForm(props.doc, props.schema, props.value))
const shape = computed(() => resolve(props.doc, props.schema, props.value))
const structured = computed(() => ['array', 'object'].includes(shape.value.type ?? ''))
const list = computed<any[]>(() => Array.isArray(props.value) ? props.value : [])
const listItem = computed(() => props.position != null)
const record = computed(() => asObject(props.value))
const fields = computed(() => shape.value.properties ?? {})
const description = (name: string) => fieldText(name, props.path + '.' + name, locale.value)
const field = computed(() => fieldText(props.name, props.path, locale.value))
const hint = computed(() => props.mapEntry ? text('mapValue') : field.value.hint)
const display = computed(() => {
  if (listItem.value) {
    const tag = record.value.tag || record.value.type
    return text('item') + ' ' + ((props.position ?? 0) + 1) + (typeof tag === 'string' && tag ? ' · ' + tag : '')
  }
  return props.mapEntry ? props.name : field.value.label
})
const count = computed(() => shape.value.type === 'array' ? list.value.length : active.value.length)
const numeric = computed(() => shape.value.type === 'integer' || shape.value.type === 'number')
const secret = computed(() => secretPath(props.path))
const multiline = computed(() => typeof props.value === 'string' &&
  (props.value.includes('\n') || /^(?:certificate|key|private_key|static_key|client_certificate|client_key|ech_config|host_key|torrc)$/.test(props.name)))
const tags = computed(() => tagChoices(shape.value['x-tag-reference'], store, props.config))
const enumItems = computed(() => shape.value.enum?.map(value => ({ value, title: value === '' ? text('default') : String(value) })))
const problem = computed(() => scalarProblem(shape.value, props.value))
const example = computed(() => shape.value.pattern?.includes('ns|us') ? '30s' : String(shape.value.examples?.[0] ?? ''))
const constraint = computed(() => {
  const { minimum: min, maximum: max, pattern } = shape.value
  if (pattern?.includes('ns|us')) return text('durationHint')
  return [min == null ? '' : text('min') + ' ' + min, max == null ? '' : text('max') + ' ' + max].filter(Boolean).join(' · ')
})
const manyToOne = computed(() => list.value.length > 1)
const formItems = computed(() => form.value.variants.map((node, index) => ({
  title: text(shapeLabel(node)), value: index,
  props: { disabled: manyToOne.value && node.type !== 'array' },
})))
const dictionary = computed(() => {
  const additional = shape.value.additionalProperties
  return typeof additional === 'object' ? additional : undefined
})
const mapNames = computed(() => shape.value.propertyNames && deref(props.doc, shape.value.propertyNames).enum)
const mapKeyValid = computed(() => {
  const key = mapKey.value?.trim()
  return !!key && safeMapKey(key) && !Object.hasOwn(record.value, key)
})
const visible = computed(() => Object.keys(fields.value).filter(key =>
  fields.value[key].const === undefined && !shape.value.choices.some(choice => choice.key === key)))
const active = computed(() => {
  const keys = visible.value.filter(key => isSet(record.value, key) || shape.value.required?.includes(key))
  if (dictionary.value) keys.push(...Object.keys(record.value).filter(key => !Object.hasOwn(fields.value, key) && safeMapKey(key)))
  return keys
})
const options = computed(() => visible.value.map(key => {
  const { label, hint } = description(key)
  const marked = isSet(record.value, key) ? '✓ ' : ''
  return { title: marked + label + ' · ' + key, value: key, hint }
}))
const childSchema = (key: string): Schema => Object.hasOwn(fields.value, key) ? fields.value[key] : dictionary.value!
const children = new Map<string, { focus: () => void }>()
function setChild(key: string, child: any) {
  if (child) children.set(key, child)
  else children.delete(key)
}
const host = ref<HTMLElement>()
function focus() {
  open.value = true
  void nextTick(() => {
    host.value?.scrollIntoView({ block: 'nearest' })
    host.value?.querySelector<HTMLElement>('input,textarea')?.focus({ preventScroll: true })
  })
}
defineExpose({ focus })
function setKey(key: string, value: any) {
  emit('update', { ...record.value, [key]: value })
}
function removeKey(key: string) {
  const next = { ...record.value }
  delete next[key]
  emit('update', next)
}
async function pick() {
  const key = selection.value
  if (!key || !Object.hasOwn(fields.value, key)) return
  selection.value = null
  if (!isSet(record.value, key)) {
    justAdded.value = key
    setKey(key, initialValue(props.doc, childSchema(key)))
    await nextTick()
  }
  children.get(key)?.focus()
}
function addMapKey() {
  if (!dictionary.value || !mapKeyValid.value) return
  justAdded.value = mapKey.value.trim()
  setKey(justAdded.value, initialValue(props.doc, dictionary.value))
  mapKey.value = ''
}
function setChoice(key: string, selected: Scalar) {
  selection.value = null
  emit('update', changeVariant(props.doc, props.schema, record.value, key, selected))
}
function setForm(index: number) {
  if (manyToOne.value && form.value.variants[index].type !== 'array') return
  open.value = true
  emit('update', changeForm(props.doc, props.schema, props.value, index))
}
function setIndex(index: number, value: any) {
  const next = [...list.value]
  next[index] = value
  emit('update', next)
}
function addIndex() {
  addedIndex.value = list.value.length
  emit('update', [...list.value, initialValue(props.doc, shape.value.items!)])
}
function removeIndex(index: number) {
  emit('update', list.value.filter((_, i) => i !== index))
}
function move(index: number, delta: number) {
  const next = [...list.value]
  const to = index + delta
  if (to < 0 || to >= next.length) return
  next.splice(to, 0, ...next.splice(index, 1))
  emit('update', next)
}
function input(value: string | number | null) {
  if (!numeric.value) emit('update', value ?? '')
  else {
    const n = Number(value)
    emit('update', value === '' || value == null || !Number.isFinite(n) ||
      (shape.value.type === 'integer' && !Number.isSafeInteger(n)) ? String(value ?? '') : n)
  }
}
watch(() => props.path, () => { revealed.value = false })
</script>

<style scoped>
.core-field { min-width: 0; overflow-wrap: anywhere; }
.core-field--nested {
  margin-block: 12px;
  padding: 12px;
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  border-radius: 8px;
}
.core-field__header, .core-field__toggle, .core-field__actions, .core-field__add {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.core-field__header { flex-wrap: wrap; }
.core-field__toggle { text-align: start; color: rgb(var(--v-theme-primary)); }
.core-field__actions { margin-inline-start: auto; gap: 2px; }
.core-field__hint {
  margin: 5px 0 10px;
  color: rgba(var(--v-theme-on-surface), var(--v-medium-emphasis-opacity));
  font-size: 0.875rem;
  line-height: 1.45;
}
.core-field__add { margin-top: 10px; }
.core-field__add :deep(.v-input) { flex: 1; min-width: 0; }
.core-field code { font-size: .76rem; opacity: .72; }
@media (max-width: 560px) {
  .core-field--nested { padding: 10px 0 10px 7px; border-width: 0 0 0 2px; border-radius: 0; }
  .core-field__add { flex-wrap: wrap; }
  .core-field__add :deep(.v-input) { flex-basis: 100%; }
}
</style>
