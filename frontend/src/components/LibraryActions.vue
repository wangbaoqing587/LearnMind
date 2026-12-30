<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import MoreActions from './MoreActions.vue'
import type { Library } from '../api/types'
import { useWorkspace } from '../workspace'
import { removalImpact } from '../utils/removalImpact'
import Dialog from './Dialog.vue'
import LibraryEditor from './LibraryEditor.vue'

const props = defineProps<{ library: Library }>()
const s = useWorkspace()
const mode = ref<'edit' | 'delete'>()
const menu = ref<InstanceType<typeof MoreActions>>()
const impact = computed(() => {
  const w = s.w!
  const ids = w.Documents.filter((d) => d.LibraryID === props.library.ID).map((d) => d.ID)
  return { count: ids.length, ...removalImpact(w, ids) }
})

function close() {
  mode.value = undefined
  nextTick(() => menu.value?.focus())
}
function deleteLibrary() {
  if (s.busy) return
  s.run(async () => {
    await s.update('documents/remove', { ID: props.library.ID, Library: true })
    mode.value = undefined
  })
}
</script>
<template>
  <MoreActions
    class="tile-actions"
    ref="menu"
    library
    :name="library.Name"
    @edit="mode = 'edit'"
    @remove="mode = 'delete'"
  />
  <LibraryEditor v-if="mode === 'edit'" :library="library" @close="close" @saved="close" />
  <Dialog
    v-if="mode === 'delete'"
    title="删除资料库？"
    aria-label="删除资料库"
    aria-describedby="delete-warning"
    @close="close"
  >
    <div id="delete-warning">
      <p class="warning">
        将永久删除「<strong>{{ library.Name }}</strong
        >」及库内所有文档。此操作无法撤销。
      </p>
      <div class="counts">
        <span
          ><b>{{ impact.count }}</b
          >文档</span
        >
        <span
          ><b>{{ impact.tasks.length }}</b
          >关联任务</span
        >
        <span
          ><b>{{ impact.refs.length }}</b
          >关联对话</span
        >
      </div>
      <p v-if="impact.courses.length" class="courses">
        关联课程：{{ impact.courses.map((c) => c.Title).join('、') }}
      </p>
      <p class="note">相关引用将失效，关联对话内容会被清除，测验成绩保留。</p>
    </div>
    <div class="row buttons">
      <button autofocus @click="close">取消</button
      ><button class="confirm" :disabled="!!s.busy" @click="deleteLibrary">确认删除</button>
    </div>
  </Dialog>
</template>
<style scoped>
.tile-actions.tile-actions {
  position: absolute;
  right: 13px;
  bottom: 13px;
}
.warning,
.courses,
.note {
  font-size: 14px;
  line-height: 1.65;
  overflow-wrap: anywhere;
  margin: 0;
}
.warning {
  color: var(--ink);
}
.counts {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  padding: 14px 0;
  margin: 16px 0;
  background: #f6f7fb;
  border-radius: 12px;
  color: var(--muted);
  font-size: 13px;
  text-align: center;
}
.counts span + span {
  border-left: 1px solid var(--line);
}
.counts b {
  display: block;
  font-size: 20px;
  color: var(--ink);
  margin-bottom: 3px;
}
.courses {
  max-height: 6em;
  overflow: auto;
  margin-bottom: 8px;
}
.buttons {
  justify-content: flex-end;
  margin-top: 24px;
}
.confirm {
  background: #c32942;
  border-color: transparent;
  color: white;
}
.confirm:enabled:hover {
  background: #a71f35;
  border-color: transparent;
  color: white;
}
</style>
