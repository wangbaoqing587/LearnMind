<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref } from 'vue'
import {
  AddIcon,
  MinusIcon,
  ChevronLeftIcon,
  ChevronDownIcon,
  ChatIcon,
  BookOpenIcon,
  FileIcon,
  BookmarkIcon,
  EditIcon,
  FocusIcon,
  FullscreenIcon,
} from '../icons'
import { useWorkspace } from '../workspace'
const s = useWorkspace()
defineProps<{ chapter: string; status: string }>()
const emit = defineEmits(['home', 'source', 'add', 'view'])
const left = defineModel<boolean>('left', { required: true })
const right = defineModel<boolean>('right', { required: true })
const size = defineModel<number>('size', { required: true })
const popup = ref<'size' | 'more'>()
const kinds = ['书签', '笔记'] as const
type Kind = (typeof kinds)[number]
const menu = ref<Kind>()
function openMenu(kind: Kind, keyboard: boolean) {
  if (popup.value === 'size') popup.value = undefined
  menu.value = kind
  if (keyboard)
    nextTick(() => controls.value?.querySelector<HTMLButtonElement>('.mark-options button')?.focus())
}
function choose(action: 'add' | 'view', kind: Kind) {
  close()
  emit(action, kind)
}
function cycle() {
  const buttons = controls.value?.querySelectorAll<HTMLButtonElement>('.mark-options button')
  if (buttons)
    Array.from(buttons)
      .find((button) => button !== document.activeElement)
      ?.focus()
}
const controls = ref<HTMLElement>()
const canFullscreen = document.fullscreenEnabled
function fullscreen() {
  if (document.fullscreenElement) document.exitFullscreen().catch(s.error)
  else document.documentElement.requestFullscreen?.().catch(s.error)
}
function dismiss(e: Event) {
  const target = e.target as Element
  if (!target.closest('.mark-trigger')) menu.value = undefined
  if (!controls.value?.contains(target)) popup.value = undefined
}
function escape(e: KeyboardEvent) {
  if (e.key !== 'Escape') return
  if (menu.value) {
    controls.value?.querySelector<HTMLButtonElement>('.mark-trigger button[aria-expanded=true]')?.focus()
    menu.value = undefined
  } else if (popup.value) close()
}
function close() {
  controls.value?.querySelector<HTMLButtonElement>('button[aria-expanded="true"]')?.focus()
  popup.value = undefined
  menu.value = undefined
}
onMounted(() => {
  document.addEventListener('keydown', escape)
  document.addEventListener('pointerdown', dismiss)
  document.addEventListener('focusin', dismiss)
  window.addEventListener('resize', close)
})
onUnmounted(() => {
  document.removeEventListener('keydown', escape)
  document.removeEventListener('pointerdown', dismiss)
  document.removeEventListener('focusin', dismiss)
  window.removeEventListener('resize', close)
})
</script>
<template>
  <header class="reader-bar">
    <div class="reader-group">
      <button aria-label="首页" title="首页" @click="$emit('home')">
        <ChevronLeftIcon /><span>首页</span>
      </button>
      <button aria-label="目录" title="目录" :aria-pressed="left" @click="left = !left">
        <BookOpenIcon /><span>目录</span>
      </button>
    </div>
    <div class="reader-title">
      <b :title="chapter">{{ chapter }}</b><small>{{ status }}</small>
    </div>
    <div class="reader-group" ref="controls">
      <button
        aria-label="字号"
        title="字号"
        :aria-expanded="popup === 'size'"
        @click="popup = popup === 'size' ? undefined : 'size'"
      >
        Aa <ChevronDownIcon />
      </button>
      <div v-if="popup === 'size'" class="reader-panel font-panel">
        <div class="spread"><b>字号</b><button class="link" @click="size = 18">恢复默认</button></div>
        <div class="spread">
          <button aria-label="缩小字号" :disabled="size <= 14" @click="size -= 2"><MinusIcon /></button
          ><output>{{ size }} px</output
          ><button aria-label="放大字号" :disabled="size >= 30" @click="size += 2"><AddIcon /></button>
        </div>
      </div>
      <button
        class="more-trigger"
        :aria-expanded="popup === 'more'"
        @click="popup = popup === 'more' ? undefined : 'more'"
      >
        更多<ChevronDownIcon />
      </button>
      <div class="reader-extra" :class="{ 'reader-panel': popup === 'more' }" @click="close">
        <button @click="$emit('source')"><FileIcon />原文</button>
        <div class="mark-trigger" v-for="kind in kinds" :key="kind" @click.stop>
          <button
            :aria-expanded="menu === kind"
            @click="menu === kind ? (menu = undefined) : openMenu(kind, $event.detail === 0)"
            @keydown.down.prevent="openMenu(kind, true)"
          >
            <BookmarkIcon v-if="kind === '书签'" /><EditIcon v-else />{{ kind }}<ChevronDownIcon />
          </button>
          <div
            v-if="menu === kind"
            class="reader-panel mark-options"
            @keydown.down.prevent="cycle"
            @keydown.up.prevent="cycle"
          >
            <button @click="choose('add', kind)">添加{{ kind }}</button>
            <button @click="choose('view', kind)">查看{{ kind }}</button>
          </div>
        </div>
        <button v-if="s.w?.Generations.length" @click="s.jobs = 'all'">
          生成任务<template v-if="s.jobCount"> · {{ s.jobCount }}</template>
        </button>
        <button v-if="canFullscreen" @click="fullscreen"><FullscreenIcon />全屏</button>
      </div>
    </div>
    <div class="reader-group">
      <button aria-label="助手" title="助手" :aria-pressed="right" @click="right = !right">
        <ChatIcon /><span>助手</span>
      </button>
      <button
        aria-label="专注"
        title="专注"
        :aria-pressed="!left && !right"
        @click="left = right = !left && !right"
      >
        <FocusIcon /><span>专注</span>
      </button>
    </div>
  </header>
</template>
