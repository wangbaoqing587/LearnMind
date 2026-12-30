<script setup lang="ts">
import { nextTick, ref, watchEffect } from 'vue'
import { EllipsisIcon, DeleteIcon, EditIcon, BrowseIcon, TaskIcon } from '../icons'
defineProps<{ name: string; documentReady?: boolean; library?: boolean }>()
const emit = defineEmits(['edit', 'remove', 'preview', 'practice'])
const root = ref<HTMLElement>()
const trigger = ref<HTMLButtonElement>()
const open = ref(false)
const below = ref(false)
defineExpose({ focus: () => trigger.value?.focus({ preventScroll: true }) })
function close() {
  open.value = false
  trigger.value?.focus({ preventScroll: true })
}
function show() {
  const rect = trigger.value!.getBoundingClientRect()
  below.value = rect.top < 190 && window.innerHeight - rect.bottom > rect.top
  open.value = true
}
function toggle(event: MouseEvent) {
  if (open.value) return close()
  show()
  if (!event.detail) focusItem('Home')
}
async function focusItem(key: string) {
  await nextTick()
  const items = Array.from(root.value!.querySelectorAll<HTMLButtonElement>('[role=menuitem]'))
  const current = items.indexOf(document.activeElement as HTMLButtonElement)
  const n = items.length
  const index =
    key === 'Home'
      ? 0
      : key === 'End'
        ? n - 1
        : key === 'ArrowUp'
          ? current <= 0
            ? n - 1
            : current - 1
          : (current + 1) % n
  items[index]?.focus()
}
function keys(event: KeyboardEvent) {
  if (event.key === 'Escape') return close()
  if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) return
  event.preventDefault()
  if (!open.value) show()
  focusItem(event.key)
}
watchEffect((cleanup) => {
  if (!open.value) return
  function outside(e: Event) {
    if (!root.value?.contains(e.target as Node)) open.value = false
  }
  document.addEventListener('pointerdown', outside, true)
  document.addEventListener('focusin', outside, true)
  document.addEventListener('keydown', escape)
  function escape(e: KeyboardEvent) {
    if (e.key === 'Escape' && !root.value?.contains(e.target as Node)) close()
  }
  cleanup(() => {
    document.removeEventListener('pointerdown', outside, true)
    document.removeEventListener('focusin', outside, true)
    document.removeEventListener('keydown', escape)
  })
})
</script>
<template>
  <div class="actions" ref="root" @keydown="keys">
    <button
      type="button"
      class="more"
      ref="trigger"
      :aria-label="'更多操作 ' + name"
      aria-haspopup="menu"
      :aria-expanded="open"
      @click="toggle"
    >
      <EllipsisIcon />
    </button>
    <div v-if="open" role="menu" :aria-label="name + ' 操作'" class="panel" :class="{ below }" @click="close">
      <slot :close="close"
        ><template v-if="documentReady">
          <button role="menuitem" @click="emit('preview')"><BrowseIcon />预览</button>
          <button role="menuitem" @click="emit('practice')"><TaskIcon />练习</button>
        </template>
        <button role="menuitem" @click="emit('edit')">
          <EditIcon />{{ library ? '编辑资料库' : '编辑' }}
        </button>
        <button role="menuitem" class="delete" @click="emit('remove')">
          <DeleteIcon />{{ library ? '删除库' : '删除' }}
        </button></slot
      >
    </div>
  </div>
</template>
<style scoped>
.actions {
  position: relative;
  display: flex;
}
.panel.below {
  bottom: auto;
  top: calc(100% + 4px);
}
.more,
.panel :deep(button) {
  border: 0;
  background: transparent;
  border-radius: var(--lm-radius-menu-item);
}
.more {
  width: 32px;
  min-height: 32px;
  padding: 0;
  color: var(--muted);
}
.more[aria-expanded='true'] {
  color: var(--brand);
  background: var(--wash);
}
.panel {
  position: absolute;
  right: 0;
  bottom: calc(100% + 4px);
  z-index: 2;
  background: white;
  border: 1px solid var(--line);
  padding: 5px;
  border-radius: 12px;
  box-shadow: var(--popup-shadow);
}
.panel :deep(button) {
  width: 100%;
  justify-content: flex-start;
  gap: 10px;
  padding: 0 12px;
}
.panel button.delete {
  color: #bc243d;
}
.panel button.delete:hover {
  background: #fff1f2;
}
</style>
