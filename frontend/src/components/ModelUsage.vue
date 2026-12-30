<script setup lang="ts">
// Adapted from the upstream project frontend/src/views/settings/ModelGovernance.vue
// (MIT). Only personal usage is exposed. See licenses/ThirdPartyNotices.txt.
import { computed, shallowRef, ref, watch, onBeforeUnmount } from 'vue'
import { CalendarIcon, RefreshIcon, WalletIcon, SwapIcon, LayersIcon } from '../icons'
import { request } from '../api/client'
import { useWorkspace } from '../workspace'
import type { UsageReport } from '../api/types'
import UsageCost from './UsageCost.vue'
import { count, money, hasCost } from '../utils/modelUsage'
import AppSelect from './AppSelect.vue'
import TokenTrend from './TokenTrend.vue'

const s = useWorkspace()
const savedBudget = computed(() => s.w!.Profile.TokenBudget)
const budget = ref<number | ''>(savedBudget.value)
const validBudget = computed(
  () => budget.value !== '' && Number.isSafeInteger(budget.value) && budget.value >= 0,
)
watch(savedBudget, (current, previous) => {
  if (budget.value === previous) budget.value = current
})
function saveBudget() {
  if (!validBudget.value || budget.value === savedBudget.value) return
  s.run(() => s.update('profile/token-budget', { TokenBudget: budget.value }, '个人 Token 预算已保存'))
}

const days = ref(30),
  model = ref(''),
  group = ref('model')
const periods = [7, 30, 90].map((value) => ({ value, label: '近 ' + value + ' 天' }))
const groups = [
  { value: 'model', label: '按模型' },
  { value: 'purpose', label: '按用途' },
]
const report = shallowRef<UsageReport>()
const busy = ref(false),
  failure = ref(false)
