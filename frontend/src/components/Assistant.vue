<script setup lang="ts">
import { useAssistantThreads } from './useAssistantThreads'
import { HistoryIcon, AddIcon, ArrowRightUpIcon } from '../icons'
import MaterialPicker from './MaterialPicker.vue'
import { promptText, confirmAction } from '../utils/confirmation'
import { computed, onMounted, onUnmounted, ref, watch, nextTick } from 'vue'
import { useWorkspace } from '../workspace'
import { stream } from '../api/client'
import type { Task, Message } from '../api/types'
import { chatSubmitShortcut } from '../utils/chatSubmitShortcut'
import {
  BookOpenIcon,
  ChevronDownIcon,
  CopyIcon,
  StarIcon,
  RefreshIcon,
  DeleteIcon,
  SendIcon,
  ChatIcon,
  CloseIcon,
  FileIcon,
  FolderIcon,
} from '../icons'
const props = defineProps<{ task?: Task; selection?: string; position?: number }>()
const emit = defineEmits(['clear', 'locate'])
const s = useWorkspace(),
  w = computed(() => s.w!),
  scope = ref('')
const scopes = computed(() => [
  { value: '', label: '全部个人资料' },
  ...w.value.Libraries.map((l) => ({ value: 'lib:' + l.ID, label: '库 · ' + l.Name })),
  ...w.value.Documents.filter((d) => d.Status === 'ready').map((d) => ({
    value: d.ID,
    label: d.Name + ' v' + d.Version,
  })),
])
const draft = ref(''),
  pending = ref(false),
  answer = ref(''),
  question = ref(''),
  history = ref<HTMLElement>()
