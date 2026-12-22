<template>
  <v-dialog v-model="open" max-width="720" scrollable :aria-label="$t('setting.find')" @after-leave="navigate">
    <template #activator="{ props }">
      <v-btn v-bind="props" icon="lucide:search" variant="text" class="mx-1"
        :aria-label="$t('setting.find')" :title="$t('setting.find')" />
    </template>
    <v-card>
      <div class="d-flex align-center px-4 pt-3">
        <h2 class="guide-title flex-grow-1">{{ $t('setting.find') }}</h2>
        <v-btn icon="lucide:x" variant="text" :aria-label="$t('actions.close')" @click="open = false" />
      </div>
      <div class="px-4 py-3">
        <v-text-field v-model="query" autofocus clearable hide-details prepend-inner-icon="lucide:search"
          :label="$t('setting.findLabel')" :placeholder="$t('setting.findPlaceholder')"
          @keydown.enter.prevent="selectFirst" />
        <p v-if="dirty" class="text-caption text-medium-emphasis mt-2">{{ $t('setting.findUnsaved') }}</p>
      </div>
      <v-divider />
      <v-card-text ref="resultList" class="pa-0">
        <div v-if="!results.length" class="pa-5 text-body-2" role="status">{{ $t('setting.findEmpty') }}</div>
        <button v-for="item in results" :key="item.key" type="button" class="guide-result"
          :disabled="blocked(item)" @click="choose(item)">
          <span class="text-caption text-primary">{{ item.section }}</span>
          <strong>{{ item.title }}</strong>
          <span class="text-body-2 text-medium-emphasis">{{ item.description }}</span>
        </button>
      </v-card-text>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { guideMatches, panelSections, type GuideEntry } from '@/views/settingsGuide'

const props = defineProps<{ dirty: boolean }>()
const emit = defineEmits<{ select: [entry: GuideEntry] }>()
const { t } = useI18n()
const query = ref<string | null>('')
const open = ref(false)
const resultList = ref<{ $el: HTMLElement } | null>(null)
const results = computed(() => open.value ? guideMatches(query.value ?? '', t) : [])
const blocked = (entry: GuideEntry) => props.dirty && !panelSections.some(section => section.value === entry.target)
let pending: GuideEntry | undefined
watch(open, visible => { if (visible) query.value = '' })
watch(query, () => {
  if (resultList.value) resultList.value.$el.scrollTop = 0
})

const choose = (entry: GuideEntry) => {
  if (blocked(entry)) return
  pending = entry
  open.value = false
}
const selectFirst = () => {
  if (query.value?.trim() && results.value.length) choose(results.value[0])
}
const navigate = () => {
  if (pending && !blocked(pending)) emit('select', pending)
  pending = undefined
}
</script>

<style scoped>
.guide-title {
  font-size: 1.1rem;
  font-weight: 600;
  line-height: 1.3;
  margin: 0;
}
.guide-result {
  appearance: none;
  background: transparent;
  color: inherit;
  font-family: inherit;
  border: 0;
  border-radius: 0;
  cursor: pointer;
  display: grid;
  gap: 0.25rem;
  width: 100%;
  text-align: start;
  padding: 0.875rem 1.25rem;
  border-block-end: 1px solid rgba(var(--v-theme-on-surface), 0.12);
  overflow-wrap: anywhere;
  line-height: 1.45;
  font-size: 0.95rem;
}
.guide-result:not(:disabled):is(:hover, :focus-visible) {
  background: rgba(var(--v-theme-primary), 0.08);
}
.guide-result:focus-visible {
  outline: 2px solid rgb(var(--v-theme-primary));
  outline-offset: -2px;
}
.guide-result:disabled {
  cursor: not-allowed;
  opacity: 0.65;
}
</style>
