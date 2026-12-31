<script setup lang="ts">
import { promptText, confirmAction } from '../utils/confirmation'
import { ref, computed, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { ChevronUpIcon, ChevronLeftIcon, ChevronRightIcon, ChatIcon, EditIcon, HighlightIcon } from '../icons'
import { api } from '../api/client'
import PassageText from '../components/PassageText.vue'
import PaneDivider from '../components/PaneDivider.vue'
import ReaderToolbar from '../components/ReaderToolbar.vue'
import Assistant from '../components/Assistant.vue'
import { useWorkspace, labels } from '../workspace'
import type { Citation, Passage, Task } from '../api/types'
const s = useWorkspace(),
  t = computed(() => s.activeTask!),
  c = computed(() => s.course(t.value.CourseID)),
  ch = computed(() => s.chapter(t.value))
// 目录按教材顺序排列，读写进度和测验仍使用具体的计划任务。
const chapters = computed(() => {
  const groups = c.value.Chapters.map(() => [] as Task[])
  for (const task of s.w!.Tasks) {
    if (task.PlanID === t.value.PlanID) groups[task.Chapter]?.push(task)
  }
  return groups.map((tasks, index) => {
    const completed = tasks.filter((task) => task.Status === 'completed').length
    const active = tasks
      .filter((task) => task.Status !== 'new' && task.Status !== 'completed')
      .sort((a, b) => Date.parse(b.UpdatedAt) - Date.parse(a.UpdatedAt))[0]
    const target = active ?? tasks.find((task) => task.Status === 'new') ?? tasks.at(-1)
    const status = !target
      ? 'unavailable'
      : (active?.Status ?? (completed === tasks.length ? 'completed' : completed ? 'learning' : 'new'))
    return { title: c.value.Chapters[index].Title, tasks, target, completed, status }
  })
})
const currentChapter = computed(() => chapters.value[t.value.Chapter])
const previousTask = computed(() => chapters.value[t.value.Chapter - 1]?.target)
const nextTask = computed(() => chapters.value[t.value.Chapter + 1]?.target)
const marks = computed(() => {
  const ids = new Set(currentChapter.value.tasks.map((task) => task.ID))
  return s.w!.Marks.filter((m) => ids.has(m.TaskID))
})
const highlights = computed(() => marks.value.filter((m) => m.Kind === '高亮'))
const listKind = ref<'高亮' | '书签' | '笔记'>('书签')
const markList = ref<HTMLDialogElement>()
const records = computed(() => marks.value.filter((m) => m.Kind === listKind.value))
async function viewMarks(kind: '高亮' | '书签' | '笔记') {
  listKind.value = kind
  await nextTick()
  markList.value?.showModal()
}
function locate(n: number) {
  markList.value?.close()
  jump(n)
}
const concepts = computed(() => ch.value.Concepts.filter((k) => t.value.Concepts.includes(k.ID)))
const left = ref(window.innerWidth > 850),
  right = ref(window.innerWidth > 850),
  size = ref(16),
  lines = ref<Passage[]>([]),
  position = ref(t.value.Position),
  assistant = ref<InstanceType<typeof Assistant>>(),
  attachment = ref<Excerpt>(),
  box = ref<HTMLElement>(),
  dirty = ref(false)
const settingsKey = 'reader-settings-' + s.w!.UserID
const prefs = ref({ spacing: 1, width: 1, theme: 0, numbers: true })
try {
  const prev = JSON.parse(localStorage.getItem(settingsKey) || 'null')
  if (prev) {
    for (const field of ['spacing', 'width', 'theme'] as const) {
      if (Number.isInteger(prev[field]) && prev[field] >= 0 && prev[field] <= (field === 'theme' ? 3 : 2))
        prefs.value[field] = prev[field]
    }
    prefs.value.numbers = prev.numbers !== false
    if (Number.isInteger(prev.size) && prev.size >= 10 && prev.size <= 30) size.value = prev.size
  }
} catch {
  /* Invalid preferences fall back to defaults. */
}
watch(
  [prefs, size],
  () => localStorage.setItem(settingsKey, JSON.stringify({ ...prefs.value, size: size.value })),
  { deep: true },
)
const progress = ref(0)
const courseProgress = computed(() => {
  const total = chapters.value.reduce((n, ch) => n + ch.tasks.length, 0)
  return total ? Math.round((100 * chapters.value.reduce((n, ch) => n + ch.completed, 0)) / total) : 0
})
function updateProgress() {
  const el = box.value
  if (!el) return
  const travel = el.scrollHeight - el.clientHeight
  progress.value = travel > 0 ? Math.min(100, Math.max(0, Math.round((el.scrollTop / travel) * 100))) : 100
}
const observer = new ResizeObserver(updateProgress)
watch([prefs, size], () => nextTick(updateProgress), { deep: true })
onMounted(() => {
  if (box.value) observer.observe(box.value)
})
onUnmounted(() => observer.disconnect())
function toTop() {
  box.value?.scrollTo({ top: 0 })
  position.value = ch.value.Start
  dirty.value = true
}
function shortcut(e: KeyboardEvent) {
  if (
    e.defaultPrevented ||
    e.repeat ||
    e.isComposing ||
    document.querySelector('dialog[open],.reader-panel') ||
    (e.target as HTMLElement).closest('input,textarea,select,[contenteditable=true]')
  )
    return
  if (e.key === 'Escape' && !left.value && !right.value && !e.ctrlKey && !e.metaKey) {
    left.value = true
    right.value = window.innerWidth > 850
    return
  }
  if (!e.altKey || e.metaKey || e.ctrlKey || e.shiftKey) return
  if (e.code === 'KeyF') left.value = right.value = !left.value && !right.value
  else if (e.code === 'KeyD') left.value = !left.value
  else if (e.code === 'KeyA') right.value = !right.value
  else return
  e.preventDefault()
}
onMounted(() => window.addEventListener('keydown', shortcut))
onUnmounted(() => window.removeEventListener('keydown', shortcut))
const viewport = ref(window.innerWidth)
const outline = ref<HTMLElement>()
const storageKey = 'reader-layout-' + s.w!.UserID
const saved = localStorage.getItem(storageKey)?.split(',').map(Number)
const leftSize = ref(saved?.[0] || Math.round(viewport.value * 0.2))
const rightSize = ref(saved?.[1] || Math.round(viewport.value * 0.27))
const leftMax = computed(() =>
  Math.max(
    180,
    Math.min(
      440,
      viewport.value -
        366 -
        (right.value ? Math.max(270, Math.min(rightSize.value, viewport.value - 546)) : 0),
    ),
  ),
)
const leftWidth = computed(() => Math.min(leftMax.value, Math.max(180, leftSize.value)))
const rightMax = computed(() =>
  Math.max(270, Math.min(580, viewport.value - 366 - (left.value ? leftWidth.value : 0))),
)
const rightWidth = computed(() => Math.min(rightMax.value, Math.max(270, rightSize.value)))
watch([leftSize, rightSize], () =>
  localStorage.setItem(storageKey, [leftSize.value, rightSize.value].join(',')),
)
function resizeReader() {
  viewport.value = window.innerWidth
  dismissSelection()
}
function showCurrent() {
  outline.value?.querySelector('.active')?.scrollIntoView({ block: 'nearest' })
}
watch(left, () => nextTick(showCurrent))
function locateSource(r: Citation) {
  if (r.DocumentID === c.value.DocumentID && lines.value.some((l) => l.Number === r.Number)) {
    if (viewport.value <= 850) right.value = false
    jump(r.Number)
    box.value
      ?.querySelector('[data-n="' + r.Number + '"]')
      ?.animate([{ backgroundColor: 'var(--wash)' }, { backgroundColor: 'transparent' }], 1500)
  } else s.cite(r.DocumentID, r.Number)
}
let timer: number,
  seconds = 0
function jump(n: number) {
  position.value = n
  dirty.value = true
  box.value?.querySelector('[data-n="' + n + '"]')?.scrollIntoView({ block: 'center' })
}
function visible() {
  updateProgress()
  dismissSelection()
  const top = box.value!.getBoundingClientRect().top
  const line = Array.from(box.value!.querySelectorAll<HTMLElement>('[data-n]')).find(
    (el) => el.getBoundingClientRect().bottom > top + 32,
  )
  if (line) {
    position.value = Number(line.dataset.n)
    dirty.value = true
  }
}
type Excerpt = { quote: string; position: number }
const popup = ref<Excerpt & { x: number; y: number }>()
const actions = ref<HTMLElement>()
function outsideSelection(e: Event) {
  if (popup.value && !actions.value?.contains(e.target as Node)) dismissSelection()
}
function updateSelection() {
  // WebKit clears the native range when focus moves into the action bar.
  if (actions.value?.contains(document.activeElement)) return
  const sel = window.getSelection()
  const range = sel?.rangeCount ? sel.getRangeAt(0) : undefined
  const quote = sel?.toString().trim()
  popup.value = undefined
  if (!range || !quote || !box.value?.contains(range.endContainer)) return
  const line = range.startContainer.parentElement?.closest<HTMLElement>('[data-n]')
  if (!line || !box.value.contains(line)) return
  const rect = range.getBoundingClientRect()
  const bounds = box.value.getBoundingClientRect()
  if (rect.bottom <= bounds.top || rect.top >= bounds.bottom) return
  const above = rect.top >= bounds.top + 56
  popup.value = {
    quote,
    position: Number(line.dataset.n),
    x: Math.max(132, Math.min(window.innerWidth - 132, rect.left + rect.width / 2)),
    y: above ? rect.top - 54 : Math.min(rect.bottom + 8, bounds.bottom - 46),
  }
}
function dismissSelection() {
  if (!popup.value) return
  if (actions.value?.contains(document.activeElement)) box.value?.focus({ preventScroll: true })
  popup.value = undefined
  window.getSelection()?.removeAllRanges()
}
function selectionKey(e: KeyboardEvent) {
  if (!popup.value) return
  if (e.key === 'Escape') dismissSelection()
  if (e.key === 'Tab' && actions.value?.contains(document.activeElement)) {
    if (
      (e.shiftKey && document.activeElement === actions.value.firstElementChild) ||
      (!e.shiftKey && document.activeElement === actions.value.lastElementChild)
    )
      dismissSelection()
    return
  }
  if (e.key === 'Tab' && !e.shiftKey) {
    e.preventDefault()
    actions.value?.querySelector('button')?.focus({ preventScroll: true })
  }
}
async function askAssistant() {
  if (!popup.value) return
  attachment.value = popup.value
  dismissSelection()
  right.value = true
  await nextTick()
  assistant.value?.focusQuestion()
}
async function mark(kind: string, excerpt?: Excerpt) {
  const target = excerpt?.position ?? position.value
  dismissSelection()
  const note = kind === '笔记' ? await promptText('记录笔记') : ''
  if (note === null) return
  s.run(() =>
    s.update('marks', {
      TaskID: t.value.ID,
      Kind: kind,
      Note: note,
      Position: target,
      Quote: excerpt?.quote ?? '',
    }),
  )
}
async function save() {
  if (!dirty.value && !seconds) return
  const delta = seconds
  seconds = 0
  dirty.value = false
  try {
    await api('tasks/read', { ID: t.value.ID, Position: position.value, Seconds: delta })
  } catch (e) {
    seconds += delta
    dirty.value = true
    throw e
  }
}
const last = computed(() => s.w!.Papers.filter((p) => p.TaskID === t.value.ID).at(-1))
const generating = computed(() => s.generating(t.value.ID))
async function exam() {
  const task = t.value
  if (last.value && ['open', 'completed', 'grading'].includes(task.Status))
    return s.go('paper', last.value.ID)
  if (
    !(await confirmAction(
      '正式测验 · ' +
        Math.max(5, task.Concepts.length) +
        ' 题 · 80 分合格。多选须全部选对，未答计零分。出题和复核可能产生模型费用。确认组卷？',
    ))
  )
    return
  await s.backgroundPaper({ TaskID: task.ID }, task.ID, save)
}
function move(next?: Task) {
  s.run(async () => {
    await save()
    if (next) await s.read(next)
    else {
      await s.load()
      s.go('home')
    }
  }, '保存阅读位置…')
}
onMounted(async () => {
  timer = window.setInterval(() => {
    if (!document.hidden) {
      seconds++
      if (seconds >= 15) save().catch(s.error)
    }
  }, 1000)
  try {
    lines.value = (await s.passages(c.value.DocumentID)).filter(
      (l) => l.Number >= ch.value.Start && l.Number <= ch.value.End,
    )
    await nextTick()
    showCurrent()
    jump(position.value)
    updateProgress()
  } catch (e) {
    s.error(e)
  }
})
function flush() {
  if (seconds || dirty.value) save().catch(s.error)
}
onMounted(() => {
  window.addEventListener('pagehide', flush)
  document.addEventListener('pointerdown', outsideSelection)
  document.addEventListener('selectionchange', updateSelection)
  document.addEventListener('keydown', selectionKey)
  window.addEventListener('resize', resizeReader)
})
onUnmounted(() => {
  clearInterval(timer)
  document.removeEventListener('pointerdown', outsideSelection)
  document.removeEventListener('selectionchange', updateSelection)
  document.removeEventListener('keydown', selectionKey)
  window.removeEventListener('resize', resizeReader)
  window.removeEventListener('pagehide', flush)
})
</script>
<template>
  <div class="reader">
    <ReaderToolbar
      v-model:left="left"
      v-model:right="right"
      v-model:size="size"
      v-model:prefs="prefs"
      @top="toTop"
      :chapter="ch.Title"
      :status="labels[currentChapter.status]"
      @home="move()"
      @source="s.cite(c.DocumentID, position)"
      @add="mark"
      @view="viewMarks"
    />
    <dialog ref="markList" aria-labelledby="mark-heading">
      <div class="spread">
        <h2 id="mark-heading">本章{{ listKind }}</h2>
        <button @click="markList?.close()">关闭</button>
      </div>
      <p v-if="!records.length">本章暂无{{ listKind }}</p>
      <div class="row" v-for="m in records" :key="m.ID">
        <button class="hit grow" @click="locate(m.Position)">
          {{ m.Kind }} ¶{{ m.Position }}
          {{ m.Note || m.Quote || lines.find((l) => l.Number === m.Position)?.Text.slice(0, 72) }}
          <small v-if="m.Note && m.Quote">{{ m.Quote }}</small>
        </button>
        <button class="link danger" @click="s.run(() => s.update('marks/remove', { ID: m.ID }))">删除</button>
      </div>
    </dialog>
    <div class="chapter-track"><div :style="{ width: progress + '%' }" /></div>
    <div class="desk">
      <aside
        v-if="left"
        ref="outline"
        class="outline"
        :style="{ width: viewport > 850 ? leftWidth + 'px' : undefined }"
      >
        <h3>{{ c.Title }}</h3>
        <div class="course-meter">
          <small>计划任务完成率 {{ courseProgress }}%</small
          ><progress aria-label="计划任务完成率" max="100" :value="courseProgress" />
        </div>
        <button
          class="hit"
          v-for="(item, index) in chapters"
          :key="index"
          :disabled="!item.target"
          :class="{ active: index === t.Chapter }"
          :aria-current="index === t.Chapter ? 'page' : undefined"
          @click="index !== t.Chapter && item.target && move(item.target)"
        >
          {{ item.title
          }}<small
            >{{ labels[item.status]
            }}<template v-if="item.tasks.length > 1">
              <span>已完成 {{ item.completed }}/{{ item.tasks.length }}</span></template
            ></small
          >
        </button>
      </aside>
      <PaneDivider
        v-if="left"
        side="left"
        :min="180"
        :max="leftMax"
        :model-value="leftWidth"
        @update:model-value="leftSize = $event"
      />
      <div
        class="reading"
        :data-theme="prefs.theme"
        :style="{
          '--leading': [1.55, 1.8, 2.05][prefs.spacing],
          '--measure': [560, 760, 940][prefs.width] + 'px',
        }"
      >
        <div class="text" ref="box" tabindex="0" @scroll.passive="visible">
          <h1>{{ ch.Title }}</h1>
          <small>{{ ch.Summary }} · 本次任务预计 {{ t.Minutes }} 分钟</small>
          <p>{{ c.Goal }}</p>
          <div class="row wrap">
            <button class="badge" v-for="k in concepts" :title="k.Explanation" @click="jump(k.Source)">
              {{ k.Name }}
            </button>
          </div>
          <div v-if="t.Status === 'remedial'" class="callout">
            请回读错题涉及的段落。<button
              class="link"
              v-for="q in last?.Questions.filter(
                (q) => !q.Invalid && JSON.stringify(q.Correct) !== JSON.stringify(last?.Answers[q.ID]),
              )"
              @click="jump(q.Source)"
            >
              ¶{{ q.Source }}
            </button>
            <button v-if="!t.Reviewed" @click="s.run(() => s.read(t, true))">已复习</button>
          </div>
          <div
            v-for="l in lines"
            class="line"
            :data-number="prefs.numbers"
            :data-n="l.Number"
            :class="{ heading: l.Text.startsWith('#') }"
            :style="{ fontSize: size + 'px', '--text-size': size + 'px' }"
            @click="
              () => {
                position = l.Number
                dirty = true
              }
            "
          >
            <small v-if="prefs.numbers">¶{{ l.Number }}</small
            ><PassageText :text="l.Text" :quote="highlights.find((m) => m.Position === l.Number)?.Quote" />
          </div>
        </div>
        <div
          v-if="popup"
          ref="actions"
          class="reader-panel selection-actions"
          :style="{ left: popup.x + 'px', top: popup.y + 'px' }"
          @mousedown.prevent
        >
          <button @click="mark('高亮', popup)"><HighlightIcon />高亮</button>
          <button @click="mark('笔记', popup)"><EditIcon />笔记</button>
          <button @click="askAssistant"><ChatIcon />问助手</button>
        </div>
        <div class="reader-footer">
          <small
            class="read-percent"
            :title="'预计剩余 ' + Math.ceil((ch.Minutes * (100 - progress)) / 100) + ' 分钟'"
            >已读 {{ progress }}%</small
          >
          <div class="row">
            <button @click="previousTask && move(previousTask)" :disabled="!previousTask">上一章</button
            ><button @click="nextTask && move(nextTask)" :disabled="!nextTask">
              下一章<ChevronRightIcon />
            </button>
          </div>
          <div class="row">
            <button @click="s.practice = { task: t }">练习</button
            ><button
              class="primary"
              @click="exam"
              :disabled="generating || (t.Status === 'remedial' && !t.Reviewed)"
            >
              {{
                generating
                  ? '组卷中…'
                  : t.Status === 'completed'
                    ? '查看成绩'
                    : t.Status === 'open'
                      ? '继续答题'
                      : t.Status === 'remedial'
                        ? '重新测验'
                        : '开始测验'
              }}
            </button>
          </div>
          <button class="plain to-top" title="返回顶部" aria-label="返回顶部" @click="toTop">
            <ChevronUpIcon />
          </button>
        </div>
      </div>
      <PaneDivider
        v-if="right"
        side="right"
        :min="270"
        :max="rightMax"
        :model-value="rightWidth"
        @update:model-value="rightSize = $event"
      />
      <aside class="help" v-if="right" :style="{ width: viewport > 850 ? rightWidth + 'px' : undefined }">
        <Assistant
          :task="t"
          ref="assistant"
          :position="attachment?.position"
          :selection="attachment?.quote"
          @clear="attachment = undefined"
          @locate="locateSource"
        />
      </aside>
    </div>
  </div>
