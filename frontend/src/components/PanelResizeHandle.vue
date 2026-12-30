<template>
  <div
    class="panel-resize-handle"
    :class="[`panel-resize-handle--${edge}`, { 'is-dragging': dragging }]"
    role="separator"
    aria-orientation="vertical"
    :aria-label="label"
    tabindex="0"
    :aria-valuenow="value"
    :aria-valuemin="min"
    :aria-valuemax="max"
    @pointerdown="start"
    @pointermove="move"
    @pointerup="finish"
    @pointercancel="finish"
    @lostpointercapture="finish"
    @keydown="onKeydown"
  >
    <span class="panel-resize-handle__grip" aria-hidden="true" />
  </div>
</template>

<script setup lang="ts">
// Adapted from the upstream project frontend/src/components/PanelResizeHandle.vue (MIT). See licenses/ThirdPartyNotices.txt.

import { onBeforeUnmount, ref } from 'vue'

const props = defineProps<{
  edge: 'left' | 'right'
  label: string
  value: number
  min: number
  max: number
}>()
const emit = defineEmits<{ start: []; resize: [delta: number, arrowKey: boolean]; end: [] }>()
const dragging = ref(false)
let drag: {
  element: HTMLElement
  pointerId: number
  x: number
  scale: number
  cursor: string
  userSelect: string
} | null = null

function start(event: PointerEvent) {
  if (!event.isPrimary || event.button !== 0 || drag) return
  event.preventDefault()
  const element = event.currentTarget as HTMLElement
  element.setPointerCapture(event.pointerId)
  drag = {
    element,
    pointerId: event.pointerId,
    x: event.clientX,
    // Convert visual pointer coordinates to CSS pixels if the panel is zoomed.
    scale: element.getBoundingClientRect().width / element.offsetWidth || 1,
    cursor: document.body.style.cursor,
    userSelect: document.body.style.userSelect,
  }
  document.body.style.cursor = 'col-resize'
  document.body.style.userSelect = 'none'
  dragging.value = true
  window.addEventListener('blur', endOnWindowChange)
  window.addEventListener('resize', endOnWindowChange)
  emit('start')
}

function endOnWindowChange() {
  finish()
}

function move(event: PointerEvent) {
  if (!drag || event.pointerId !== drag.pointerId) return
  emit('resize', (event.clientX - drag.x) / drag.scale, false)
}

function finish(event?: PointerEvent) {
  if (!drag || (event && event.pointerId !== drag.pointerId)) return
  const previous = drag
  drag = null
  window.removeEventListener('blur', endOnWindowChange)
  window.removeEventListener('resize', endOnWindowChange)
  if (previous.element.hasPointerCapture(previous.pointerId))
    previous.element.releasePointerCapture(previous.pointerId)
  document.body.style.cursor = previous.cursor
  document.body.style.userSelect = previous.userSelect
  dragging.value = false
  emit('end')
}

function onKeydown(event: KeyboardEvent) {
  if (drag || !['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(event.key)) return
  event.preventDefault()
  emit('start')
  if (event.key === 'Home') emit('resize', props.min - props.value, false)
  else if (event.key === 'End') emit('resize', props.max - props.value, false)
  else emit('resize', event.key === 'ArrowRight' ? 20 : -20, true)
  emit('end')
}

onBeforeUnmount(() => finish())
</script>

<style scoped>
.panel-resize-handle {
  position: absolute;
  inset-block: 0;
  width: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: col-resize;
  touch-action: none;
  outline: none;
  z-index: 2;
}
.panel-resize-handle--right {
  right: -5px;
}
.panel-resize-handle--left {
  left: -5px;
}
.panel-resize-handle::before {
  content: '';
  position: absolute;
  width: 2px;
  inset-block: 0;
  background: var(--control-hover);
  opacity: 0;
  transition: opacity 0.14s;
}
.panel-resize-handle__grip {
  width: 4px;
  height: 48px;
  border-radius: 4px;
  background: var(--brand);
  opacity: 0;
  transition: opacity 0.14s;
  pointer-events: none;
}
.panel-resize-handle:is(:hover, :focus-visible, .is-dragging)::before,
.panel-resize-handle:is(:hover, :focus-visible, .is-dragging) .panel-resize-handle__grip {
  opacity: 1;
}
.panel-resize-handle.is-dragging::before {
  background: var(--brand);
}
@media (pointer: coarse) {
  .panel-resize-handle {
    width: 16px;
  }
  .panel-resize-handle--right {
    right: -8px;
  }
  .panel-resize-handle--left {
    left: -8px;
  }
}
</style>
