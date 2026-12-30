<script setup lang="ts" generic="T extends string | number">
// Single-select version of the anchored list and keyboard interaction in
// upstream KnowledgeBaseSelector.vue (MIT). Keep focus on the trigger.
import { computed, nextTick, ref, shallowRef, useId, watch, type CSSProperties } from 'vue'
import { CheckIcon, ChevronDownIcon } from '../icons'

defineOptions({ inheritAttrs: false })
const props = defineProps<{
  label: string
  options: { value: T; label: string }[]
  disabled?: boolean
  required?: boolean
  placeholder?: string
}>()
const value = defineModel<T>()
const emit = defineEmits<{ change: [value: T] }>()
const id = useId()
const trigger = ref<HTMLButtonElement>()
const panel = ref<HTMLElement>()
const host = shallowRef<HTMLElement>()
const position = ref<CSSProperties>()
const selected = computed(() => props.options.findIndex((o) => o.value === (value.value ?? '')))
const display = computed(() => {
  if (props.placeholder && value.value === '') return props.placeholder
  return props.options[selected.value]?.label || '请选择'
})
const disabled = computed(() => props.disabled || !props.options.length)
const active = ref(-1)
let prefix = ''
let typedAt = 0

function place() {
  if (!panel.value || !trigger.value) return
  const box = trigger.value.getBoundingClientRect()
  const width = document.documentElement.clientWidth
  const height = window.innerHeight
  const margin = 10,
    gap = 6
  const below = height - box.bottom - gap - margin
  const above = box.top - gap - margin
  const up = below < Math.min(panel.value.scrollHeight + 2, 320) && above > below
  const menuWidth = Math.min(width - 2 * margin, Math.max(box.width, panel.value.offsetWidth))
  position.value = {
    left: Math.max(margin, Math.min(box.left, width - margin - menuWidth)) + 'px',
    width: menuWidth + 'px',
    maxWidth: 'none',
    maxHeight: Math.max(0, Math.min(320, up ? above : below)) + 'px',
    ...(up ? { bottom: height - box.top + gap + 'px' } : { top: box.bottom + gap + 'px' }),
  }
}
function highlight(index: number) {
  active.value = index
  // Scroll only the list. Scrolling an ancestor would move the trigger or dismiss a dialog menu.
  nextTick(() => {
    const list = panel.value
    const item = list?.children[index] as HTMLElement | undefined
    if (!list || !item) return
    if (item.offsetTop < list.scrollTop) list.scrollTop = item.offsetTop
    else if (item.offsetTop + item.offsetHeight > list.scrollTop + list.clientHeight)
      list.scrollTop = item.offsetTop + item.offsetHeight - list.clientHeight
  })
}
function show() {
  if (host.value || !trigger.value || disabled.value) return
  trigger.value.focus({ preventScroll: true })
  // A native modal makes the rest of the document inert, including body portals.
  host.value = trigger.value.closest('dialog') || document.body
  position.value = undefined
  active.value = Math.max(0, selected.value)
  nextTick(() => {
    place()
    highlight(active.value)
  })
}
function close() {
  host.value = undefined
  prefix = ''
}
function choose(index: number) {
  const option = props.options[index]
  if (option && !disabled.value && option.value !== value.value) {
    value.value = option.value
    emit('change', option.value)
  }
  close()
  trigger.value?.focus({ preventScroll: true })
}
function keyboard(event: KeyboardEvent) {
  if (event.isComposing || event.ctrlKey || event.metaKey || disabled.value) return
  const key = event.key
  if (key === 'Tab') return close()
  if (key === 'Escape' && host.value) {
    event.stopPropagation()
    close()
  } else if (key === 'Enter' || key === ' ') {
    if (host.value) choose(active.value)
    else show()
  } else if (key === 'ArrowDown' || key === 'ArrowUp') {
    if (host.value) {
      const count = props.options.length
      highlight((active.value + (key === 'ArrowDown' ? 1 : -1) + count) % count)
    } else show()
  } else if (key === 'Home' || key === 'End') {
    show()
    highlight(key === 'Home' ? 0 : props.options.length - 1)
  } else if (key.length === 1 && !event.altKey) {
    show()
    const now = performance.now()
    prefix = (now - typedAt < 650 ? prefix : '') + key.toLowerCase()
    typedAt = now
    const index = props.options.findIndex((o) => o.label.toLowerCase().startsWith(prefix))
    if (index !== -1) highlight(index)
  } else return
  event.preventDefault()
}
function outside(event: Event) {
  const target = event.target as Node
  if (!trigger.value?.contains(target) && !panel.value?.contains(target)) close()
}
watch([disabled, selected, () => props.options.length], () => {
  if (disabled.value) close()
  else if (host.value) highlight(Math.max(0, selected.value))
})
watch(host, (container, _, cleanup) => {
  if (!container) return
  document.addEventListener('pointerdown', outside, true)
  document.addEventListener('focusin', outside, true)
  document.addEventListener('scroll', outside, true)
  window.addEventListener('resize', close)
  window.addEventListener('blur', close)
  cleanup(() => {
    document.removeEventListener('pointerdown', outside, true)
    document.removeEventListener('focusin', outside, true)
    document.removeEventListener('scroll', outside, true)
    window.removeEventListener('resize', close)
    window.removeEventListener('blur', close)
  })
})
</script>
<template>
  <button
    v-bind="$attrs"
    type="button"
    class="select-trigger"
    ref="trigger"
    role="combobox"
    aria-haspopup="listbox"
    :aria-label="label"
    :aria-expanded="!!host"
    :aria-controls="host ? id : undefined"
    :aria-activedescendant="host && options[active] ? id + '-' + active : undefined"
    :aria-required="required || undefined"
    :disabled="disabled"
    :title="display"
    @click="host ? close() : show()"
    @keydown="keyboard"
  >
    <slot />
    <span class="select-text">{{ display }}</span>
    <ChevronDownIcon class="select-arrow" aria-hidden="true" />
  </button>
  <Teleport v-if="host" :to="host">
    <div
      ref="panel"
      class="select-panel select-list"
      role="listbox"
      :id="id"
      :aria-label="label"
      :style="position || { visibility: 'hidden' }"
      @mousedown.prevent
    >
      <div
        v-for="(option, i) in options"
        :id="id + '-' + i"
        :key="option.value"
        role="option"
        class="select-option"
        :class="{ highlight: active === i }"
        :aria-selected="i === selected"
        @pointermove="active = i"
        @click="choose(i)"
      >
        <span>{{ option.label }}</span>
        <CheckIcon v-if="i === selected" class="select-check" aria-hidden="true" />
      </div>
    </div>
  </Teleport>
</template>
<style scoped>
.select-text {
  overflow: hidden;
  text-overflow: ellipsis;
}
.select-list {
  position: fixed;
  z-index: 1250;
  padding: 5px;
  width: max-content;
  min-width: min(160px, calc(100vw - 20px));
  max-width: min(380px, calc(100vw - 20px));
  overflow: auto;
  overscroll-behavior: contain;
}
.select-option {
  min-height: 38px;
  padding: 8px 34px 8px 11px;
  position: relative;
  overflow-wrap: anywhere;
}
.select-check {
  position: absolute;
  right: 10px;
}
</style>
