import { ref, computed, shallowRef } from 'vue'
import type { SettingsSection } from './settings'
import { defineStore } from 'pinia'
import { api, setSession, token } from './api/client'
import type { Workspace, Generation, Task, Paper, Passage, Course, Material } from './api/types'
export function isDocumentProcessing(doc: Material) {
  return ['queued', 'parsing', 'indexing'].includes(doc.Status)
}

export const labels: Record<string, string> = {
  queued: '排队中',
  running: '生成中',
  succeeded: '已生成',
  parsing: '解析中',
  indexing: '建立索引中',
  ready: '已就绪',
  failed: '处理失败',
  canceled: '已取消',
  new: '未开始',
  learning: '学习中',
  open: '答题中',
  grading: '待评分',
  remedial: '待补习',
  completed: '已完成',
  unavailable: '来源已删除',
  graded: '已评分',
}
export const formatTime = (d: string) =>
  new Date(d).toLocaleString('zh-CN', { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
export const today = (zone: string) => new Date().toLocaleDateString('sv-SE', { timeZone: zone })
export const useWorkspace = defineStore('workspace', () => {
  const w = shallowRef<Workspace>(),
    page = ref('home'),
    focus = ref(''),
    busy = ref(''),
    notice = ref(''),
    bad = ref(false)
  const preview = ref<{ id: string; line: number }>()
  const practice = ref<{ task?: Task; course?: Course; doc?: string; concept?: string }>()
  const settingsSection = ref<SettingsSection>()
  function openSettings(section: SettingsSection) {
    settingsSection.value = section
  }
  const jobs = ref('')
  const submitting = ref(new Set<string>())
  const background = ref(new Map<string, string>())
  function generating(taskID: string) {
    return (
      submitting.value.has(taskID) ||
      w.value?.Generations.some((job) => job.TaskID === taskID && ['queued', 'running'].includes(job.Status))
    )
  }
  const jobCount = computed(
    () => w.value?.Generations.filter((j) => ['running', 'queued'].includes(j.Status)).length || 0,
  )
  const activeTask = computed(() => w.value?.Tasks.find((t) => t.ID === focus.value))
  const paper = computed(() => w.value?.Papers.find((t) => t.ID === focus.value))
  const course = (id: string) => w.value!.Courses.find((c) => c.ID === id)!
  const documentByID = (id: string) => w.value!.Documents.find((d) => d.ID === id)
  const chapter = (t: Task) => course(t.CourseID).Chapters[t.Chapter]
  const title = (t: Task) => chapter(t).Title
  const available = (t: Task) => documentByID(course(t.CourseID).DocumentID)?.Status === 'ready'
  function go(view: string, id = '') {
    settingsSection.value = undefined
    jobs.value = ''
    page.value = view
    focus.value = id
    practice.value = undefined
    preview.value = undefined
    sessionStorage.setItem('learnmind_view', JSON.stringify([view, id]))
    window.scrollTo(0, 0)
  }
  function clear() {
    setSession()
    w.value = undefined
    go('home')
  }
  let timeout: number | undefined
  function notify(msg: string, error = false) {
    clearTimeout(timeout)
    bad.value = error
    notice.value = msg
    timeout = window.setTimeout(() => (notice.value = ''), error ? 7000 : 3000)
  }
  function error(e: unknown) {
    notify(e instanceof Error ? e.message : '操作失败', true)
  }
  let sequence = 0
  async function load() {
    const seq = ++sequence,
      session = token.value
    const snapshot = await api<Workspace>('workspace')
    if (seq !== sequence || session !== token.value) return
    // A workspace poll started before a save must not roll back its version.
    if (w.value) {
      const known = new Map(w.value.Papers.map((paper) => [paper.ID, paper]))
      snapshot.Papers = snapshot.Papers.map((paper) => {
        const cached = known.get(paper.ID)
        return cached &&
          (cached.Version > paper.Version ||
            (cached.Version === paper.Version && cached.Status === 'graded' && paper.Status === 'grading'))
          ? cached
          : paper
      })
    }
    w.value = snapshot
    for (const [id, label] of background.value) {
      const job = snapshot.Generations.find((item) => item.ID === id)
      if (job && ['running', 'queued'].includes(job.Status)) continue
      background.value.delete(id)
      if (!job) continue
      if (job.Status === 'succeeded') notify(label + '已生成，可在生成任务中打开')
      else if (job.Status === 'failed') notify(job.Problem || label + '生成失败，请查看生成任务', true)
    }
  }
  async function run(action: () => Promise<void>, label = '正在保存…') {
    if (busy.value) return
    busy.value = label
    try {
      await action()
    } catch (e) {
      error(e)
    } finally {
      busy.value = ''
    }
  }
  async function update(path: string, body: unknown, msg = '') {
    await api(path, body)
    await load()
    if (msg) notify(msg)
  }
  function openTask(t: Task) {
    const p = w.value!.Papers.find((p) => p.TaskID === t.ID && ['open', 'grading'].includes(p.Status))
    if (p) go('paper', p.ID)
    else run(() => read(t), '正在打开…')
  }
  async function read(t: Task, review = false) {
    if (!available(t)) {
      notify('请先检查来源资料', true)
      return
    }
    await update('tasks/read', { ID: t.ID, Position: t.Position, Review: review })
    go('reader', t.ID)
  }
  async function enqueue(Kind: 'course' | 'paper', data: unknown, label = '') {
    const session = token.value
    const id = crypto.getRandomValues(new Uint8Array(16))
    id[6] = (id[6] & 15) | 64
    id[8] = (id[8] & 63) | 128
    const RequestID = Array.from(id, (x) => x.toString(16).padStart(2, '0'))
      .join('')
      .replace(/(.{8})(.{4})(.{4})(.{4})(.{12})/, '$1-$2-$3-$4-$5')
    const job = await api<Generation>('generations', {
      Kind,
      RequestID,
      [Kind === 'course' ? 'Course' : 'Exam']: data,
    })
    if (session !== token.value) return
    if (label) {
      background.value.set(job.ID, label)
      notify(label + '正在后台生成，可继续学习')
      await load()
      return
    }
    await load()
    practice.value = undefined
    jobs.value = job.ID
  }
  async function backgroundPaper(data: unknown, taskID = '', save?: () => Promise<void>) {
    if (taskID && generating(taskID)) return
    const session = token.value
    submitting.value.add(taskID)
    try {
      await save?.()
      if (session === token.value) await enqueue('paper', data, taskID ? '测验' : '练习')
    } catch (e) {
      if (session === token.value) error(e)
    } finally {
      submitting.value.delete(taskID)
    }
  }
  async function start(data: unknown) {
    await enqueue('paper', data)
  }
  async function draftCourse(data: unknown) {
    await enqueue('course', data)
  }
  async function passages(id: string) {
    return api<Passage[]>('documents/read', { DocumentID: id })
  }
  function cachePaper(saved: Paper) {
    if (!w.value) return
    w.value = {
      ...w.value,
      Papers: w.value.Papers.map((p) => (p.ID === saved.ID ? JSON.parse(JSON.stringify(saved)) : p)),
    }
  }
  function cite(id: string, line: number) {
    if (!documentByID(id)) {
      notify('来源已删除', true)
      return
    }
    preview.value = { id, line }
  }
  return {
    w,
    page,
    focus,
    busy,
    notice,
    bad,
    load,
    run,
    update,
    go,
    clear,
    notify,
    error,
    course,
    documentByID,
    chapter,
    title,
    available,
    read,
    openTask,
    start,
    jobs,
    jobCount,
    generating,
    backgroundPaper,
    background,
    submitting,
    draftCourse,
    settingsSection,
    openSettings,
    activeTask,
    paper,
    cachePaper,
    preview,
    passages,
    practice,
    cite,
  }
})