</template>

<style scoped>
.desk aside {
  border: 0;
}
.desk .outline {
  padding: 12px;
  background: var(--lm-canvas);
}
.outline h3 {
  padding-inline: 9px;
}
.outline .hit {
  margin: 3px 0;
  padding: 10px 12px;
  font-weight: 450;
  background: transparent;
  border: 0;
  box-shadow: none;
}
.outline .hit.active {
  background: var(--wash);
  box-shadow: inset 3px 0 var(--brand);
  color: var(--brand);
  font-weight: 600;
}
.outline .hit:hover {
  background: var(--lm-hover);
}
.outline .hit small {
  display: flex;
  justify-content: space-between;
  font-weight: 400;
  font-size: 12px;
}
.text .line {
  position: relative;
  padding-inline: 36px 0;
}
.line small {
  position: absolute;
  left: 0;

  width: 28px;
  text-align: right;
  top: auto;
  line-height: calc(var(--leading) * var(--text-size));
  font-variant-numeric: tabular-nums;
  opacity: 0.7;
}
.line:hover small {
  opacity: 1;
  color: var(--brand);
}
</style>

<style scoped>
.chapter-track {
  height: 3px;
  flex: none;
  background: var(--line);
}
.chapter-track div {
  height: 100%;
  background: var(--brand);
}
.course-meter {
  margin: 0 10px 12px;
}
.course-meter progress {
  width: 100%;
  height: 6px;
  display: block;
  margin-top: 6px;
  accent-color: var(--brand);
}
.reading {
  container-type: inline-size;
}
.text > * {
  max-width: var(--measure);
}
.text .line {
  line-height: var(--leading);
}
.text .line[data-number='false'] {
  padding-left: 0;
}
.reading[data-theme='1'] .text {
  background: #f6f2e4;
  --ink: #342f24;
}
.reading[data-theme='2'] .text {
  background: #eef1f5;
}
.reading[data-theme='3'] .text {
  color-scheme: dark;
  background: #1c2130;
  --ink: #e1e5f2;
  --muted: #acb6d0;
  color: var(--ink);
}
.reading[data-theme='3'] .text :deep(mark) {
  background: #796021;
  color: white;
}
.reading[data-theme='3'] .text .badge {
  background: #343656;
  color: #dedfff;
}
.reader-footer .read-percent {
  margin-right: auto;
  padding-left: 10px;
  white-space: nowrap;
}
.reader-footer .to-top {
  margin-left: auto;
}
@container (max-width:510px) {
  .reader-footer {
    gap: 4px;
  }
  .reader-footer .row {
    gap: 2px;
    padding-left: 0;
  }
  .reader-footer button {
    padding-inline: 6px;
  }
  .reader-footer .read-percent {
    padding-left: 0;
  }
}
@container (max-width:415px) {
  .reader-footer .read-percent,
  .reader-footer .to-top {
    display: none;
  }
}
</style>
