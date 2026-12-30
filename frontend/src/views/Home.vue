<script setup lang="ts">
import AppSelect from '../components/AppSelect.vue'
import { computed, ref } from 'vue'
import { TimeIcon, CalendarIcon, CheckCircleIcon, BookOpenIcon, ChevronRightIcon } from '../icons'
import Landscape from '../components/Landscape.vue'
import { useWorkspace, labels, today } from '../workspace'
import type { Task } from '../api/types'
const s = useWorkspace(),
  filter = ref('')
const w = computed(() => s.w!)
const date = (t: Task) => today(w.value.Plans.find((p) => p.ID === t.PlanID)!.Timezone)
const tasks = computed(() =>
  w.value.Tasks.filter(
    (t) =>
      (!filter.value || filter.value === t.PlanID) &&
      (t.Date === date(t) || (t.Date < date(t) && t.Status !== 'completed')),
  ).sort((a, b) => a.Date.localeCompare(b.Date)),
)
const current = computed(
  () =>
    tasks.value.find((t) => t.Status !== 'completed' && s.available(t)) ||
    w.value.Tasks.find((t) => t.Status !== 'completed' && s.available(t)),
)
const recent = computed(() =>
  [...w.value.Tasks]
    .filter((t) => t.Status !== 'new' && s.available(t))
    .sort((a, b) => b.UpdatedAt.localeCompare(a.UpdatedAt))
    .slice(0, 3),
)
const items = (id: string) => w.value.Tasks.filter((t) => t.PlanID === id)
const passed = (id: string) => items(id).filter((t) => t.Status === 'completed').length
const intro = computed(() =>
  !w.value.Documents.length
    ? '导入第一份教材'
    : !w.value.Courses.length
      ? '从资料创建课程'
      : !w.value.Plans.length
        ? '制定学习计划'
        : current.value
          ? s.title(current.value)
          : '已完成全部学习任务',
)
function next() {
  if (current.value) s.openTask(current.value)
  else s.go(!w.value.Courses.length ? 'library' : 'courses')
}
</script>
<template>
  <header>
    <small>{{
      new Date().toLocaleDateString('zh-CN', { month: 'long', day: 'numeric', weekday: 'long' })
    }}</small>
    <h1>你好，{{ w.Profile.Nickname }}</h1>
  </header>
  <div class="hero">
    <section>
      <b>{{ current ? '下一项学习任务' : '我的学习空间' }}</b>
      <h2>{{ intro }}</h2>
      <p v-if="current">
        {{ s.course(current.CourseID).Title }}<span class="duration"> · {{ current.Minutes }} 分钟</span>
      </p>
      <p v-else>用自己的教材创建课程，按每天可用的时间安排学习。</p>
      <button class="primary" @click="next">
        {{
          current?.Status === 'open'
            ? '继续答题'
            : current
              ? '进入学习'
              : !w.Courses.length
                ? '打开资料库'
                : '查看课程'
        }}<ChevronRightIcon aria-hidden="true" />
      </button>
    </section>
    <Landscape />
  </div>
  <section class="columns">
    <div class="task-column">
      <div class="spread column-heading">
        <h2>学习任务</h2>
        <button class="link" @click="s.go('tasks')">全部任务 <ChevronRightIcon aria-hidden="true" /></button>
      </div>
      <div class="card compact">
        <AppSelect
          v-if="w.Plans.length > 1"
          v-model="filter"
          class="plan-filter"
          label="学习计划"
          :options="[
            { value: '', label: '所有计划' },
            ...w.Plans.map((p) => ({ value: p.ID, label: p.Title + ' · ' + p.Minutes + ' 分钟 / 天' })),
          ]"
        />
        <template v-if="tasks.length">
          <button
            type="button"
            class="listItem task-row"
            @click="s.openTask(t)"
            :disabled="!s.available(t)"
            v-for="t in tasks"
            :key="t.ID"
          >
            <span class="tile" :class="{ green: t.Status === 'completed' }"
              ><CheckCircleIcon v-if="t.Status === 'completed'" /><BookOpenIcon v-else
            /></span>
            <span class="grow">
              <b class="task-title">{{ s.title(t) }}</b>
              <small class="task-meta">
                <span class="task-facts"
                  ><span>{{ t.Date }} · {{ t.Minutes }} 分钟</span>
                  <span class="task-concepts">
                    <span>{{ t.Concepts.length }} 个知识点</span>
                  </span> </span
                ><span class="task-tags">
                  <span class="badge" :class="{ warn: t.Status === 'remedial' }">{{ labels[t.Status] }}</span>
                  <span v-if="t.Date < date(t)" class="badge overdue">逾期任务</span>
                  <span v-else class="badge today">今日任务</span>
                </span>
              </small>
            </span>
            <small v-if="!s.available(t)">来源不可用</small
            ><ChevronRightIcon v-else class="task-arrow" aria-hidden="true" />
          </button>
        </template>
        <div class="empty" v-else>
          <CalendarIcon />
          <h3>{{ w.Plans.length ? '今天没有待办任务' : '还没有学习任务' }}</h3>
          <p>
            {{
              w.Plans.length
                ? '可以在全部任务中预览其他日期的安排。'
                : '确认学习计划后，每日任务会显示在这里。'
            }}
          </p>
        </div>
      </div>
      <section v-if="recent.length" class="card compact recent">
        <small class="recent-label">最近阅读</small>
        <button
          type="button"
          class="listItem task-row"
          @click="s.openTask(t)"
          v-for="t in recent"
          :key="t.ID"
        >
          <span class="grow">
            <b class="task-title">{{ s.title(t) }}</b>
            <small>{{ s.course(t.CourseID).Title }} · {{ t.Date }}</small>
          </span>
          <ChevronRightIcon class="task-arrow" aria-hidden="true" />
        </button>
      </section>
    </div>
    <div>
      <div class="spread column-heading">
        <h2>{{ w.Plans.length ? '计划进度' : '开始学习' }}</h2>
      </div>
      <div class="card" v-if="!w.Plans.length">
        <button
          class="step"
          v-for="(item, i) in [
            ['配置个人模型', 'models', w.Models.some((m) => m.Kind === 'chat' && m.Enabled)],
            ['上传学习资料', 'library', w.Documents.length],
            ['生成课程与计划', 'courses', w.Plans.length],
          ]"
          @click="item[1] === 'models' ? s.openSettings('models') : s.go(String(item[1]))"
        >
          <CheckCircleIcon v-if="item[2]" /><span v-else>0{{ i + 1 }}</span
          >{{ item[0] }}<ChevronRightIcon aria-hidden="true" />
        </button>
      </div>
      <article v-for="p in [...w.Plans].reverse()" class="card plan-card" :key="p.ID">
        <div class="grow">
          <div class="row">
            <TimeIcon /><b>{{ p.Title }}</b>
          </div>
          <progress :value="passed(p.ID)" :max="items(p.ID).length"></progress>
          <div class="spread">
            <small>已完成 {{ passed(p.ID) }} / {{ items(p.ID).length }}</small
            ><b>{{ Math.floor((passed(p.ID) * 100) / items(p.ID).length) }}%</b>
          </div>
        </div>
        <button
          type="button"
          class="plan-action plain"
          :aria-label="'查看计划 ' + p.Title"
          @click="s.go('plan', p.ID)"
        >
          <ChevronRightIcon class="task-arrow" aria-hidden="true" />
        </button>
      </article>
    </div>
  </section>
