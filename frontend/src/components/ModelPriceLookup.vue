<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { SearchIcon, LoadingIcon } from '../icons'
import { request } from '../api/client'
import type { ModelPrice, PriceTarget, TokenPrices } from '../api/types'
import { confirmAction } from '../utils/confirmation'
import { useWorkspace } from '../workspace'

const props = defineProps<{ target: PriceTarget; price?: ModelPrice; canSave: boolean; page?: string }>()
const emit = defineEmits<{ apply: [record: ModelPrice]; save: [record: ModelPrice] }>()
const s = useWorkspace()
const preview = shallowRef<ModelPrice>()
const failure = ref('')
const showPage = ref(false)
const pageInput = ref<HTMLInputElement>()
const pageToggle = ref<HTMLButtonElement>()
const pageURL = ref('')
const host = computed(() => (props.page ? new URL(props.page).host : ''))
async function togglePage() {
  showPage.value = !showPage.value
  reset()
  await nextTick()
  if (showPage.value) pageInput.value?.focus()
  else pageToggle.value?.focus()
}
function cleanPage() {
  try {
    const url = new URL(pageURL.value)
    if (url.protocol !== 'https:' || url.host !== host.value || url.username || url.password || url.search)
      return ''
    url.hash = ''
    return url.href
  } catch {
    return ''
  }
}
const pending = shallowRef<AbortController>()
const enabledChat = computed(() => s.w?.Models.find((m) => m.Kind === 'chat' && m.Enabled))
const sources = {
  official: '服务商官方价',
  directory: 'models.dev 参考价',
  builtin: '内置参考价',
  ai: 'AI 提取的官网价格',
}
const matching = computed(() => s.w?.ModelPrices?.find((p) => matches(p, props.target)))
function matches(p: PriceTarget, t: PriceTarget) {
  return p.Kind === t.Kind && p.Provider === t.Provider && p.Name === t.Name && p.URL === t.URL
}
function reset() {
  pending.value?.abort()
  pending.value = undefined
  preview.value = undefined
  failure.value = ''
}
watch(
  () => props.target,
  () => {
    reset()
    showPage.value = false
    pageURL.value = ''
  },
  { flush: 'sync' },
)
onBeforeUnmount(reset)