let controller: AbortController | undefined
const attachments = computed(() =>
  scope.value
    .split(',')
    .filter(Boolean)
    .map((id) => ({
      id,
      label: scopes.value.find((item) => item.value === id)?.label ?? '资料已失效',
    })),
)
function applyScope(value: string) {
  scope.value = value
  nextTick(() => input.value?.focus())
}
function removeAttachment(id: string) {
  applyScope(
    scope.value
      .split(',')
      .filter((value) => value !== id)
      .join(','),
  )
}
const context = computed(() =>
  props.task
    ? { TaskID: props.task.ID }
    : scope.value.startsWith('lib:')
      ? { LibraryID: scope.value.slice(4) }
      : scope.value.includes(',')
        ? { DocumentIDs: scope.value.split(',') }
        : { DocumentID: scope.value },
)
const key = computed(() =>
  [
    context.value.LibraryID,
    context.value.DocumentIDs?.join(',') ?? context.value.DocumentID,
    context.value.TaskID,
  ].join('/'),
)
const { threads, active, select, start } = useAssistantThreads(w, scope, draft, !!props.task)
const showingHistory = ref(false)
const historyButton = ref<HTMLButtonElement>()
const category = ref(-1)
const messages = computed(() =>
  props.task
    ? w.value.Messages.filter(
        (m) => !m.ThreadID && (m.Scope === key.value || m.Scope.startsWith(key.value + '/')),
      )
    : (active.value?.items ?? []),
)
const input = ref<HTMLTextAreaElement>()
const quickMessages = [
  ['总结重点', '请帮我总结核心知识点，按重要程度分条列出。'],
  ['通俗讲解', '请用通俗易懂的语言讲解，尽量避免专业术语。'],
  ['举例说明', '请结合实际生活中的例子，帮助我理解相关知识。'],
  ['梳理知识框架', '请帮我梳理知识框架，说明各知识点之间的联系。'],
  ['易错易混点', '请列出容易出错和混淆的知识点，并说明如何区分。'],
  ['考考我', '请出 5 道题考察我的掌握情况，暂时不要给出答案。'],
] as const
const examples = [
  ['提炼三个最值得记住的结论，并说明理由。', '把这些内容整理成考前复习提纲。'],
  ['假设我是初学者，从最基本的概念开始讲。', '先用一句话概括，再分步骤解释其中的难点。'],
  ['请用一个具体案例演示完整的解题过程。', '请给出一个正例和一个反例，说明适用条件。'],
  ['按学习顺序列出前置知识和进阶内容。', '用树状提纲展示核心概念、分支和联系。'],
  ['请对照两个容易混淆的概念，比较定义和适用场景。', '请示范一个常见错误，逐步解释如何纠正。'],
  ['请一次问我一道题，等我回答后再点评。', '请给我三道由浅入深的应用题，先只给题目。'],
]
const welcome = computed(() => !pending.value && !messages.value.length)
function openThread(id: string) {
  showingHistory.value = false
  category.value = -1
  select(id)
  scroll()
  nextTick(() => input.value?.focus())
}
const historyList = ref<HTMLElement>()
function outsideHistory(event: Event) {
  const target = event.target as Node
  if (!historyButton.value?.contains(target) && !historyList.value?.contains(target))
    showingHistory.value = false
}
watch(showingHistory, (open, _, cleanup) => {
  if (!open) return
  document.addEventListener('pointerdown', outsideHistory)
  document.addEventListener('focusin', outsideHistory)
  cleanup(() => {
    document.removeEventListener('pointerdown', outsideHistory)
    document.removeEventListener('focusin', outsideHistory)
  })
})
async function moveHistory(step: number) {
  showingHistory.value = true
  await nextTick()
  const buttons = Array.from(historyList.value?.querySelectorAll('button') ?? [])
  if (!buttons.length) return
  const index = buttons.findIndex((b) => b === document.activeElement)
  buttons[
    index < 0 ? (step > 0 ? 0 : buttons.length - 1) : (index + step + buttons.length) % buttons.length
  ].focus()
}
function closeHistory() {
  showingHistory.value = false
  nextTick(() => historyButton.value?.focus())
}
async function appendMessage(text: string) {
  category.value = -1
  shortcutsOpen.value = false
  if (draft.value && !draft.value.endsWith('\n')) draft.value += '\n'
  draft.value += text
  await nextTick()
  const field = input.value
  if (!field) return
  field.focus()
  field.setSelectionRange(field.value.length, field.value.length)
  field.scrollTop = field.scrollHeight
}
function focusQuestion() {
  nextTick(() => input.value?.focus())
}
function clearQuote() {
  emit('clear')
  focusQuestion()
}
defineExpose({ focusQuestion })
function scroll() {
  nextTick(() => {
    if (history.value) history.value.scrollTop = history.value.scrollHeight
  })
}
onMounted(scroll)
watch(scope, () => {
  controller?.abort()
  scroll()
})
onUnmounted(() => controller?.abort())
const shortcutsOpen = ref(false)
function quickKeys(e: KeyboardEvent) {
  if (!['ArrowDown', 'ArrowUp'].includes(e.key)) return
  const buttons = Array.from((e.currentTarget as HTMLElement).querySelectorAll('button'))
  if (!buttons.length) return
  e.preventDefault()
  const i = buttons.findIndex((b) => b === document.activeElement)
  buttons[(i + (e.key === 'ArrowDown' ? 1 : -1) + buttons.length) % buttons.length].focus()
}
watch(draft, async () => {
  await nextTick()
  const el = input.value
  if (!el) return
  el.style.height = 'auto'
  el.style.height = el.scrollHeight + 'px'
})
async function ask(previous?: Message) {
  if (pending.value || !(previous?.Question ?? draft.value).trim()) return
  const [library, doc, taskID, quoted] = previous?.Scope.split('/') ?? []
  const reference = quoted ? previous?.Sources?.[0] : undefined
  if (quoted && !reference) return s.notify('原引用已失效，请重新选取文字', true)
  const original = taskID
    ? { TaskID: taskID }
    : library
      ? { LibraryID: library }
      : doc?.includes(',')
        ? { DocumentIDs: doc.split(',') }
        : { DocumentID: doc }
  const ThreadID = previous ? previous.ThreadID : start()
  shortcutsOpen.value = false
  category.value = -1
  question.value = previous?.Question ?? draft.value
  if (!previous) draft.value = ''
  answer.value = ''
  pending.value = true
  scroll()
  controller = new AbortController()
  try {
    await stream(
      {
        ...(previous ? original : context.value),
        ThreadID,
        Text: question.value,
        Selection: previous ? reference?.Excerpt : props.selection,
        Position: previous ? reference?.Number : props.position,
      },
      controller.signal,
      (chunk) => {
        answer.value += chunk
        scroll()
      },
    )
    if (!previous) emit('clear')
  } catch (e) {
    if (!controller.signal.aborted) {
      s.error(e)
      if (!previous && !draft.value) draft.value = question.value
    }
  } finally {
    await s.load().catch(s.error)
    pending.value = false
    scroll()
  }
}
function keypress(e: KeyboardEvent) {
  if (chatSubmitShortcut(e, false)) {
    e.preventDefault()
    ask()
  }
}
async function copyAnswer(m: Message) {
  try {
    await navigator.clipboard.writeText(m.Answer)
    s.notify('已复制回答')
  } catch {
    s.notify('无法访问剪贴板，请选中文字复制', true)
  }
}
async function action(m: Message, field: string) {
  if (field === 'Delete' && !(await confirmAction('删除这条提问和回答？'))) return
  let feedback = m.Feedback
  if (field === 'Feedback') {
    feedback = (await promptText('请描述回答或引用中的问题')) || ''
    if (!feedback) return
  }
  s.run(() =>
    s.update('messages', {
      ID: m.ID,
      Feedback: feedback,
      Favorite: field === 'Favorite' ? !m.Favorite : m.Favorite,
      Delete: field === 'Delete',
    }),
  )
}
</script>
<template>
  <div class="assistant" :class="{ standalone: !task, embedded: task, welcome }">
    <div v-if="!task" class="thread-bar">
      <button v-if="!welcome" :disabled="pending" @click="openThread('')"><AddIcon />新对话</button>
      <h1 :title="active?.title">{{ welcome ? '学习助手' : active?.title || '正在生成主题…' }}</h1>
      <button
        ref="historyButton"
        class="history-trigger"
        :disabled="pending"
        :aria-expanded="showingHistory"
        aria-controls="thread-list"
        @click="showingHistory = !showingHistory"
        @keydown.down.prevent="moveHistory(1)"
        @keydown.up.prevent="moveHistory(-1)"
        @keydown.esc="closeHistory"
      >
        <HistoryIcon />对话记录
      </button>
      <div
        v-if="showingHistory"
        id="thread-list"
        ref="historyList"
        class="thread-list"
        role="group"
        aria-label="对话记录"
        @keydown.esc.stop.prevent="closeHistory"
        @keydown.down.prevent="moveHistory(1)"
        @keydown.up.prevent="moveHistory(-1)"
      >
        <p v-if="!threads.length">暂无对话记录</p>
        <button
          v-for="t in threads"
          :key="t.id"
          :aria-current="t.id === active?.id"
          @click="openThread(t.id)"
        >
          <span>{{ t.title }}</span><small
            >{{ t.last.CreatedAt.slice(0, 10) }} · {{ t.items.length }} 轮</small
          >
        </button>
      </div>
    </div>
    <h3 v-if="task" class="reader-assistant-title">学习助手</h3>
    <h2 class="slogan" v-if="welcome">今天想弄懂什么？</h2>
    <div v-if="!welcome" ref="history" class="messages">
      <article v-for="m in messages" :key="m.ID">
        <b>{{ m.Question }}</b>
        <div class="byline"><ChatIcon />LearnMind</div>
        <div class="answer-bubble">
          <p v-if="m.Answer">{{ m.Answer }}</p>
          <small v-if="m.Interrupted">{{ m.InterruptionReason || '回答中断' }}</small>
        </div>
        <details class="references" v-if="m.Sources?.length">
          <summary><BookOpenIcon />参考资料 · {{ m.Sources.length }} 条<ChevronDownIcon /></summary>
          <button
            v-for="(r, i) in m.Sources"
            :key="i"
            class="hit"
            :title="r.Excerpt"
            @click="task ? emit('locate', r) : s.cite(r.DocumentID, r.Number)"
          >
            <span>[{{ i + 1 }}] {{ r.Name }}</span>
            <small>{{ r.Heading }} · {{ r.Page ? '第 ' + r.Page + ' 页' : '第 ' + r.Number + ' 段' }}</small>
          </button>
        </details>
        <div class="row message-actions">
          <button aria-label="复制回答" title="复制回答" :disabled="!m.Answer" @click="copyAnswer(m)">
            <CopyIcon />
          </button>
          <button
            :title="m.Favorite ? '取消收藏' : '收藏'"
            :aria-label="m.Favorite ? '取消收藏' : '收藏'"
            :aria-pressed="m.Favorite"
            @click="action(m, 'Favorite')"
          >
            <StarIcon />
          </button>
          <button
            :aria-label="m.Feedback ? '已反馈' : '反馈'"
            :title="m.Feedback ? '已反馈' : '反馈'"
            @click="action(m, 'Feedback')"
          >
            <ChatIcon />
          </button>
          <button
            aria-label="重新生成"
            title="重新生成（可能产生模型费用）"
            :disabled="pending"
            @click="ask(m)"
          >
            <RefreshIcon />
          </button>
          <button class="delete-message" aria-label="删除对话" title="删除对话" @click="action(m, 'Delete')">
            <DeleteIcon />
          </button>
        </div>
      </article>
      <article v-if="pending">
        <b>{{ question }}</b>
        <div class="byline"><ChatIcon />LearnMind</div>
        <div class="answer-bubble">
          <p>{{ answer || '正在检索…' }}</p>
        </div>
      </article>
    </div>
    <div
      v-if="welcome || shortcutsOpen"
      @keydown="quickKeys"
      class="quick-messages"
      role="group"
      aria-label="快捷消息"
    >
      <button
        v-for="([label, text], i) in quickMessages"
        :aria-pressed="category === i"
        :key="label"
        type="button"
        :title="text"
        :disabled="pending"
        @click="category = category === i ? -1 : i"
      >
        {{ label }}
      </button>
    </div>
    <div v-if="selection" class="question-quote">
      <blockquote :key="selection">{{ selection }}</blockquote>
      <button type="button" aria-label="取消引用" title="取消引用" @click="clearQuote">
        <CloseIcon aria-hidden="true" />
      </button>
    </div>
    <div class="page-compose">
      <div class="attachments" v-if="!task && scope">
        <button
          v-for="item in attachments"
          :key="item.id"
          :aria-label="'移除 ' + item.label"
          :title="'移除 ' + item.label"
          :disabled="pending"
          @click="removeAttachment(item.id)"
        >
          <FolderIcon v-if="item.id.startsWith('lib:')" class="source-icon" /><FileIcon
            v-else
            class="source-icon"
          /><CloseIcon class="remove-icon" /><span>{{ item.label }}</span>
        </button>
      </div>
      <textarea ref="input" v-model="draft" placeholder="向学习助手提问…" @keydown="keypress"></textarea>
      <div class="spread">
        <div class="row">
          <button
            v-if="!welcome"
            class="quick-toggle plain"
            aria-label="快捷提问"
            title="快捷提问"
            :aria-expanded="shortcutsOpen"
            @click="shortcutsOpen = !shortcutsOpen"
          >
            <ChatIcon />
          </button>
          <MaterialPicker v-if="!task" :scope="scope" :disabled="pending" @choose="applyScope" /><small
            >Shift + Enter 换行</small
          >
        </div>
        <button v-if="pending" @click="controller?.abort()">停止生成</button
        ><button v-else class="primary send-button" :disabled="!draft.trim()" @click="ask()">
          发送<SendIcon />
        </button>
      </div>
    </div>
    <div
      v-if="(welcome || shortcutsOpen) && category >= 0"
      @keydown="quickKeys"
      class="suggestions"
      role="group"
      aria-label="快捷提示词"
    >
      <button
        v-for="example in [quickMessages[category][1], ...examples[category]]"
        :key="example"
        @click="appendMessage(example)"
      >
        {{ example }}<ArrowRightUpIcon />
      </button>
    </div>
  </div>
