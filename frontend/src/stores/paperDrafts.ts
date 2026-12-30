import { defineStore } from 'pinia'
import { ref, watch } from 'vue'
import { request, token } from '../api/client'
import type { Paper, Question, Workspace } from '../api/types'
import { useWorkspace } from '../workspace'

type Answers = Paper['Answers']

async function answerRequest<T>(path: string, data: unknown): Promise<T> {
  const controller = new AbortController()
  const timeout = window.setTimeout(() => controller.abort(), 12000)
  try {
    const response = await request(path, data, controller.signal)
    return await response.json()
  } catch (error) {
    if (controller.signal.aborted) throw new Error('作答同步超时，请重试保存。')
    throw error
  } finally {
    clearTimeout(timeout)
  }
}

function sameAnswers(left: Answers, right: Answers) {
  return (
    Object.keys(left).length === Object.keys(right).length &&
    Object.keys(left).every((id) => JSON.stringify(left[id]) === JSON.stringify(right[id]))
  )
}

// Keep only pending edits across in-app navigation. A different session must
// never inherit a draft or issue a follow-up request for the previous account.
export const usePaperDrafts = defineStore('paperDrafts', () => {
  const workspace = useWorkspace()
  const pending = new Map<string, ReturnType<typeof createDraft>>()
  watch(token, () => pending.clear(), { flush: 'sync' })

  function open(initial?: Paper) {
    return (initial && pending.get(initial.ID)) || createDraft(initial)
  }

  function createDraft(initial?: Paper) {
    const session = token.value
    const paper = ref<Paper | undefined>(initial ? JSON.parse(JSON.stringify(initial)) : undefined)
    const sync = ref<'已同步' | '保存中' | '未同步'>('已同步')
    const submitting = ref(false)
    let attempted: Answers | undefined

    function choose(q: Question, i: number) {
      const current = paper.value
      if (current?.Status !== 'open' || submitting.value) return
      const a = current.Answers[q.ID] || []
      const selected =
        q.Kind === '多选' ? (a.includes(i) ? a.filter((v) => v !== i) : [...a, i].sort((x, y) => x - y)) : [i]
      // Each write owns an immutable answer snapshot. Later clicks replace it.
      current.Answers = { ...current.Answers, [q.ID]: selected }
      if (sync.value === '已同步') void save()
    }

    async function save(submit = false) {
      const current = paper.value
      if (!current || sync.value === '保存中' || session !== token.value) return
      const retry = sync.value === '未同步'
      if (!retry) submitting.value = submit
      sync.value = '保存中'
      pending.set(current.ID, draft)
      try {
        // A lost response can follow a committed write. Only advance the
        // local version when the server confirms that exact snapshot.
        if (retry) {
          const data = await answerRequest<Workspace>('workspace', {})
          if (session !== token.value) return
          const latest = data.Papers.find((item) => item.ID === current.ID)
          if (!latest || latest.Status === 'unavailable') throw new Error('试卷已不可用')
          if (latest.Status !== 'open') {
            paper.value = latest
          } else if (latest.Version !== current.Version) {
            if (
              latest.Version !== current.Version + 1 ||
              !attempted ||
              !sameAnswers(latest.Answers, attempted)
            ) {
              throw new Error('作答已在其他窗口更新，请刷新后继续')
            }
            current.Version = latest.Version
            if (current.Answers === attempted) paper.value = latest
          }
        }
        // One write at a time per paper. Coalesce rapid changes, using the
        // acknowledged version for the next write without replacing newer edits.
        while (paper.value === current) {
          attempted = current.Answers
          const saved = await answerRequest<Paper>('papers/answer', {
            ID: current.ID,
            Version: current.Version,
            Answers: attempted,
            Submit: submitting.value,
          })
          if (session !== token.value) return
          if (saved.Status !== 'open' || current.Answers === attempted) {
            paper.value = saved
          } else {
            current.Version = saved.Version
          }
        }
        workspace.cachePaper(paper.value!)
        attempted = undefined
        sync.value = '已同步'
        submitting.value = false
        pending.delete(current.ID)
        if (paper.value?.Status === 'graded') await workspace.load().catch(workspace.error)
      } catch (error) {
        if (session !== token.value) return
        sync.value = '未同步'
        workspace.error(error)
      }
    }

    const draft = { paper, sync, submitting, choose, save }
    return draft
  }

  return { open }
})
