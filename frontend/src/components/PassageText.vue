<script setup lang="ts">
import { computed } from 'vue'
import { findInText } from '../utils/sourceLocator'
const props = defineProps<{ text: string; quote?: string }>()
const match = computed(() => (props.quote ? findInText(props.text, props.quote) : null))
</script>
<template>
  <template v-if="match"
    >{{ text.slice(0, match.start) }}<mark>{{ text.slice(match.start, match.end) }}</mark
    >{{ text.slice(match.end) }}</template
  ><template v-else>{{ text.replace(/^#{1,6} /, '') }}</template>
</template>
