<template>
  <SettingInfo v-if="text" :text="text" />
</template>

<script lang="ts">
import { fieldText } from './coreOptions/helpText'
import SettingInfo from '@/components/SettingInfo.vue'

export default {
  props: {
    fieldHints: { type: Object, default: () => ({}) },
    field: { type: String, required: true },
  },
  computed: {
    text(): string {
      const hintKey = (this.$props.fieldHints as Record<string, string>)[this.$props.field]
      if (hintKey) {
        const translated = this.$t(hintKey)
        if (translated && translated !== hintKey) return translated
      }
      return fieldText(this.field, this.field, this.$i18n?.locale ?? 'en').hint
    },
  },
  components: { SettingInfo },
}
</script>