</template>

<style scoped>
header h1 {
  font-size: 28px;
  line-height: 40px;
}
.hero {
  background: linear-gradient(115deg, #eeedff, #d9e4ff);
  position: relative;
  overflow: hidden;
  border-radius: var(--lm-radius-panel);
  display: flex;
  align-items: center;
  padding: 24px 32px;
  min-height: 228px;
}
.hero section {
  width: 58%;
  z-index: 1;
}
.hero b {
  display: block;
  font-size: 13px;
  line-height: 20px;
  font-weight: 600;
  color: #4f48b5;
}
.hero h2 {
  margin: 9px 0 7px;
  color: #20265c;
  font-size: 24px;
  font-size: clamp(20px, 2.55cqi, 24px);
  line-height: 1.4;
  font-weight: 650;
  text-wrap: balance;
}
.hero p {
  margin: 0 0 20px;
  color: #555987;
  font-size: 15px;
  line-height: 1.55;
  text-wrap: pretty;
}
.duration {
  white-space: nowrap;
}
.hero button {
  padding: 10px 16px;
  gap: 8px;
}
.hero .scene {
  position: absolute;
  width: 40%;
  right: 2%;
  height: 104%;
  bottom: -2%;
}
.plan-card {
  position: relative;
  display: flex;
  align-items: center;
  gap: 12px;
  padding-right: 20px;
}
.plan-action {
  padding: 0;
  min-height: 0;
  outline: none;
}
.plan-action::after {
  content: '';
  position: absolute;
  inset: 0;
  border-radius: 15px;
}
.plan-action:focus-visible::after {
  outline: 2px solid var(--brand);
  outline-offset: 2px;
}
.plan-card:hover {
  background: #f3f3ff;
  border-color: #c6c4fa;
}
.column-heading h2 {
  margin-bottom: 2px;
}
.task-column {
  container: tasks / inline-size;
}
.task-row {
  width: 100%;
  text-align: left;
  white-space: normal;
  overflow-wrap: anywhere;
  font: inherit;
  border: 0;
  position: relative;
  border-radius: 10px;
  box-shadow: none;
  display: flex;
  align-items: center;
  flex-wrap: nowrap;
  gap: 12px;
  padding: 16px 0;
}
.task-row:not(:last-child) {
  padding-bottom: 17px;
}
.task-row:not(:last-child)::after {
  content: '';
  position: absolute;
  inset: auto 0 0;
  height: 1px;
  background: var(--line);
}
.task-row:focus-visible {
  outline: 2px solid var(--brand);
  outline-offset: 2px;
}
.task-arrow {
  flex: none;
  color: var(--brand);
  font-size: 20px;
}
.task-title {
  display: block;
  font-size: 15px;
  line-height: 1.5;
  font-weight: 600;
  text-wrap: pretty;
}
.task-column :deep(.plan-filter) {
  margin-bottom: 12px;
}
.recent .task-row {
  padding-left: 12px;
}
.recent-label {
  line-height: 20px;
  margin-top: 10px;
}
.task-meta,
.task-facts,
.task-concepts {
  display: flex;
  align-items: center;
  line-height: 20px;
  column-gap: 6px;
}
.task-meta {
  margin-top: 6px;
  flex-wrap: wrap;
  row-gap: 4px;
}
.task-facts {
  flex: 0 1 248px;
  flex-wrap: wrap;
  max-width: 100%;
}
.task-concepts {
  gap: 8px;
}
.task-concepts::before {
  content: '·';
  margin-right: -2px;
}
.task-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 6px;
}
.task-meta .overdue {
  color: var(--error);
  background: var(--error-bg);
}
.task-meta .today {
  color: var(--success);
  background: var(--success-bg);
}
.task-meta .badge {
  line-height: inherit;
  padding: 0 7px;
  font-size: 12px;
  border-radius: 5px;
  white-space: nowrap;
}
@container workspace (max-width: 675px) {
  .hero {
    padding: 24px;
    min-height: 206px;
  }
  .hero p {
    font-size: 14px;
  }
  .hero .scene {
    width: 38%;
    right: 1%;
  }
}
@container workspace (max-width: 480px) {
  .hero {
    padding: 22px 20px;
  }
  .hero section {
    width: 100%;
  }
  .hero .scene {
    width: 36%;
    max-width: 132px;
    height: 72px;
    bottom: 6px;
    right: 12px;
  }
}
@container tasks (max-width: 490px) {
  .task-row {
    gap: 10px;
  }
  .task-row .tile {
    display: none;
  }
}
@container tasks (max-width: 405px) {
  .task-facts {
    flex-basis: 100%;
  }
  .task-concepts::before {
    display: none;
  }
}
</style>
