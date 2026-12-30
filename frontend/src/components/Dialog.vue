<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useWorkspace } from '../workspace'
const s = useWorkspace()
import { CloseIcon } from '../icons'
defineProps<{ title: string; wide?: boolean }>()
defineEmits(['close'])
const el = ref<HTMLDialogElement>()
onMounted(() => el.value?.showModal())
</script>
<template>
  <dialog ref="el" @cancel.prevent="$emit('close')" :class="{ wide }">
    <div class="spread">
      <h2>{{ title }}</h2>
      <button type="button" aria-label="关闭" class="plain" @click="$emit('close')"><CloseIcon /></button>
    </div>
    <slot />
    <div v-if="s.busy" class="pending">
      <div><i></i>{{ s.busy }}</div>
    </div>
    <div v-if="s.notice" class="toast" :class="{ bad: s.bad }" @click="s.notice = ''">{{ s.notice }}</div>
  </dialog>
</template>
