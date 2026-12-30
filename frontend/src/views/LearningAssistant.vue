<script setup lang="ts">
import Assistant from '../components/Assistant.vue'
</script>
<template>
  <section class="assistant-page">
    <Assistant />
  </section>
</template>
<style scoped>
.assistant-page {
  display: flex;
  min-height: 440px;
  height: calc(100dvh - 2 * var(--lm-page-padding));
}
@media (max-width: 650px) {
  .assistant-page {
    height: calc(100dvh - 88px);
  }
}
</style>
