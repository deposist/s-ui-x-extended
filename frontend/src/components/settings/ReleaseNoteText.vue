<template>
  <template v-for="(part, index) in parts" :key="index">
    <code v-if="part.type === 'code'">{{ part.text }}</code>
    <strong v-else-if="part.type === 'strong'">{{ part.text }}</strong>
    <a v-else-if="part.type === 'link'" :href="part.href" target="_blank" rel="noopener noreferrer">{{ part.text }}</a>
    <span v-else>{{ part.text }}</span>
  </template>
</template>

<script setup lang="ts">
import type { MarkdownInline } from '@/plugins/markdown'

defineProps<{ parts: MarkdownInline[] }>()
</script>

<style scoped>
a {
  color: rgb(var(--v-theme-primary));
  text-underline-offset: 0.15em;
}
</style>