</template>

<style scoped>
.standalone {
  max-width: 1040px;
  margin: 0 auto;
  width: 100%;
  padding: 0 4px;
}
.reader-assistant-title {
  font-size: 19px;
  margin: 4px 0 12px;
}
.embedded.welcome {
  overflow-y: auto;
  padding: 0 4px 8px;
}
.embedded .slogan {
  font-size: 24px;
  margin: clamp(18px, 15vh, 128px) 0 14px;
}
.embedded .suggestions {
  gap: 8px;
  margin-top: 14px;
}
.embedded .suggestions button {
  font-size: 13px;
  padding: 8px 12px;
}
.embedded .page-compose .spread {
  gap: 4px;
}
.embedded .messages .row {
  flex-wrap: wrap;
}
.question-quote {
  display: flex;
  align-items: flex-start;
  flex: none;
  gap: 8px;
  margin-top: 10px;
  background: var(--wash);
  border-radius: 12px;
  padding: 8px 6px 8px 12px;
}
.question-quote blockquote {
  flex: 1;
  min-width: 0;
  margin: 3px 0;
  font-size: 13px;
  line-height: 20px;
  max-height: 80px;
  overflow: auto;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}
.question-quote button {
  flex: none;
  width: 26px;
  min-height: 26px;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--muted);
}
.question-quote button:hover {
  color: var(--brand);
  background: var(--lm-surface);
}
.question-quote button svg {
  width: 16px;
  height: 16px;
}
.thread-bar {
  position: relative;
  display: grid;
  grid-template-columns: 1fr minmax(0, 2fr) 1fr;
  align-items: center;
  gap: 8px;
  margin-bottom: 16px;
}
.thread-bar h1 {
  grid-column: 2;
  grid-row: 1;
  text-align: center;
  font-size: 19px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.thread-bar > button {
  justify-self: start;
  border-radius: 20px;
  padding: 7px 14px;
  min-height: 36px;
}
.thread-bar > .history-trigger {
  grid-column: 3;
  grid-row: 1;
  justify-self: end;
}
.welcome .thread-bar h1 {
  grid-column: 1/3;
  text-align: left;
  font-size: 24px;
}
.thread-list {
  position: absolute;
  top: calc(100% + 8px);
  right: 0;
  z-index: 10;
  width: min(360px, 100%);
  max-height: min(60dvh, 420px);
  overflow: auto;
  overscroll-behavior: contain;
  background: white;
  border: 1px solid var(--line);
  border-radius: 16px;
  box-shadow: var(--popup-shadow);
  padding: 6px;
}
.thread-list p {
  text-align: center;
  padding: 18px;
  color: var(--muted);
}
.history-trigger[aria-expanded='true'] {
  color: var(--brand);
  background: var(--wash);
  border-color: var(--control-hover);
}
.thread-list button {
  width: 100%;
  justify-content: space-between;
  gap: 14px;
  border-color: transparent;
  padding: 12px;
}
.thread-list small {
  flex: none;
}
.thread-list span {
  overflow: hidden;
  text-overflow: ellipsis;
}
.thread-list button[aria-current='true'] {
  background: var(--wash);
  color: var(--brand);
}
.slogan {
  text-align: center;
  font-size: 28px;
  letter-spacing: -0.8px;
  margin: clamp(16px, calc(26dvh - 100px), 170px) 0 26px;
}
.assistant .page-compose,
.assistant .messages,
.suggestions {
  width: min(100%, 800px);
  margin-inline: auto;
}
.assistant .page-compose {
  border-radius: var(--lm-radius-composer);
  background: var(--lm-surface);
  box-shadow:
    0 8px 28px #2534560c,
    0 2px 4px #25345605;
  flex: none;
}
.page-compose:focus-within {
  border-color: var(--brand);
  box-shadow: 0 0 0 3px var(--wash);
}
.assistant .quick-messages button[aria-pressed='true'] {
  color: var(--brand);
  background: var(--wash);
  border-color: var(--brand);
}
.suggestions {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;
  margin-top: 22px;
  padding-bottom: 22px;
}
.suggestions button {
  white-space: normal;
  text-align: left;
  border-radius: 20px;
  padding: 9px 15px;
  box-shadow: 0 2px 6px #1c234007;
  font-weight: 400;
}
.suggestions svg {
  flex: none;
  color: var(--muted);
}
.assistant .messages {
  overflow-wrap: anywhere;
  padding: 6px 8px;
}
.assistant article {
  border: 0;
}
.assistant article > b,
.answer-bubble {
  width: fit-content;
  max-width: 88%;
}
.answer-bubble {
  border-radius: 3px 18px 18px 18px;
  background: var(--wash);
  padding: 10px 15px;
  margin-bottom: 10px;
}
.answer-bubble p {
  margin: 0;
}
.answer-bubble p + small {
  margin-top: 6px;
}
.assistant article > b {
  margin-left: auto;
  border-radius: 18px 18px 3px 18px;
  background: #e8ebf3;
  color: var(--ink);
  white-space: pre-wrap;
}
.byline {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  font-weight: 650;
  margin: 22px 0 8px;
}
.byline svg {
  color: var(--brand);
  font-size: 21px;
}
.assistant article p {
  font-size: 15px;
  line-height: 1.85;
}
@container workspace (max-width:550px) {
  .thread-bar {
    grid-template-columns: auto minmax(0, 1fr) auto;
  }
  .thread-bar > button {
    padding: 6px;
    font-size: 12px;
  }
  .thread-bar h1 {
    font-size: 15px;
  }
  .slogan {
    margin-top: 32px;
  }
}

.page-compose {
  border: 1px solid var(--control-line);
  border-radius: 20px;
  padding: 10px 14px 12px;

  margin-top: 8px;
}
.page-compose textarea {
  padding: 6px;
  margin: 0 0 8px;
  min-height: 66px;
  max-height: 25vh;
  border: 0;
  outline: none;
  box-shadow: none;
  filter: none;
  resize: none;
}
.attachments {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  max-height: 84px;
  overflow: auto;
  padding: 4px;
}
.attachments button {
  min-height: 30px;
  padding: 4px 10px;
  gap: 6px;
  border-radius: 18px;
  background: #f2f4f8;
  border-color: transparent;
  font-size: 13px;
}
.attachments span {
  overflow: hidden;
  text-overflow: ellipsis;
}
.attachments svg {
  flex: none;
  color: var(--brand);
}
.attachments .remove-icon,
.attachments button:is(:hover, :focus-visible) .source-icon {
  display: none;
}
.attachments button:is(:hover, :focus-visible) .remove-icon {
  display: block;
}
@media (hover: none) {
  .attachments .source-icon {
    display: none;
  }
  .attachments .remove-icon {
    display: block;
  }
}

.quick-messages {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px 10px;
  margin: 12px 0 4px;
}
.quick-messages button {
  min-height: 36px;
  border-radius: 999px;
  padding: 7px 16px;
  font-weight: 500;
  background: #f7f8ff;
  color: #484581;
  border-color: #dfe2fa;
}
.embedded .quick-messages {
  gap: 6px;
  margin: 8px 0 2px;
}
.embedded .quick-messages button {
  min-height: 32px;
  padding: 5px 10px;
  font-size: 13px;
}
.quick-messages button:enabled:hover {
  color: var(--brand);
  background: var(--wash);
  border-color: var(--control-hover);
  box-shadow: 0 2px 6px #5047da14;
}
.quick-messages button:enabled:active {
  background: #e2e3ff;
  box-shadow: none;
}
.quick-messages button:focus-visible {
  outline: 2px solid var(--brand);
  outline-offset: 2px;
}
</style>

<style scoped>
.references summary {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--muted);
  cursor: pointer;
  margin: 0;
  padding: 6px 0;
}
.references summary::-webkit-details-marker {
  display: none;
}
.references summary svg {
  width: 16px;
  height: 16px;
}
.references[open] summary svg:last-child {
  transform: rotate(180deg);
}
.references .hit {
  padding: 8px 10px;
  border-color: var(--line);
  font-size: 13px;
  white-space: normal;
}
.references .hit :is(span, small) {
  display: block;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.message-actions button {
  width: 30px;
  min-height: 30px;
  padding: 0;
  color: var(--muted);
  border: 0;
  background: transparent;
}
.message-actions button:hover,
.message-actions button[aria-pressed='true'] {
  color: var(--brand);
  background: var(--wash);
}
.message-actions button[aria-pressed='true'] svg {
  fill: currentColor;
}
.message-actions button svg {
  width: 14px;
  height: 14px;
}
.message-actions .delete-message:hover {
  color: var(--error);
}
</style>

<style scoped>
.embedded:not(.welcome) .page-compose small {
  display: none;
}
.assistant:not(.welcome) .suggestions {
  max-height: 18vh;
  overflow: auto;
  flex: none;
  margin: 8px auto;
  padding: 2px;
}
.assistant:not(.welcome) .quick-messages {
  max-height: 15vh;
  overflow: auto;
  flex: none;
}
.quick-toggle[aria-expanded='true'] {
  color: var(--brand);
  background: var(--wash);
}
</style>