const models = computed(() => [
  { value: '', label: '全部模型' },
  ...(report.value?.Models ?? []).map((value) => ({ value, label: value })),
])
const quality: Record<string, string> = { estimated: '估算', reported: '服务商上报', unknown: '未知' }
const totals = computed(() => {
  const items = report.value?.Groups ?? []
  const sum = (field: 'Tokens' | 'Calls' | 'Failed' | 'Cost' | 'Unpriced' | 'Estimated' | 'Unknown') =>
    items.reduce((total, row) => total + row[field], 0)
  return {
    tokens: sum('Tokens'),
    cost: sum('Cost'),
    priced: items.some(hasCost),
    calls: sum('Calls'),
    failed: sum('Failed'),
    unpriced: sum('Unpriced'),
    estimated: sum('Estimated'),
    unknown: sum('Unknown'),
  }
})
const storage = computed(() => (s.w!.Documents.reduce((n, d) => n + d.Size, 0) / 1048576).toFixed(2))
const utc = (date: string) => new Date(date).toISOString().slice(0, 19).replace('T', ' ')
let pending: AbortController | undefined
async function load() {
  pending?.abort()
  const active = new AbortController()
  pending = active
  busy.value = true
  failure.value = false
  try {
    const res = await request(
      'models/usage',
      { Days: days.value, Model: model.value, Group: group.value },
      active.signal,
    )
    const data: UsageReport = await res.json()
    if (!active.signal.aborted) report.value = data
  } catch {
    if (!active.signal.aborted) failure.value = true
  } finally {
    if (!active.signal.aborted) busy.value = false
  }
}
watch([days, model, group], load, { immediate: true })
onBeforeUnmount(() => pending?.abort())
</script>
<template>
  <article class="usage" :aria-busy="busy">
    <div class="title-row">
      <h1>用量记录</h1>
      <button @click="load" :disabled="busy"><RefreshIcon aria-hidden="true" />刷新</button>
    </div>
    <p class="subtitle">按 UTC 统计。消费金额按调用时的模型单价估算，实际费用以服务商账单为准。</p>
    <form class="budget" @submit.prevent="saveBudget">
      <div>
        <label for="token-budget">个人 Token 预算</label>
        <small id="budget-hint"
          >所有模型的用量累计计算，不按月重置。达到上限后暂停新的模型请求。填 0 表示不限。</small
        >
      </div>
      <div class="budget-controls">
        <input
          id="token-budget"
          v-model.number="budget"
          type="number"
          inputmode="numeric"
          min="0"
          step="1"
          :max="Number.MAX_SAFE_INTEGER"
          required
          :aria-invalid="!validBudget"
          :aria-describedby="validBudget ? 'budget-hint' : 'budget-hint budget-error'"
        />
        <button class="primary" :disabled="!!s.busy || !validBudget || budget === savedBudget">
          保存预算
        </button>
        <small v-if="!validBudget" id="budget-error">请输入 0 或正整数</small>
      </div>
    </form>
    <div class="section-row">
      <h2>用量概览</h2>
      <div class="tools">
        <AppSelect v-model="days" label="统计时间" :options="periods"
          ><CalendarIcon aria-hidden="true"
        /></AppSelect>
        <AppSelect class="model-select" v-model="model" label="筛选模型" :options="models" />
      </div>
    </div>
    <div v-if="failure" role="alert" class="empty">
      用量记录加载失败，请检查连接后<button class="link" @click="load">重试</button>
    </div>
    <div v-else-if="!report" role="status" class="empty">正在加载用量记录…</div>
    <template v-else>
      <div class="metrics">
        <div class="metric">
          <div>
            <span class="symbol"><WalletIcon /></span>消费金额<span class="estimate">预估</span>
          </div>
          <strong>{{ money(totals.cost, totals.priced) }}</strong>
          <small>{{ totals.unpriced ? totals.unpriced + ' 次请求含未计价用量' : '人民币（元）' }}</small>
        </div>
        <div class="metric">
          <div>
            <span class="symbol calls"><SwapIcon /></span>请求次数
          </div>
          <strong>{{ count(totals.calls) }}</strong>
          <small
            >成功 {{ count(totals.calls - totals.failed) }} 次 · 失败 {{ count(totals.failed) }} 次</small
          >
        </div>
        <div class="metric">
          <div>
            <span class="symbol tokens"><LayersIcon /></span>Token 用量
          </div>
          <strong>{{ count(totals.tokens) }}</strong>
          <small
            >{{ totals.estimated ? '含 ' + count(totals.estimated) + ' 次估算' : '输入与输出合计'
            }}<template v-if="totals.unknown"> · {{ count(totals.unknown) }} 次来源未知</template></small
          >
        </div>
      </div>
      <TokenTrend :report="report" :disabled="busy" />
      <div class="section-row">
        <h2>用量分布</h2>
        <AppSelect label="用量分布分组" :options="groups" v-model="group" />
      </div>
      <div class="table-wrap" role="region" aria-label="用量分布表" tabindex="0">
        <table aria-label="用量分布">
          <thead>
            <tr>
              <th>{{ group === 'model' ? '模型' : '用途' }}</th>
              <th>请求次数</th>
              <th>总 Token</th>
              <th>输入 Token</th>
              <th>输出 Token</th>
              <th>预估费用</th>
              <th>失败</th>
              <th>缓存读取</th>
              <th>缓存写入</th>
              <th>估算</th>
              <th>来源未知</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in report.Groups" :key="row.Key">
              <td :title="row.Key">{{ row.Key || '—' }}</td>
              <td>{{ count(row.Calls) }}</td>
              <td>{{ count(row.Tokens) }}</td>
              <td>{{ count(row.InputTokens) }}</td>
              <td>{{ count(row.OutputTokens) }}</td>
              <td><UsageCost :row="row" /></td>
              <td>{{ count(row.Failed) }}</td>
              <td>{{ count(row.CacheRead) }}</td>
              <td>{{ count(row.CacheWrite) }}</td>
              <td>{{ count(row.Estimated) }}</td>
              <td>{{ count(row.Unknown) }}</td>
            </tr>
          </tbody>
        </table>
        <div v-if="!report.Groups.length" class="empty">所选范围内暂无用量记录</div>
      </div>
      <small class="hint"
        >点击预估费用可查看明细。输入包含缓存命中量，缓存写入按普通输入计费。未提供的数据以“—”显示。</small
      >
      <div class="section-row">
        <h2>最近 100 次请求</h2>
        <small>显示 {{ report.Recent.length }} 条</small>
      </div>
      <div class="table-wrap recent" role="region" aria-label="最近请求表" tabindex="0">
        <table aria-label="最近 100 次请求">
          <thead>
            <tr>
              <th>时间（UTC）</th>
              <th>用途</th>
              <th>模型</th>
              <th>状态</th>
              <th>用量来源</th>
              <th>总 Token</th>
              <th>预估费用</th>
              <th>耗时</th>
              <th>请求 ID</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in report.Recent" :key="row.ID">
              <td>{{ utc(row.CreatedAt) }}</td>
              <td>{{ row.Purpose }}</td>
              <td :title="row.Model">{{ row.Model }}</td>
              <td>
                <span class="state" :class="{ failed: row.Status !== 'ok' }">{{
                  row.Status === 'ok' ? '成功' : '失败'
                }}</span>
                <small v-if="row.ErrorKind">{{ row.ErrorKind }}</small>
              </td>
              <td>{{ quality[row.Quality] || '历史记录' }}</td>
              <td>{{ row.Tokens === 0 && row.Status !== 'ok' ? '—' : count(row.Tokens) }}</td>
              <td><UsageCost :row="row" /></td>
              <td>{{ count(row.Millis) }} ms</td>
              <td>{{ row.ID }}</td>
            </tr>
          </tbody>
        </table>
        <div v-if="!report.Recent.length" class="empty">所选范围内暂无请求</div>
      </div>
      <small class="hint">资料存储 {{ storage }} / 512 MB</small>
    </template>
  </article>
