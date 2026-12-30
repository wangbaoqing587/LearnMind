import { ref } from 'vue'
import type { Message } from './types'
export const token = ref(localStorage.getItem('learnmind_session') || '')
export function setSession(value = '') {
  token.value = value
  if (value) localStorage.setItem('learnmind_session', value)
  else localStorage.removeItem('learnmind_session')
}
export async function request(
  path: string,
  body: unknown = {},
  signal?: AbortSignal,
  method: 'POST' | 'GET' = 'POST',
) {
  const data = body instanceof FormData
  const headers: Record<string, string> = { Authorization: 'Bearer ' + token.value }
  if (method === 'POST' && !data) headers['Content-Type'] = 'application/json'
  const res = await fetch('/api/v1/' + path, {
    method,
    headers,
    signal,
    body: method === 'GET' ? undefined : data ? body : JSON.stringify(body),
  })
  if (res.status === 401) setSession()
  if (!res.ok) throw new Error((await res.json().catch(() => null))?.error || '请求失败，请检查服务连接')
  return res
}
export async function api<T = boolean>(path: string, body?: unknown): Promise<T> {
  return (await request(path, body)).json()
}
export async function stream(body: unknown, signal: AbortSignal, append: (chunk: string) => void) {
  const res = await request('assistant', body, signal)
  const reader = res.body!.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  while (true) {
    const { done, value } = await reader.read()
    buffer += decoder.decode(value, { stream: !done })
    const lines = buffer.split('\n')
    buffer = lines.pop() || ''
    for (const line of lines) {
      if (!line) continue
      const event = JSON.parse(line) as { delta?: string; error?: string; message?: Message }
      if (event.error) throw new Error(event.error)
      if (event.delta) append(event.delta)
      if (event.message) return event.message
    }
    if (done) throw new Error('回答已中断')
  }
}
export function download(file: Blob, name: string) {
  const a = document.createElement('a')
  a.href = URL.createObjectURL(file)
  a.download = name
  a.click()
  setTimeout(() => URL.revokeObjectURL(a.href), 30000)
}
export async function original(id: string) {
  const res = await fetch('/api/v1/documents/' + id + '/file', {
    headers: { Authorization: 'Bearer ' + token.value },
  })
  if (!res.ok) throw new Error('来源不可用')
  return res.blob()
}
