<script setup lang="ts">
import { promptText, confirmAction } from '../utils/confirmation'
import { ref, computed } from 'vue'
import { useWorkspace } from '../workspace'
import { api } from '../api/client'
import type { Chapter, Course, Schedule, Plan } from '../api/types'
import { BookOpenIcon, EditIcon, RefreshIcon, TaskIcon, CalendarIcon } from '../icons'
import MoreActions from '../components/MoreActions.vue'
import Dialog from '../components/Dialog.vue'
const s = useWorkspace(),
  w = computed(() => s.w!)
const outline = ref<{ course: Course; returnFocus: () => void }>(),
  edit = ref<Course>(),
  plan = ref<Course>(),
  minutes = ref(w.value.Profile.Minutes),
  preview = ref<Schedule>()
function open(c: Course) {
  edit.value = JSON.parse(JSON.stringify(c))
  for (const ch of edit.value!.Chapters) for (const k of ch.Concepts) k.Requires ??= []
}
const initial = w.value.Courses.find((c) => c.ID === s.focus)
if (initial) open(initial)
function concept(ch: Chapter) {
  ch.Concepts.push({
    ID: 'k' + Math.random().toString(36).slice(2, 8),
    Name: '',
    Explanation: '',
    Source: ch.Start,
    Requires: [],
  })
}
function append() {
  if (!edit.value) return
  const c = edit.value
  const chapter = {
    Title: '',
    Summary: '',
    Difficulty: '基础',
    Start: c.Start,
    End: c.End,
    Minutes: 30,
    Concepts: [],
  }
  concept(chapter)
  c.Chapters.push(chapter)
}
function save(publish: boolean) {
  s.run(async () => {
    const result = await api<Course>('courses/save', { ...edit.value, Published: publish })
    await s.load()
    edit.value = undefined
    if (publish) setup(result)
    else {
      s.go('courses')
      s.notify('草稿已保存')
    }
  })
}
async function regenerate(c: Course) {
  if (!(await confirmAction('重新生成会保留现有版本，继续？'))) return
  s.run(async () => {
    await s.draftCourse({ DocumentID: c.DocumentID, Start: c.Start, End: c.End })
    edit.value = undefined
  }, '重新生成课程…')
}
function setup(c: Course) {
  minutes.value = w.value.Profile.Minutes
  preview.value = undefined
  plan.value = c
}
function generate() {
  s.run(async () => {
    preview.value = await api<Schedule>('plans/preview', { CourseID: plan.value?.ID, Minutes: minutes.value })
  })
}
function confirmPlan() {
  s.run(async () => {
    if (!preview.value) return
    await api<Plan>('plans/confirm', { ...preview.value.Plan, Date: preview.value.Tasks[0].Date })
    await s.load()
    s.go('home')
  })
}
</script>
<template>
  <header>
    <h1>我的课程</h1>
    <p>在章节中整理知识点，按自己的节奏学习。</p>
  </header>
  <div v-if="!w.Courses.length" class="card empty">
    <BookOpenIcon />
    <h2>准备好教材了吗？</h2>
    <p>去资料库选择文档或指定段落，即可生成课程草稿。</p>
  </div>
  <div class="grid course-grid">
    <article class="card course-card" v-for="c in [...w.Courses].reverse()" :key="c.ID">
      <div class="spread">
        <span class="badge">{{ c.Published ? '已确认' : '草稿' }}</span><small
          >{{ c.Chapters.length }} 章 · {{ c.Chapters.reduce((n, ch) => n + ch.Minutes, 0) }} 分钟</small
        >
      </div>
      <h2>{{ c.Title }}</h2>
      <p>{{ c.Goal }}</p>
      <div class="spread course-footer">
        <small class="grow">{{ s.documentByID(c.DocumentID)?.Name || '来源已删除' }}</small>
        <MoreActions :name="c.Title" v-slot="{ close }">
          <button role="menuitem" @click="outline = { course: c, returnFocus: close }">
            <BookOpenIcon />课程目录
          </button>
          <template v-if="s.documentByID(c.DocumentID)">
            <button role="menuitem" @click="open(c)">
              <EditIcon />{{ c.Published ? '编辑副本' : '编辑草稿' }}
            </button>
            <button role="menuitem" @click="regenerate(c)"><RefreshIcon />重新生成</button>
            <template v-if="c.Published">
              <button role="menuitem" @click="s.practice = { course: c }"><TaskIcon />章节练习</button>
              <button role="menuitem" @click="setup(c)"><CalendarIcon />制定计划</button>
            </template>
          </template></MoreActions
        >
      </div>
    </article>
  </div>
  <Dialog v-if="outline" title="课程目录" @vue:unmounted="outline.returnFocus" @close="outline = undefined">
    <h3>{{ outline.course.Title }}</h3>
    <ol class="course-outline">
      <li v-for="(ch, i) in outline.course.Chapters" :key="i">
        {{ ch.Title }}
        <small>{{ ch.Concepts.map((k) => k.Name).join(' · ') }}</small>
      </li>
    </ol>
  </Dialog>
  <Dialog
    v-if="edit"
    title="编辑课程草稿"
    wide
    @close="
      () => {
        edit = undefined
        s.go('courses')
      }
    "
  >
    <label>课程名称<input v-model="edit.Title" /></label><label>学习目标<input v-model="edit.Goal" /></label>
    <article class="card" v-for="(ch, i) in edit.Chapters" :key="i">
      <div class="spread">
        <h3>第 {{ i + 1 }} 章</h3>
        <div class="row">
          <button :disabled="!i" @click="edit.Chapters.splice(i - 1, 0, ...edit.Chapters.splice(i, 1))">
            上移</button
          ><button class="danger" @click="edit.Chapters.splice(i, 1)">移除</button>
        </div>
      </div>
      <label>章节名称<input v-model="ch.Title" /></label>
      <label>摘要<textarea v-model="ch.Summary"></textarea></label>
      <div class="row">
        <label>难度<input v-model="ch.Difficulty" /></label
        ><label>预计分钟数<input type="number" v-model.number="ch.Minutes" /></label
        ><label>首段<input type="number" v-model.number="ch.Start" /></label
        ><label>末段<input type="number" v-model.number="ch.End" /></label>
      </div>
      <h3>知识点</h3>
      <div v-for="(k, j) in ch.Concepts" :key="k.ID" class="krow">
        <label>{{ k.ID }} · 名称<input v-model="k.Name" /></label
        ><label>解释<input v-model="k.Explanation" /></label
        ><label>原文段号<input type="number" v-model.number="k.Source" /></label>
        <label
          >前置 ID（逗号分隔）<input
            :value="k.Requires.join(',')"
            @change="k.Requires = ($event.target as HTMLInputElement).value.split(/[,， ]+/).filter(Boolean)"
        /></label>
        <button class="link" @click="s.cite(edit!.DocumentID, k.Source)">核对</button>
        <button class="link danger" @click="ch.Concepts.splice(j, 1)">移除</button>
      </div>
      <button @click="concept(ch)">添加知识点</button>
    </article>
    <div class="spread">
      <button @click="append">添加章节</button>
      <div class="row">
        <button @click="save(false)">保存草稿</button
        ><button class="primary" @click="save(true)">确认课程</button>
      </div>
    </div></Dialog
  >
  <Dialog v-if="plan" title="制定学习计划" @close="plan = undefined"
    ><h3>{{ plan.Title }}</h3>
    <p>{{ plan.Goal }}</p>
    <label
      >每日学习分钟数<input
        type="number"
        min="1"
        max="1440"
        v-model.number="minutes"
        @input="preview = undefined"
    /></label>
    <button class="primary" v-if="!preview" @click="generate">预览计划</button>
    <template v-else
      ><p>预计 {{ preview.Tasks.at(-1)?.Date }} 完成 · 合格线 {{ preview.Plan.Threshold }} 分</p>
      <div class="listItem" v-for="t in preview.Tasks">
        <small>{{ t.Date }}</small><b class="grow">{{ plan.Chapters[t.Chapter].Title }}</b
        ><span :class="{ danger: t.Minutes > minutes }"
          >{{ t.Minutes }} 分钟{{ t.Minutes > minutes ? ' · 超时' : '' }}</span
        >
      </div>
      <button class="primary full" @click="confirmPlan">确认并开始计划</button></template
    ></Dialog
  >
</template>

<style scoped>
.course-grid {
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 300px), 1fr));
}
.course-card h2 {
  font-size: 16px;
  line-height: 24px;
}
.course-outline {
  padding-left: 24px;
  overflow-wrap: anywhere;
}
.course-outline li + li {
  margin-top: 16px;
}
.course-card {
  display: flex;
  flex-direction: column;
}
.course-footer {
  margin-top: auto;
  padding-top: 12px;
}
.course-footer small {
  overflow-wrap: anywhere;
}
</style>