</template>
<style scoped>
.usage {
  font-variant-numeric: tabular-nums;
  --control-height: 34px;
  --control-radius: 9px;
}
.usage :deep(button) {
  padding: 6px 12px;
  font-size: 13px;
}
.usage :deep(.select-trigger) {
  padding: 0 11px;
  gap: 8px;
}
.title-row,
.section-row,
.tools,
.metric > div {
  display: flex;
  align-items: center;
  gap: 10px;
}
.title-row,
.section-row {
  justify-content: space-between;
  flex-wrap: wrap;
}
.title-row {
  padding-right: 20px;
}
.title-row h1 {
  font-size: 22px;
}
.subtitle {
  font-size: 13px;
  margin: 6px 0 20px;
}
.budget {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px 20px;
  padding: 14px 16px;
  border: 1px solid var(--line);
  border-radius: 13px;
}
.budget > div:first-child {
  flex: 1 1 320px;
}
.budget label {
  margin: 0 0 3px;
}
.budget-controls {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: 4px 8px;
  width: 246px;
  max-width: 100%;
}
.budget input {
  padding: 6px 10px;
  font-size: 14px;
}
#budget-error {
  grid-column: 1/-1;
  color: #b72e45;
}
.section-row {
  margin: 23px 0 12px;
}
h2 {
  font-size: 17px;
  margin: 0;
}
.tools {
  min-width: 0;
  max-width: 100%;
}
.tools :deep(.select-trigger:first-child) {
  flex: none;
}
.tools :deep(.model-select) {
  width: 175px;
}
.metrics {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}
.metric {
  padding: 15px 18px 13px;
  border: 1px solid var(--line);
  border-radius: 13px;
  background: var(--lm-canvas);
}
.metric > div {
  color: #475068;
  font-size: 14px;
  font-weight: 550;
  gap: 8px;
}
.symbol {
  width: 28px;
  height: 28px;
  display: grid;
  place-items: center;
  border-radius: 8px;
  background: #eae7ff;
  color: var(--brand);
  font-size: 18px;
}
.calls {
  background: #e3f6f1;
  color: #08795e;
}
.tokens {
  background: #e2edff;
  color: #325fc3;
}
.estimate {
  color: #6256c3;
  font-size: 12px;
  background: #eeebff;
  padding: 0 6px;
  border-radius: 5px;
}
.metric strong {
  display: block;
  margin: 8px 0 4px;
  font-size: clamp(20px, 2vw, 28px);
  font-weight: 650;
  line-height: 1.25;
  letter-spacing: -0.4px;
  overflow-wrap: anywhere;
}
.metric small,
.hint {
  font-size: 12px;
}
.hint {
  margin-top: 8px;
}
.table-wrap {
  border: 1px solid var(--line);
  border-radius: 11px;
  overflow: auto;
  max-height: 340px;
}
.recent {
  max-height: min(60vh, 540px);
}
table {
  font-size: 13px;
  width: 100%;
  border-spacing: 0;
  white-space: nowrap;
  text-align: right;
}
th,
td {
  padding: 11px 13px;
  border-bottom: 1px solid #e9ecf4;
}
th {
  position: sticky;
  top: 0;
  background: #f6f7fb;
  color: #525e77;
  font-weight: 600;
  font-size: 12px;
  z-index: 1;
}
tr:last-child td {
  border: 0;
}
th:first-child,
td:first-child,
.recent :is(th, td):nth-child(-n + 5) {
  text-align: left;
}
td:first-child,
.recent td:nth-child(3) {
  max-width: 200px;
  text-overflow: ellipsis;
  overflow: hidden;
}
td:first-child {
  font-weight: 550;
}
.recent td:first-child {
  font-weight: 400;
}
td small {
  font-size: 12px;
  max-width: 165px;
  white-space: normal;
}
tr:hover td {
  background: #f8f9fe;
}
.state {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: #08775d;
  font-size: 12px;
}
.state:before {
  content: '';
  width: 6px;
  height: 6px;
  background: currentColor;
  border-radius: 50%;
}
.state.failed {
  color: #bd394b;
}
.empty {
  text-align: center;
  color: var(--muted);
  font-size: 14px;
  padding: 30px 0;
}
@media (max-width: 1050px) {
  .metric {
    padding: 12px;
  }
  .metrics {
    gap: 8px;
  }
}
@media (max-width: 840px) {
  .title-row {
    padding-right: 0;
  }
  .title-row h1 {
    font-size: 22px;
  }
}
@media (max-width: 640px) {
  .budget {
    padding: 12px;
  }
  .budget-controls {
    width: 100%;
  }
  .metrics {
    grid-template-columns: 1fr;
  }
  .metric {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: 3px 10px;
    align-items: center;
  }
  .metric strong {
    margin: 0;
    text-align: right;
    font-size: 18px;
  }
  .metric small {
    grid-column: 1/-1;
  }
  .section-row {
    margin-top: 16px;
  }
  .metric > div {
    font-size: 13px;
    gap: 5px;
  }
  .tools {
    flex: 1 0 100%;
    gap: 6px;
  }
  .tools :deep(.model-select) {
    flex: 1;
  }
}
</style>
