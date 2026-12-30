<script setup lang="ts">
import { promptText, confirmAction } from '../utils/confirmation'
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { ChevronLeftIcon, ChevronRightIcon, ChatIcon, EditIcon, HighlightIcon } from '../icons'
import { api } from '../api/client'
import PassageText from '../components/PassageText.vue'
import ReaderToolbar from '../components/ReaderToolbar.vue'
import Assistant from '../components/Assistant.vue'
import { useWorkspace, labels } from '../workspace'
import type { Passage, Task } from '../api/types'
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
const listKind = ref<'书签' | '笔记'>('书签')
const markList = ref<HTMLDialogElement>()
const records = computed(() => marks.value.filter((m) => m.Kind === listKind.value))
async function viewMarks(kind: '书签' | '笔记') {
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
  size = ref(18),
  lines = ref<Passage[]>([]),
  position = ref(t.value.Position),
  assistant = ref<InstanceType<typeof Assistant>>(),
  attachment = ref<Excerpt>(),
  box = ref<HTMLElement>(),
  dirty = ref(false)
let timer: number,
  seconds = 0
function jump(n: number) {
  position.value = n
  dirty.value = true
  box.value?.querySelector('[data-n="' + n + '"]')?.scrollIntoView({ block: 'center' })
}
function visible() {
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
    jump(position.value)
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
  window.addEventListener('resize', dismissSelection)
})
onUnmounted(() => {
  clearInterval(timer)
  document.removeEventListener('pointerdown', outsideSelection)
  document.removeEventListener('selectionchange', updateSelection)
  document.removeEventListener('keydown', selectionKey)
  window.removeEventListener('resize', dismissSelection)
  window.removeEventListener('pagehide', flush)
})
</script>
<template>
  <div class="reader">
    <ReaderToolbar
      v-model:left="left"
      v-model:right="right"
      v-model:size="size"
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
    <div class="desk">
      <aside v-if="left">
        <h3>{{ c.Title }}</h3>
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
              · 已完成 {{ item.completed }}/{{ item.tasks.length }}</template
            ></small
          >
        </button>
        <h3 v-if="highlights.length">高亮</h3>
        <div v-for="m in highlights" :key="m.ID">
          <button class="hit" @click="jump(m.Position)">
            {{ m.Kind }} ¶{{ m.Position }} {{ m.Note || m.Quote }}</button
          ><button class="link" @click="s.run(() => s.update('marks/remove', { ID: m.ID }))">删除</button>
        </div>
      </aside>
      <div class="reading">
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
            :data-n="l.Number"
            :class="{ heading: l.Text.startsWith('#') }"
            :style="{ fontSize: size + 'px' }"
            @click="
              () => {
                position = l.Number
                dirty = true
              }
            "
          >
            <small>¶{{ l.Number }}</small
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
        </div>
      </div>
      <aside class="help" v-if="right">
        <Assistant
          :task="t"
          ref="assistant"
          :position="attachment?.position"
          :selection="attachment?.quote"
          @clear="attachment = undefined"
        />
      </aside>
    </div>
  </div>
</template>
