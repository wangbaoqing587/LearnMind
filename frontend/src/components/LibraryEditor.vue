<script setup lang="ts">
import { ref } from 'vue'
import type { Library } from '../api/types'
import { useWorkspace } from '../workspace'
import Dialog from './Dialog.vue'
const props = defineProps<{ library?: Library }>()
const emit = defineEmits<{ close: []; saved: [] }>()
const s = useWorkspace()
const name = ref(props.library?.Name || '')
const description = ref(props.library?.Description || '')
function save() {
  if (!name.value.trim()) return
  s.run(async () => {
    await s.update('libraries', {
      ID: props.library?.ID,
      Name: name.value.trim(),
      Description: description.value.trim(),
    })
    emit('saved')
  })
}
</script>
<template>
  <Dialog :title="library ? '编辑资料库' : '创建资料库'" @close="emit('close')">
    <form @submit.prevent="save">
      <label
        >资料库名称<input required autofocus v-model="name" placeholder="例如：概率论与数理统计"
      /></label>
      <label
        >资料库描述（选填）<textarea
          maxlength="300"
          rows="3"
          v-model="description"
          placeholder="简要说明收录的教材或学习主题"
        />
      </label>
      <div class="row actions">
        <button type="button" @click="emit('close')">取消</button>
        <button class="primary" :disabled="!name.trim() || !!s.busy">确认</button>
      </div>
    </form>
  </Dialog>
</template>
<style scoped>
.actions {
  justify-content: flex-end;
  margin-top: 20px;
}
</style>
