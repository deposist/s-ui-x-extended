<template>
  <v-sheet class="release-notes" rounded>
    <div class="release-notes__header">
      <strong>{{ $t('update.releaseNotes') }}</strong>
      <v-btn-toggle
        v-if="languages"
        v-model="language"
        density="compact"
        variant="outlined"
        color="primary"
        divided
        mandatory
      >
        <v-btn value="ru" lang="ru" aria-label="Русский" size="small">RU</v-btn>
        <v-btn value="en" lang="en" aria-label="English" size="small">EN</v-btn>
      </v-btn-toggle>
    </div>
    <div
      :key="language"
      class="release-notes__body"
      role="region"
      :aria-label="$t('update.releaseNotes')"
      :lang="languages ? language : undefined"
      tabindex="0"
    >
      <template v-for="(block, index) in visibleBlocks" :key="index">
        <component
          :is="`h${Math.min(Math.max(block.level + 2, 4), 6)}`"
          v-if="block.type === 'heading'"
          class="release-notes__heading"
        >
          <ReleaseNoteText :parts="block.inline" />
        </component>
        <p v-else-if="block.type === 'paragraph'">
          <ReleaseNoteText :parts="block.inline" />
        </p>
        <component :is="block.ordered ? 'ol' : 'ul'" v-else-if="block.type === 'list'">
          <li v-for="(item, itemIndex) in block.items" :key="itemIndex">
            <ReleaseNoteText :parts="item" />
          </li>
        </component>
        <pre v-else-if="block.type === 'code'"><code>{{ block.text }}</code></pre>
        <v-divider v-else-if="block.type === 'rule'" class="my-3" />
      </template>
    </div>
  </v-sheet>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import { parseMarkdownBlocks } from '@/plugins/markdown'
import ReleaseNoteText from './ReleaseNoteText.vue'

const props = defineProps<{ notes: string }>()
const { locale } = useI18n()
const language = ref<'ru' | 'en'>(locale.value.startsWith('ru') ? 'ru' : 'en')
const blocks = computed(() => parseMarkdownBlocks(props.notes))

// Only split releases with exactly two language sections. Preserve older
// single-language notes, shared links and code samples verbatim.
const languages = computed(() => {
  const headings = blocks.value.flatMap((block, index) =>
    block.type === 'heading' && block.level === 2
      ? [{ index, title: block.inline.map(part => part.text).join('') }]
      : [])
  if (headings.length !== 2) return null
  const [first, second] = headings
  if (![first.title, second.title].includes('Русский') || ![first.title, second.title].includes('English')) return null
  const shared = blocks.value.slice(0, first.index)
  const a = [...shared, ...blocks.value.slice(first.index + 1, second.index)]
  const b = [...shared, ...blocks.value.slice(second.index + 1)]
  return first.title === 'Русский' ? { ru: a, en: b } : { ru: b, en: a }
})
const visibleBlocks = computed(() => languages.value?.[language.value] ?? blocks.value)
</script>

<style scoped>
.release-notes {
  background: rgba(var(--v-theme-surface-variant), 0.18);
  padding: 12px;
  min-width: 0;
}

.release-notes__header {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
  font-size: 0.88rem;
}

.release-notes__body {
  max-height: min(50vh, 440px);
  overflow: auto;
  overflow-wrap: anywhere;
  font-size: 0.88rem;
  line-height: 1.5;
  padding-inline-end: 6px;
}

.release-notes__heading {
  font-size: 0.96rem;
  font-weight: 650;
  margin: 12px 0 4px;
}

.release-notes__body > :first-child {
  margin-top: 0;
}

p, ul, ol, pre {
  margin: 0 0 8px;
}

ul, ol {
  padding-inline-start: 20px;
}

li + li {
  margin-top: 4px;
}

pre {
  background: rgba(var(--v-theme-on-surface), 0.08);
  border-radius: 6px;
  overflow: auto;
  padding: 8px;
}

.release-notes__body :deep(code) {
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
  font-size: 0.9em;
}
</style>
