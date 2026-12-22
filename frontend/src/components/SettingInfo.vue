<template>
  <v-tooltip :text="text" location="top" max-width="340" open-on-click open-on-focus open-on-hover>
    <template #activator="{ props }">
      <button v-bind="props" type="button" class="setting-info-icon" :aria-label="text" @mousedown.prevent @click.stop>
        <v-icon :size="size" icon="mdi-information-outline" aria-hidden="true" />
      </button>
    </template>
  </v-tooltip>
</template>

<script lang="ts" setup>
withDefaults(defineProps<{ text: string; size?: string | number }>(), {
  size: 'small',
})
</script>

<style scoped>
.setting-info-icon {
  display: inline-grid;
  place-items: center;
  min-width: 1.5rem;
  min-height: 1.5rem;
  appearance: none;
  background: transparent;
  border: 0;
  color: inherit;
  padding: 0;
  line-height: 1;
  border-radius: 50%;
  opacity: 0.72;
  cursor: help;
}
.setting-info-icon:hover,
.setting-info-icon:focus-visible {
  opacity: 1;
}
.setting-info-icon:focus-visible {
  outline: 2px solid rgb(var(--v-theme-primary));
  outline-offset: 2px;
}
</style>