async function lookup(ai = false, specified = false) {
  let source = ''
  if (!specified) showPage.value = false
  if (specified) {
    source = cleanPage()
    if (!source) {
      failure.value = '请填写 ' + host.value + ' 的官方 HTTPS 文档链接，并去掉网址参数。'
      pageInput.value?.focus()
      return
    }
  }
  const target = props.target
  if (pending.value || !target.Name) return
  if (ai) {
    if (!enabledChat.value) {
      failure.value = '请先启用一个生成模型，再使用 AI 查价。普通查询无需调用模型。'
      return
    }
    if (
      !(await confirmAction(
        '将把模型 ID 和官方价目表片段交给已启用的生成模型「' +
          enabledChat.value.Name +
          '」核对。此次调用会记录 Token 用量，可能产生费用。继续查价？',
      )) ||
      !matches(target, props.target)
    )
      return
  }
  reset()
  const controller = new AbortController()
  pending.value = controller
  try {
    const res = await request(
      'models/price',
      { ...target, AI: ai, Page: source || undefined },
      controller.signal,
    )
    const record: ModelPrice = await res.json()
    if (controller.signal.aborted) return
    if (!matches(record, props.target)) throw Error('模型已变化，请重新查价')
    preview.value = record
    showPage.value = false
  } catch (e) {
    if (!controller.signal.aborted)
      failure.value = e instanceof Error ? e.message : '价格查询失败，请稍后重试'
  } finally {
    if (pending.value === controller) pending.value = undefined
  }
}
function show(record: ModelPrice) {
  reset()
  preview.value = record
}
function usePrice(record: ModelPrice) {
  emit('apply', record)
  reset()
}
const q = computed(() => preview.value?.Quote)
const columns = computed(() => (props.target.Kind === 'chat' ? ['输入', '缓存命中', '输出'] : ['输入']))
function amounts(r: TokenPrices) {
  return props.target.Kind === 'chat' ? [r.input, r.cache_read ?? '同输入', r.output] : [r.input]
}
function openSource(event: MouseEvent, url: string) {
  const desktop = (window as Window & { runtime?: { BrowserOpenURL?: (source: string) => void } }).runtime
  if (desktop?.BrowserOpenURL && url.startsWith('https://')) {
    event.preventDefault()
    desktop.BrowserOpenURL(url)
  }
}
function stamp(p: ModelPrice) {
  return new Date(p.CreatedAt).toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
}
</script>
<template>
  <div class="lookup">
    <div class="actions">
      <button
        type="button"
        class="query"
        :disabled="!target.Name || !target.URL || !!pending"
        @click="lookup()"
      >
        <LoadingIcon v-if="pending" class="spin" aria-hidden="true" /><SearchIcon
          v-else
          aria-hidden="true"
        />{{ pending ? '查询中…' : '查询价格' }}
      </button>
      <button
        v-if="page && !pending"
        type="button"
        class="link"
        :disabled="!target.Name || !target.URL"
        @click="lookup(true)"
      >
        AI 查价
      </button>
      <button
        v-if="page && !pending"
        type="button"
        class="link"
        ref="pageToggle"
        :aria-expanded="showPage"
        :disabled="!target.Name || !target.URL"
        @click="togglePage"
      >
        {{ showPage ? '收起指定页面' : '指定官网页面' }}
      </button>
      <button v-if="pending" type="button" class="link" @click="reset">取消查询</button>
      <button
        v-else-if="matching && matching.ID !== price?.ID"
        type="button"
        class="link"
        @click="show(matching)"
      >
        查看已存价格
      </button>
      <button v-if="price && !pending" type="button" class="link meta" @click="show(price)">
        {{ sources[price.Quote.Source] }} · {{ stamp(price) }} · 详情
      </button>
    </div>
    <div v-if="showPage" class="source-box" @keydown.esc.stop.prevent="togglePage">
      <small>粘贴 {{ host }} 的模型详情或定价链接。AI 只核对此页，可能产生费用。</small>
      <div class="source-input">
        <input
          type="text"
          inputmode="url"
          ref="pageInput"
          v-model.trim="pageURL"
          aria-label="官方定价页面链接"
          :placeholder="'https://' + host + '/'"
          autocomplete="off"
          :readonly="!!pending"
          @input="failure = ''"
          @keydown.enter.prevent="lookup(true, true)"
        />
        <button type="button" :disabled="!pageURL || !!pending" @click="lookup(true, true)">
          从此页查价
        </button>
      </div>
    </div>
    <small v-if="failure" class="error" role="alert">{{ failure }}</small>
    <section v-if="preview && q" class="quote" aria-label="价格预览" aria-live="polite">
      <div class="head">
        <strong>{{ sources[q.Source] }}</strong>
        <small>{{ stamp(preview) }}</small>
        <a
          v-if="q.SourceURL?.startsWith('https://')"
          :href="q.SourceURL"
          @click="openSource($event, q.SourceURL)"
          target="_blank"
          rel="noopener noreferrer"
          >查看来源</a
        >
        <button type="button" class="link close" @click="reset">收起</button>
      </div>
      <small class="name">{{ preview.Name }} · 每百万 Token</small>
      <table>
        <thead>
          <tr>
            <th>单价</th>
            <th v-for="c in columns" :key="c">{{ c }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="q.Currency === 'USD'">
            <th>美元</th>
            <td v-for="(n, i) in amounts(q.Original)" :key="i">{{ n }}</td>
          </tr>
          <tr>
            <th>{{ q.Peak ? '空闲（元）' : '人民币' }}</th>
            <td v-for="(n, i) in amounts(q.CNY)" :key="i">{{ n }}</td>
          </tr>
          <tr v-if="q.Peak">
            <th>高峰（元）</th>
            <td v-for="(n, i) in amounts(q.Peak)" :key="i">{{ n }}</td>
          </tr>
          <tr v-for="tier of q.Tiers" :key="tier.Above">
            <th>输入 &gt; {{ tier.Above.toLocaleString() }}（元）</th>
            <td v-for="(n, i) in amounts(tier.Rates)" :key="i">{{ n }}</td>
          </tr>
        </tbody>
      </table>
      <small v-if="q.Currency === 'USD'"
        >1 美元 ≈ {{ q.ExchangeRate }} 元 · Frankfurter {{ q.ExchangeDate }}</small
      >
      <small v-if="q.Peak"
        >北京时间周一至周五 09:00–12:00、14:00–18:00
        为高峰，中国法定节假日除外。按请求开始时间自动选价。</small
      >
      <small v-if="q.Source === 'builtin'" class="warning"
        >未取得在线单价，使用随应用发布的目录，价格可能已过期。</small
      >
      <small v-if="q.Source === 'directory'">第三方目录的文本参考价。请核对渠道、适用地区和计费条件。</small>
      <details v-if="q.Evidence" open>
        <summary>核对官网原文</summary>
        <small>{{ q.Evidence }}</small>
      </details>
      <div class="foot" v-if="preview.ID !== price?.ID">
        <small>{{ canSave ? '只更新此模型的后续费用估算。' : '填入后点击“验证并启用”保存。' }}</small>
        <button
          v-if="canSave"
          type="button"
          class="primary"
          :disabled="!!s.busy"
          @click="emit('save', preview)"
        >
          保存并采用
        </button>
        <button v-else type="button" class="primary" @click="usePrice(preview)">填入单价</button>
      </div>
    </section>
  </div>
</template>
<style scoped>
.lookup {
  margin: -4px 0 14px;
  min-width: 0;
}
.actions,
.head,
.foot {
  display: flex;
  align-items: center;
  gap: 6px 14px;
  flex-wrap: wrap;
}
.actions button,
.head button,
.foot button {
  font-size: 13px;
  min-height: 30px;
  padding-block: 4px;
}
.source-box {
  padding: 12px 14px;
  background: #f7f8fc;
  border: 1px solid var(--line);
  border-radius: 10px;
  margin-top: 8px;
}
.source-input {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  align-items: center;
  margin-top: 8px;
}
.source-input input {
  min-width: 0;
  flex: 1 1 230px;
  margin: 0;
  font-size: 13px;
}
.source-input button {
  color: var(--brand);
  font-size: 13px;
}
.actions .query {
  background: var(--wash);
  color: var(--brand);
  border-color: transparent;
  border-radius: 8px;
  padding-inline: 10px;
}
.actions .query:hover:enabled {
  border-color: var(--control-hover);
}
.actions .meta {
  color: var(--muted);
  white-space: normal;
  text-align: left;
}
.error,
.warning {
  color: #a84a16;
  margin-top: 7px;
}
.quote {
  margin-top: 9px;
  padding: 12px 15px;
  border: 1px solid #d9dcfa;
  border-radius: 12px;
  background: #f7f8ff;
  overflow-wrap: anywhere;
  font-size: 13px;
}
.head strong {
  font-size: 14px;
}
.head a {
  color: var(--brand);
  text-underline-offset: 3px;
}
.close {
  margin-left: auto;
}
.name {
  color: var(--ink);
}
.quote table {
  table-layout: fixed;
  width: 100%;
  border-collapse: collapse;
  margin: 9px 0;
  background: white;
  font-size: 13px;
  font-variant-numeric: tabular-nums;
}
.quote th,
.quote td {
  text-align: right;
  padding: 6px 8px;
  white-space: normal;
  border-bottom: 1px solid var(--line);
}
.quote th {
  font-weight: 500;
  color: #505a76;
}
.quote tr th:first-child {
  text-align: left;
}
.quote details {
  margin-top: 8px;
}
.quote summary {
  margin: 0;
  color: var(--brand);
}
.quote details small {
  white-space: pre-line;
}
.foot {
  justify-content: space-between;
  margin-top: 10px;
}
.spin {
  animation: price-spin 0.9s linear infinite;
}
@keyframes price-spin {
  to {
    transform: rotate(360deg);
  }
}
@media (max-width: 640px) {
  .quote {
    padding: 9px;
  }
  .quote th,
  .quote td {
    padding: 5px 2px;
    font-size: 12px;
  }
}
</style>
