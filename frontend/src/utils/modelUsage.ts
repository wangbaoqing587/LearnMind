// Adapted from the upstream project frontend/src/views/settings/ModelGovernance.vue (MIT).
import type { UsageReport, UsageCosts } from '../api/types'
import { download } from '../api/client'

const decimal = new Intl.NumberFormat('zh-CN', { maximumFractionDigits: 6, minimumFractionDigits: 2 })
export const count = (n: number | null) => (n == null ? '—' : n.toLocaleString('zh-CN'))
export function hasCost(row: UsageCosts) {
  return [row.InputCost, row.CachedInputCost, row.OutputCost, row.OtherCost].some((amount) => amount != null)
}
export function money(amount: number, priced = false) {
  if (!amount) return priced ? '¥0.00' : '—'
  return amount < 0.000001 ? '< ¥0.000001' : '¥' + decimal.format(amount)
}
export function usageSeries(report: UsageReport, interval: number) {
  const totals = new Map(report.Daily.map((row) => [row.Key, row.Tokens]))
  const start = Date.parse(report.From)
  const days = Math.round((Date.parse(report.Through) - start) / 86400000) + 1
  const date = (i: number) => new Date(start + i * 86400000).toISOString().slice(0, 10)
  const series = []
  for (let i = 0; i < days; i += interval) {
    const end = Math.min(i + interval, days)
    const bucket = (offset: number) => {
      let tokens = 0
      for (let j = i; j < end; j++) tokens += totals.get(date(j + offset)) ?? 0
      return { from: date(i + offset), through: date(end - 1 + offset), tokens }
    }
    series.push({ current: bucket(0), previous: bucket(-days) })
  }
  return series
}
type DesktopExport = { go?: { main?: { UsageExport?: { SaveTrend: (csv: string) => Promise<boolean> } } } }
export async function exportTrend(series: ReturnType<typeof usageSeries>, compare: boolean) {
  const rows = series.map(({ current: c, previous: p }) =>
    [c.from, c.through, c.tokens, ...(compare ? [p.from, p.through, p.tokens] : [])].join(','),
  )
  const header =
    '开始日期(UTC),结束日期(UTC),Token 用量' +
    (compare ? ',上一周期开始日期(UTC),上一周期结束日期(UTC),上一周期 Token 用量' : '')
  const csv = '\uFEFF' + [header, ...rows].join('\r\n') + '\r\n'
  const bridge = (window as DesktopExport).go?.main?.UsageExport
  if (bridge) return bridge.SaveTrend(csv)
  download(
    new Blob([csv], { type: 'text/csv;charset=utf-8' }),
    'LearnMind-Token-' + series[0].current.from + '-' + series.at(-1)!.current.through + '.csv',
  )
  return true
}
