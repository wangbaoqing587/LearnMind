<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronLeftIcon, CalendarIcon, BookOpenIcon } from '../icons'
import AppSelect from '../components/AppSelect.vue'
import { labels, today, useWorkspace } from '../workspace'
import type { Task } from '../api/types'

const s = useWorkspace()
const w = computed(() => s.w!)
const detail = computed(() => s.page === 'plan')
const plan = computed(() => (detail.value ? w.value.Plans.find((p) => p.ID === s.focus) : undefined))
const course = ref('')
const status = ref('')
function clearFilters() {
  course.value = ''
  status.value = ''
}
const courses = computed(() => {
  const ids = new Set(w.value.Tasks.map((t) => t.CourseID))
  return [
    { value: '', label: '全部课程' },
    ...w.value.Courses.filter((c) => ids.has(c.ID)).map((c) => ({ value: c.ID, label: c.Title })),
  ]
})
const statuses = [
  { value: '', label: '全部状态' },
  { value: 'overdue', label: '逾期' },
  ...['new', 'learning', 'open', 'grading', 'remedial', 'completed'].map((value) => ({
    value,
    label: labels[value],
  })),
]
const dates = computed(() => new Map(w.value.Plans.map((p) => [p.ID, today(p.Timezone)])))
const overdue = (t: Task) => t.Status !== 'completed' && t.Date < (dates.value.get(t.PlanID) ?? '')
const tasks = computed(() =>
  w.value.Tasks.filter((t) => {
    if (detail.value) return t.PlanID === plan.value?.ID
    return (
      (!course.value || t.CourseID === course.value) &&
      (!status.value || (status.value === 'overdue' ? overdue(t) : t.Status === status.value))
    )
  }).sort((a, b) => a.Date.localeCompare(b.Date)),
)
const completed = computed(() => tasks.value.filter((t) => t.Status === 'completed').length)
const groups = computed(() => {
  const result = new Map<string | number, Task[]>()
  for (const task of tasks.value) {
    const key = detail.value ? task.Chapter : task.Date
    const group = result.get(key)
    if (group) group.push(task)
    else result.set(key, [task])
  }
  return result
})
</script>
<template>
  <header :class="{ 'plan-header': detail }">
    <button class="link" @click="s.go('home')"><ChevronLeftIcon />返回学习首页</button>
    <h1>{{ detail ? '计划详情' : '全部任务' }}</h1>
  </header>
  <section v-if="plan" class="card summary">
    <h2>{{ plan.Title }}</h2>
    <div class="metrics">
      <div>
        <small>学习周期</small
        ><b>{{ tasks.length ? tasks[0].Date + ' 至 ' + tasks.at(-1)?.Date : '暂无安排' }}</b>
      </div>
      <div>
        <small>每日学习时长</small><b>{{ plan.Minutes }} 分钟</b>
      </div>
      <div>
        <small>预计完成日期</small><b>{{ tasks.at(-1)?.Date || '—' }}</b>
      </div>
    </div>
    <div class="spread">
      <span>已完成 {{ completed }} / {{ tasks.length }} 项任务</span
      ><b>{{ Math.floor((completed * 100) / (tasks.length || 1)) }}%</b>
    </div>
    <progress aria-label="计划进度" :max="tasks.length || 1" :value="completed" />
  </section>
  <div v-if="!detail" class="filters">
    <AppSelect label="课程" v-model="course" :options="courses" />
    <AppSelect label="任务状态" v-model="status" :options="statuses" />
    <button v-if="course || status" class="link" @click="clearFilters">清除筛选</button>
    <small>共 {{ tasks.length }} 项任务</small>
  </div>
  <h2 v-else-if="plan">章节安排</h2>
  <section class="card compact" v-for="[key, rows] in groups" :key="key">
    <div class="group">
      <BookOpenIcon v-if="detail" /><CalendarIcon v-else />
      <h3>{{ detail ? s.title(rows[0]) : key }}</h3>
      <small>{{ rows.length }} 项任务</small>
    </div>
    <div class="listItem wrap" v-for="t in rows" :key="t.ID">
      <div class="grow">
        <b>{{ detail ? t.Date : s.title(t) }}</b>
        <small
          ><template v-if="!detail">{{ s.course(t.CourseID).Title }} · </template>{{ t.Minutes }} 分钟 ·
          {{ t.Concepts.length }} 个知识点</small
        >
      </div>
      <span class="badge" :class="{ overdue: overdue(t), warn: !overdue(t) && t.Status === 'remedial' }"
        >{{ overdue(t) ? '逾期 · ' : '' }}{{ labels[t.Status] }}</span
      >
      <button :disabled="!s.available(t)" @click="s.openTask(t)">
        {{ s.available(t) ? '打开' : '来源不可用' }}
      </button>
    </div>
  </section>
  <div v-if="!tasks.length" class="empty card">
    {{ detail && !plan ? '该计划已不存在' : course || status ? '没有符合筛选条件的任务' : '暂无学习任务' }}
  </div>
</template>
<style scoped>
.plan-header {
  display: flex;
  flex-direction: row-reverse;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
header:not(.plan-header) button {
  margin-bottom: 12px;
}
.summary {
  background: var(--lm-surface);
}
.metrics,
.filters,
.group {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.metrics {
  gap: 16px 7%;
  margin: 22px 0;
}
.metrics small {
  margin-bottom: 5px;
}
.filters {
  margin-bottom: 24px;
}
.filters :deep(.select-trigger) {
  width: min(220px, 100%);
}
.filters small {
  margin-left: auto;
}
.group {
  padding: 16px 0;
  border-bottom: 1px solid var(--line);
  color: var(--brand);
}
.group h3 {
  flex: 1;
  margin: 0;
  font-size: 16px;
  overflow-wrap: anywhere;
}
.group svg {
  font-size: 20px;
}
.listItem .grow {
  flex: 1 1 180px;
  overflow-wrap: anywhere;
}
.listItem small {
  margin-top: 4px;
}
</style>
