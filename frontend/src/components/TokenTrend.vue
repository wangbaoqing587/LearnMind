<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue'
import { DownloadIcon } from '../icons'
import AppSelect from './AppSelect.vue'
import type { UsageReport } from '../api/types'
import { count, usageSeries, exportTrend } from '../utils/modelUsage'
import { useWorkspace } from '../workspace'
const props = defineProps<{ report: UsageReport; disabled: boolean }>()
const s = useWorkspace()
const compare = ref(false),
  interval = ref(1),
  saving = ref(false)
const series = computed(() => usageSeries(props.report, interval.value))
const last = computed(() => series.value.length - 1)
const plot = ref<HTMLElement>()
const width = ref(550)
let observer: ResizeObserver
onMounted(() => {
  observer = new ResizeObserver(([box]) => {
    width.value = Math.max(150, box.contentRect.width)
  })
  observer.observe(plot.value!)
})
onBeforeUnmount(() => observer?.disconnect())
const active = ref(-1)
watch(series, () => (active.value = -1))
const selected = computed(() => series.value[active.value])
const peak = computed(() =>
  Math.max(...series.value.map((d) => Math.max(d.current.tokens, compare.value ? d.previous.tokens : 0))),
)
const step = computed(() => {
  const target = Math.max(1, peak.value / 4)
  const power = 10 ** Math.floor(Math.log10(target))
  return Math.ceil(target / power) * power
})
const scale = (n: number) => {
  for (const [factor, suffix] of [
    [1e9, 'B'],
    [1e6, 'M'],
    [1e3, 'K'],
  ] as const)
    if (n >= factor) return (n / factor).toLocaleString('en-US', { maximumFractionDigits: 1 }) + ' ' + suffix
  return String(n)
}
const left = 48,
  bottom = 164,
  top = 12
const span = computed(() => width.value - left - 18)
const x = (index: number) => left + span.value * (last.value ? index / last.value : 0.5)
const y = (n: number) => bottom - ((bottom - top) * n) / (4 * step.value)
const ticks = computed(() => {
  const num = Math.min(last.value + 1, Math.max(2, Math.min(8, Math.floor(span.value / 68) + 1)))
  return Array.from({ length: num }, (_, i) => (num === 1 ? 0 : Math.round((i * last.value) / (num - 1))))
})
// Monotone slopes avoid negative interpolation between zero-usage days.
function line(key: 'current' | 'previous') {
  const points = series.value.map((d, i) => ({ x: x(i), y: y(d[key].tokens) }))
  const slope = points.map((p, i) => {
    const a = p.y - (points[i - 1]?.y ?? p.y),
      b = (points[i + 1]?.y ?? p.y) - p.y
    if (i === 0) return b
    if (i === points.length - 1) return a
    return a * b > 0 ? (2 * a * b) / (a + b) : 0
  })
  let path = 'M' + points[0].x + ' ' + points[0].y
  for (let i = 1; i < points.length; i++) {
    const p = points[i - 1],
      q = points[i],
      dx = (q.x - p.x) / 3
    path += ' C' + [p.x + dx, p.y + slope[i - 1] / 3, q.x - dx, q.y - slope[i] / 3, q.x, q.y].join(' ')
  }
  return path
}
const currentPath = computed(() => line('current')),
  previousPath = computed(() => line('previous'))
