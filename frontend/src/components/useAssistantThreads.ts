import { computed, ref, type Ref } from 'vue'
import type { Message, Workspace } from '../api/types'

function title(m: Message) {
  return m.Topic || Array.from(m.Question.trim().replace(/\s+/g, ' ')).slice(0, 24).join('')
}
function idOf(m: Message) {
  return m.ThreadID || 'legacy:' + m.Scope
}
function material(m?: Message) {
  if (!m) return ''
  const [library, doc] = m.Scope.split('/')
  return library ? 'lib:' + library : doc || ''
}
export function useAssistantThreads(
  w: Ref<Workspace>,
  scope: Ref<string>,
  draft: Ref<string>,
  reader: boolean,
) {
  const storage = 'learnmind_chat_' + w.value.UserID
  const threads = computed(() => {
    const groups = new Map<string, { id: string; title: string; last: Message; items: Message[] }>()
    if (!reader)
      for (const m of w.value.Messages) {
        if (m.Scope.split('/')[2]) continue
        const id = idOf(m)
        const group = groups.get(id) ?? { id, title: title(m), last: m, items: [] as Message[] }
        group.items.push(m)
        group.last = m
        groups.set(id, group)
      }
    return [...groups.values()].sort((a, b) => b.last.CreatedAt.localeCompare(a.last.CreatedAt))
  })
  const current = ref(reader ? '' : sessionStorage.getItem(storage) || '')
  const active = computed(() => threads.value.find((t) => t.id === current.value))
  if (!reader) {
    if (!active.value) current.value = ''
    scope.value = material(active.value?.last)
  }
  const drafts = new Map<string, { text: string; scope: string }>()
  function select(id: string) {
    if (current.value === id) return
    drafts.set(current.value, { text: draft.value, scope: scope.value })
    current.value = id
    sessionStorage.setItem(storage, id)
    draft.value = drafts.get(id)?.text ?? ''
    scope.value = drafts.get(id)?.scope ?? material(active.value?.last)
  }
  function start() {
    const changedLegacyScope =
      current.value.startsWith('legacy:') && material(active.value?.last) !== scope.value
    if (!reader && (!active.value || changedLegacyScope)) {
      current.value = Array.from(crypto.getRandomValues(new Uint8Array(16)), (b) =>
        b.toString(16).padStart(2, '0'),
      ).join('')
      sessionStorage.setItem(storage, current.value)
      drafts.delete('')
    }
    return current.value.startsWith('legacy:') ? '' : current.value
  }
  return { threads, active, select, start }
}
