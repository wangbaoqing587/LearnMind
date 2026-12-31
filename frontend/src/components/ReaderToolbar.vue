<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref } from 'vue'
import {
  AddIcon,
  EllipsisIcon,
  TaskIcon,
  HighlightIcon,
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
const emit = defineEmits(['home', 'source', 'add', 'view', 'top'])
const left = defineModel<boolean>('left', { required: true })
const right = defineModel<boolean>('right', { required: true })
const prefs = defineModel<{ spacing: number; width: number; theme: number; numbers: boolean }>('prefs', {
  required: true,
})
const groups = [
  { key: 'spacing', title: '行间距', choices: ['紧凑', '标准', '宽松'] },
  { key: 'width', title: '正文宽度', choices: ['窄', '标准', '宽'] },
  { key: 'theme', title: '阅读主题', choices: ['白色', '护眼', '浅灰', '深色'] },
] as const
function restore() {
  size.value = 16
  prefs.value = { spacing: 1, width: 1, theme: 0, numbers: true }
}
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
function choose(action: 'add' | 'view', kind: Kind | '高亮') {
  close()
  emit(action, kind)
}
const tools = ref<HTMLElement>()
function showTools(keyboard: boolean) {
  popup.value = 'more'
  if (keyboard) nextTick(() => tools.value?.querySelector('button')?.focus())
}
function cycle(step: number) {
  const buttons = Array.from(tools.value?.querySelectorAll<HTMLButtonElement>('button') ?? [])
  const index = buttons.findIndex((b) => b === document.activeElement)
  buttons[(index + step + buttons.length) % buttons.length]?.focus()
}
function reset() {
  popup.value = undefined
  menu.value = undefined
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
  if (!controls.value?.contains(target) || target.closest('.jobs-trigger')) reset()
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
  reset()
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
      <button aria-label="目录" title="目录 (Alt+D)" :aria-pressed="left" @click="left = !left">
        <BookOpenIcon /><span>目录</span>
      </button>
    </div>
    <div class="reader-title">
      <button class="chapter-link" :title="chapter" @click="$emit('top')">
        <b>{{ chapter }}</b></button
      ><small>{{ status }}</small>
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
        <div class="spread"><b>阅读设置</b><button class="link" @click="restore">恢复默认</button></div>
        <div class="spread">
          <button aria-label="缩小字号" :disabled="size <= 10" @click="size = Math.max(10, size - 2)">
            <MinusIcon /></button
          ><output>字号 {{ size }} px</output
          ><button aria-label="放大字号" :disabled="size >= 30" @click="size = Math.min(30, size + 2)">
            <AddIcon />
          </button>
        </div>
        <div
          class="option-set"
          v-for="group in groups"
          :key="group.key"
          role="group"
          :aria-label="group.title"
        >
          <small>{{ group.title }}</small>
          <button
            v-for="(name, index) in group.choices"
            :key="name"
            :aria-pressed="prefs[group.key] === index"
            @click="prefs = { ...prefs, [group.key]: index }"
          >
            {{ name }}
          </button>
        </div>
        <label class="show-numbers"
          ><input
            type="checkbox"
            :checked="prefs.numbers"
            @change="prefs = { ...prefs, numbers: !prefs.numbers }"
          />显示段落编号</label
        >
      </div>
      <button class="jobs-trigger" title="生成任务" aria-label="生成任务" @click="s.jobs = 'all'">
        <TaskIcon /><sup v-if="s.jobCount">{{ s.jobCount }}</sup
        ><sup
          v-else-if="s.w?.Generations.some((j) => j.Status === 'failed')"
          class="jobs-error"
          title="有生成任务失败"
          >!</sup
        >
      </button>
      <div class="tools-anchor">
        <button
          class="more-trigger"
          aria-label="更多"
          title="更多阅读工具"
          :aria-expanded="popup === 'more'"
          @click="popup === 'more' ? reset() : showTools($event.detail === 0)"
          @keydown.down.prevent="showTools(true)"
        >
          <EllipsisIcon />
        </button>
        <div
          v-if="popup === 'more'"
          ref="tools"
          class="reader-panel reader-extra"
          @keydown.down.prevent="cycle(1)"
          @keydown.up.prevent="cycle(-1)"
        >
          <button
            @click="
              () => {
                close()
                $emit('source')
              }
            "
          >
            <FileIcon />原文
          </button>
          <button @click="choose('view', '高亮')"><HighlightIcon />高亮</button>
          <div class="mark-trigger" v-for="kind in kinds" :key="kind" @click.stop>
            <button
              :aria-expanded="menu === kind"
              @click="menu === kind ? (menu = undefined) : openMenu(kind, $event.detail === 0)"
              @keydown.down.stop.prevent="openMenu(kind, true)"
            >
              <BookmarkIcon v-if="kind === '书签'" /><EditIcon v-else />{{ kind }}<ChevronDownIcon />
            </button>
            <div v-if="menu === kind" class="mark-options">
              <button @click="choose('add', kind)">添加{{ kind }}</button>
              <button @click="choose('view', kind)">查看{{ kind }}</button>
            </div>
          </div>
        </div>
      </div>
    </div>
    <div class="reader-group">
      <button v-if="canFullscreen" title="全屏" aria-label="全屏" @click="fullscreen">
        <FullscreenIcon /><span>全屏</span>
      </button>
      <button aria-label="助手" title="助手 (Alt+A)" :aria-pressed="right" @click="right = !right">
        <ChatIcon /><span>助手</span>
      </button>
      <button
        aria-label="专注"
        title="专注 (Alt+F)"
        :aria-pressed="!left && !right"
        @click="left = right = !left && !right"
      >
        <FocusIcon /><span>专注</span>
      </button>
    </div>
  </header>
</template>

<style scoped>
.reader-title .chapter-link {
  min-width: 0;
  padding: 0;
  justify-content: flex-start;
  font-size: 15px;
}
.reader-title small {
  flex: none;
}
.reader-group .font-panel {
  width: min(262px, 90vw);
  max-height: calc(100dvh - 72px);
  overflow: auto;
  left: auto;
  right: 0;
  padding: 12px;
}
.option-set {
  margin: 10px 0;
}
.option-set small {
  margin-bottom: 4px;
}
.show-numbers {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
}
.show-numbers input {
  width: 16px;
  min-height: 16px;
  height: 16px;
}
.jobs-trigger .jobs-error {
  background: #af3247;
}
@media (max-width: 560px) {
  .reader-group .font-panel {
    position: fixed;
    top: 56px;
    left: 50%;
    transform: translateX(-50%);
  }
}
</style>
