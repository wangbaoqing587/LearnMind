<script setup lang="ts">
const props = defineProps<{ side: 'left' | 'right'; min: number; max: number }>()
const width = defineModel<number>({ required: true })
let start = 0,
  initial = 0
function resize(delta: number) {
  const value = initial + (props.side === 'left' ? delta : -delta)
  width.value = Math.min(props.max, Math.max(props.min, value))
}
function begin(e: PointerEvent) {
  if (e.button !== 0) return
  start = e.clientX
  initial = width.value
  ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
}
function move(e: PointerEvent) {
  if ((e.currentTarget as HTMLElement).hasPointerCapture(e.pointerId)) resize(e.clientX - start)
}
function step(px: number) {
  initial = width.value
  resize(px)
}
</script>
<template>
  <div
    class="divider"
    role="separator"
    tabindex="0"
    aria-orientation="vertical"
    :aria-label="side === 'left' ? '调整目录宽度' : '调整助手宽度'"
    :aria-valuenow="width"
    :aria-valuemin="min"
    :aria-valuemax="max"
    @pointerdown.prevent="begin"
    @pointermove="move"
    @keydown.left.prevent="step(-12)"
    @keydown.right.prevent="step(12)"
  />
</template>
<style scoped>
.divider {
  flex: 0 0 9px;
  margin: 0 -4px;
  cursor: col-resize;
  touch-action: none;
  position: relative;
  z-index: 2;
}
.divider::before {
  content: '';
  position: absolute;
  inset: 0 4px;
  background: var(--line);
}
.divider:is(:hover, :focus-visible, :active)::before {
  inset-inline: 3px;
  background: var(--brand);
}
@media (max-width: 850px) {
  .divider {
    display: none;
  }
}
</style>