function point(event: PointerEvent) {
  const px = event.clientX - plot.value!.getBoundingClientRect().left
  active.value = Math.min(last.value, Math.max(0, Math.round(((px - left) / span.value) * last.value)))
}
function range(d: { from: string; through: string }) {
  return d.from === d.through ? d.from : d.from.slice(5) + ' 至 ' + d.through.slice(5)
}
const description = computed(() =>
  selected.value
    ? range(selected.value.current) +
      ' · ' +
      count(selected.value.current.tokens) +
      ' Token' +
      (compare.value ? '，上一周期 ' + count(selected.value.previous.tokens) + ' Token' : '')
    : '',
)
async function save() {
  saving.value = true
  try {
    if (await exportTrend(series.value, compare.value)) s.notify('已导出 Token 用量趋势')
  } catch {
    s.notify('导出失败，请重试', true)
  } finally {
    saving.value = false
  }
}
</script>
<template>
  <section class="trend">
    <div class="trend-head">
      <h3>Token 用量趋势</h3>
      <div class="buttons">
        <AppSelect
          v-model="interval"
          label="统计粒度"
          :options="[
            { value: 1, label: '按天' },
            { value: 7, label: '按周' },
          ]"
        />
        <button @click="save" :disabled="saving || disabled" title="导出所选范围的趋势数据（CSV）">
          <DownloadIcon aria-hidden="true" />导出
        </button>
      </div>
    </div>
    <div class="trend-info">
      <small>{{ report.From }} 至 {{ report.Through }}</small>
      <label class="row"><input type="checkbox" v-model="compare" />上一周期</label>
    </div>
    <div
      class="plot"
      ref="plot"
      role="slider"
      tabindex="0"
      aria-label="Token 用量趋势"
      :aria-valuemin="0"
      :aria-valuemax="last"
      :aria-valuenow="active < 0 ? last : active"
      :aria-valuetext="description"
      @pointermove="point"
      @pointerdown="point"
      @pointerleave="active = -1"
      @blur="active = -1"
      @focus="active < 0 && (active = last)"
      @keydown.left.prevent="active = Math.max(0, (active < 0 ? last : active) - 1)"
      @keydown.right.prevent="active = Math.min(last, active + 1)"
      @keydown.home.prevent="active = 0"
      @keydown.end.prevent="active = last"
    >
      <svg width="100%" height="198" aria-hidden="true">
        <g v-for="i in [0, 1, 2, 3, 4]" :key="i">
          <line
            :x1="left"
            :x2="width - 18"
            :y1="y(i * step)"
            :y2="y(i * step)"
            stroke="#dce1ee"
            stroke-dasharray="4 4"
          />
          <text :x="left - 9" :y="y(i * step) + 4" text-anchor="end">{{ scale(i * step) }}</text>
        </g>
        <text v-for="i in ticks" :key="i" :x="x(i)" y="188" text-anchor="middle">
          {{ series[i].current.from.slice(5) }}
        </text>
        <path
          v-if="last"
          :d="currentPath + ' L' + x(last) + ' ' + bottom + ' H' + x(0) + ' Z'"
          fill="#615bfa"
          fill-opacity=".10"
        />
        <path
          v-if="compare"
          :d="previousPath"
          stroke="#168571"
          fill="none"
          stroke-width="2"
          stroke-dasharray="5 4"
        />
        <path :d="currentPath" stroke="#5b54ee" stroke-width="2.4" fill="none" />
        <g v-if="selected || last === 0">
          <line
            v-if="selected"
            :x1="x(active)"
            :x2="x(active)"
            :y1="top"
            :y2="bottom"
            stroke="#9da5c0"
            stroke-dasharray="3 3"
          />
          <circle
            v-if="compare"
            :cx="x(Math.max(0, active))"
            :cy="y((selected || series[0]).previous.tokens)"
            r="4.5"
            fill="#168571"
            stroke="white"
            stroke-width="2"
          />
          <circle
            :cx="x(Math.max(0, active))"
            :cy="y((selected || series[0]).current.tokens)"
            r="5"
            fill="#5b54ee"
            stroke="white"
            stroke-width="2"
          />
        </g>
      </svg>
      <div
        class="tooltip"
        v-if="selected"
        :style="{
          left: Math.min(width - 188, Math.max(0, x(active) + (x(active) > width / 2 ? -200 : 12))) + 'px',
        }"
      >
        <small>{{ range(selected.current) }}</small>Token 数 <b>{{ count(selected.current.tokens) }}</b>
        <template v-if="compare"
          ><small>{{ range(selected.previous) }}</small
          >上一周期 <b>{{ count(selected.previous.tokens) }}</b></template
        >
      </div>
      <span class="empty" v-else-if="!peak">{{
        report.Recent.length ? '暂无可用的 Token 数据' : '暂无用量记录'
      }}</span>
    </div>
    <div class="legend"><span>Token 数</span><span v-if="compare">上一周期</span></div>
  </section>
</template>
<style scoped>
.trend {
  border: 1px solid var(--line);
  border-radius: 13px;
  margin-top: 16px;
  padding: 17px 20px 12px;
}
.trend-head,
.trend-info,
.buttons,
.legend,
.legend span {
  display: flex;
  align-items: center;
  gap: 10px;
}
.trend-head,
.trend-info {
  justify-content: space-between;
  flex-wrap: wrap;
}
.trend-info {
  margin: 3px 0 12px;
  gap: 6px;
}
h3 {
  margin: 0;
}
label {
  margin: 0;
  color: var(--muted);
  font-weight: 400;
  font-size: 13px;
  gap: 6px;
  display: flex;
  align-items: center;
}
label input[type='checkbox'] {
  width: 15px;
  height: 15px;
  border-radius: 5px;
}
.plot {
  position: relative;
  touch-action: pan-y;
  cursor: crosshair;
}
svg {
  display: block;
  overflow: visible;
}
text {
  font-size: 12px;
  fill: #687590;
}
.tooltip {
  position: absolute;
  top: 18px;
  font-size: 13px;
  background: white;
  box-shadow: var(--popup-shadow);
  border: 1px solid var(--line);
  border-radius: 9px;
  width: 188px;
  max-width: 100%;
  padding: 10px 13px;
  pointer-events: none;
}
.tooltip b {
  float: right;
}
.tooltip small {
  font-size: 12px;
}
.tooltip small:not(:first-child) {
  margin-top: 5px;
}
.empty {
  position: absolute;
  top: 38%;
  left: 50%;
  transform: translateX(-50%);
  background: white;
  padding: 2px 12px;
  color: var(--muted);
  font-size: 13px;
  white-space: nowrap;
}
.legend {
  justify-content: center;
  gap: 22px;
  color: var(--muted);
  font-size: 13px;
  margin-top: 6px;
}
.legend span {
  gap: 6px;
}
.legend span:before {
  content: '';
  background: #5b54ee;
  width: 10px;
  height: 10px;
  border-radius: 3px;
}
.legend span:nth-child(2):before {
  background: #168571;
}
@media (max-width: 640px) {
  .trend {
    padding: 12px;
  }
  .trend-info {
    margin-top: 10px;
  }
  .buttons {
    gap: 6px;
  }
}
</style>
