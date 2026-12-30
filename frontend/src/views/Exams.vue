<script setup lang="ts">
import { promptText, confirmAction } from '../utils/confirmation'
import KnowledgeGraph from '../components/KnowledgeGraph.vue'
import MoreActions from '../components/MoreActions.vue'
import Dialog from '../components/Dialog.vue'
import { computed, ref } from 'vue'
import { usePaperDrafts } from '../stores/paperDrafts'
import { api } from '../api/client'
import { useWorkspace, labels, formatTime } from '../workspace'
import type { Paper, Question, Concept, Course, Passage } from '../api/types'
import { BookOpenIcon, ChevronLeftIcon, TaskIcon } from '../icons'
const s = useWorkspace(),
  w = computed(() => s.w!)
const { paper: p, sync, submitting, choose, save } = usePaperDrafts().open(s.paper)
const grade = computed(() => p.value?.Status === 'graded')
const task = computed(() => w.value.Tasks.find((t) => t.ID === p.value?.TaskID))
const options = (q: Question, ids: number[]) => ids?.map((v) => q.Options[v]).join('、') || '未作答'
function correct(paper: Paper, q: Question) {
  return !q.Invalid && JSON.stringify(paper.Answers[q.ID]) === JSON.stringify(q.Correct)
}
function concepts(c: Course) {
  return Array.from(new Map(c.Chapters.flatMap((ch) => ch.Concepts.map((k) => [k.ID, k]))).values())
}
const reading = ref<{ title: string; parts: Passage[] }>()
function chaptersFor(c: Course, k: Concept) {
  return c.Chapters.flatMap((ch, index) =>
    ch.Concepts.some((item) => item.ID === k.ID)
      ? [{ index, title: '第 ' + (index + 1) + ' 章 ' + ch.Title }]
      : [],
  )
}
async function resume(c: Course, k: Concept) {
  const chapters = chaptersFor(c, k)
  const tasks = w.value.Tasks.filter(
    (t) => t.CourseID === c.ID && chapters.some((ch) => ch.index === t.Chapter),
  )
  const matches = tasks.filter((t) => t.Concepts.includes(k.ID))
  const candidates = matches.length ? matches : tasks
  const started = candidates
    .filter((t) => t.Status !== 'new')
    .sort((a, b) => Date.parse(b.UpdatedAt) - Date.parse(a.UpdatedAt))
  const target = started.find((t) => t.Status !== 'completed') ?? started[0] ?? candidates[0]
  if (target) return s.read(target)
  // 未制定计划时只读本章，不创建任务。
  const { index, title } = chapters[0]
  const chapter = c.Chapters[index]
  const parts = await s.passages(c.DocumentID)
  reading.value = { title, parts: parts.filter((p) => p.Number >= chapter.Start && p.Number <= chapter.End) }
}
function name(id: string) {
  return (
    (p.value?.CourseID && concepts(s.course(p.value.CourseID)).find((k) => k.ID === id)?.Name) || '文档综合'
  )
}
function stats(c: Course, k: Concept) {
  const exams = w.value.Papers.filter((p) => p.CourseID === c.ID && !p.Practice && p.Status === 'graded')
  const results = exams.flatMap((p) =>
    p.Questions.filter((q) => q.Concept === k.ID && !q.Invalid).map((q) => ({
      right: correct(p, q),
      paper: p,
    })),
  )
  return { total: results.length, right: results.filter((r) => r.right).length, last: results.at(-1)?.paper }
}
const unanswered = computed(
  () => p.value?.Questions.filter((q) => !p.value?.Answers[q.ID]?.length).length || 0,
)
async function submitPaper() {
  if (!p.value || sync.value !== '已同步') return
  if (
    p.value.Status === 'open' &&
    !(await confirmAction('尚有 ' + unanswered.value + ' 题未答。确认交卷后不可修改，继续？'))
  )
    return
  await save(true)
}
async function review(q: Question, feedback = false) {
  const reason = feedback ? await promptText('请说明问题。自动复核将发送题目和原文，可能产生模型费用。') : ''
  if (feedback && !reason) return
  s.run(
    async () => {
      try {
        p.value = await api<Paper>('papers/review', {
          ID: p.value!.ID,
          QuestionID: q.ID,
          Favorite: !q.Favorite,
          Feedback: reason,
        })
      } finally {
        await s.load()
        p.value = s.paper
      }
    },
    feedback ? '正在依据原文复核…' : '更新收藏…',
  )
}
</script>
<template>
  <template v-if="s.page === 'graph'"
    ><header>
      <h1>知识图谱</h1>
      <p>箭头从前置知识点指向后续知识点。选择节点查看详情，答对次数仅统计正式测验。</p>
    </header>
    <div class="empty card" v-if="!w.Courses.some((c) => c.Published)">确认课程后即可查看知识点。</div>
    <KnowledgeGraph
      v-for="c in w.Courses.filter((c) => c.Published)"
      :key="c.ID"
      :title="c.Title"
      :concepts="concepts(c)"
    >
      <template #status="{ concept: k }">
        <template v-for="v in [stats(c, k)]">{{
          v.total
            ? '答对 ' + v.right + ' / ' + v.total
            : w.Tasks.some((t) => t.CourseID === c.ID && t.Concepts.includes(k.ID) && t.Status !== 'new')
              ? '学习中'
              : '未测'
        }}</template>
      </template>
      <template #chapters="{ concept: k }">
        <small
          >所属章节 ·
          {{
            chaptersFor(c, k)
              .map((ch) => ch.title)
              .join('、')
          }}</small
        >
      </template>
      <template #actions="{ concept: k }">
        <template v-for="v in [stats(c, k)]"
          ><button v-if="v.last" @click="s.go('paper', v.last.ID)">最近成绩</button></template
        >
        <MoreActions v-if="s.documentByID(c.DocumentID)?.Status === 'ready'" :key="k.ID" :name="k.Name">
          <button role="menuitem" @click="s.run(() => resume(c, k))"><BookOpenIcon />继续学习</button>
          <button role="menuitem" @click="s.practice = { course: c, concept: k.ID }">
            <TaskIcon />专项练习
          </button>
        </MoreActions>
      </template>
    </KnowledgeGraph>
    <Dialog v-if="reading" :title="reading.title" wide @close="reading = undefined">
      <small>章节阅读 · 未制定计划，本次阅读不记录进度</small>
      <p v-for="part in reading.parts" :key="part.Number">{{ part.Text }}</p>
    </Dialog></template
  >
  <template v-else-if="!p"
    ><header>
      <h1>测验记录</h1>
      <p>查看历次成绩，继续未完成的作答。</p>
    </header>
    <div class="card empty" v-if="!w.Papers.length">
      <TaskIcon />
      <h2>暂无测验</h2>
      <button @click="s.go('courses')">去课程练习</button>
    </div>
    <div v-else class="card compact">
      <div class="listItem" v-for="item in [...w.Papers].reverse()" :key="item.ID">
        <div class="grow">
          <b>{{ item.Title }}</b><small
            >{{ formatTime(item.CreatedAt) }} · {{ item.Revisions?.length ? '已复核 · ' : ''
            }}{{ item.Practice ? '自主练习' : '第 ' + item.Attempt + ' 次正式测验' }}</small
          >
        </div>
        <div class="row exam-actions">
          <span
            v-if="item.Status === 'graded'"
            class="badge"
            :class="{ green: item.Passed, warn: !item.Passed }"
            >{{ +item.Score.toFixed(2) }} 分 · {{ item.Passed ? '合格' : '未合格' }}</span
          >
          <span v-else>{{ labels[item.Status] }}</span><button
            :disabled="item.Status === 'unavailable'"
            @click="s.go('paper', item.ID)"
          >
            打开
          </button>
        </div>
      </div>
    </div></template
  >
  <template v-else
    ><header class="spread">
      <div>
        <small
          >{{ p.Practice ? '自主练习' : '正式测验 · 第 ' + p.Attempt + ' 次' }} · {{ p.Questions.length }} 题
          · 合格线 {{ p.Threshold }} 分</small
        >
        <h1>{{ p.Title }}</h1>
      </div>
      <button aria-label="返回测验记录" title="返回测验记录" @click="s.go('exams')">
        <ChevronLeftIcon size="20px" aria-hidden="true" />
      </button>
    </header>
    <article v-if="grade" class="card">
      <div class="spread wrap">
        <div>
          <h1>{{ +p.Score.toFixed(2) }} 分 · {{ p.Passed ? '合格' : p.Practice ? '未合格' : '待补习' }}</h1>
          <p>
            答对 {{ p.Right }} / {{ p.Total }} 题 ·
            {{
              p.Practice
                ? '练习不计入任务进度'
                : task?.Status === 'completed'
                  ? '任务已完成'
                  : '根据下方错题回读原文后重测'
            }}
          </p>
        </div>
        <button class="primary" v-if="task && s.available(task)" @click="s.run(() => s.read(task!))">
          {{ task.Status === 'completed' ? '回到学习空间' : '回读与补习' }}
        </button>
      </div>
      <div class="row wrap">
        <span class="badge" v-for="id in new Set(p.Questions.map((q) => q.Concept))"
          >{{ name(id) }} · {{ p.Questions.filter((q) => q.Concept === id && correct(p!, q)).length }} /
          {{ p.Questions.filter((q) => q.Concept === id && !q.Invalid).length }}</span
        >
      </div>
      <div v-if="!p.Practice && !p.Passed && task && s.available(task)" class="callout">
        <b>建议回读与专项练习</b>
        <div
          v-for="id in new Set(
            p.Questions.filter((q) => !q.Invalid && !correct(p!, q)).map((q) => q.Concept),
          )"
          class="row wrap"
        >
          {{ name(id) }}
          <button
            v-for="line in new Set(
              p.Questions.filter((q) => q.Concept === id && !q.Invalid && !correct(p!, q)).map(
                (q) => q.Source,
              ),
            )"
            class="link"
            @click="s.cite(p.DocumentID, line)"
          >
            原文 ¶{{ line }}
          </button>
          <button @click="s.practice = { task, concept: id }">专项练习</button>
        </div>
      </div>
      <p v-for="r in p.Revisions">{{ formatTime(r.At) }} · 复核前 {{ r.Score }} 分 · {{ r.Reason }}</p>
    </article>
    <article class="card" v-for="(q, n) in p.Questions" :key="q.ID">
      <small
        >{{ n + 1 }} / {{ p.Questions.length }} · {{ q.Kind }}
        {{ grade ? (q.Invalid ? '已作废' : correct(p, q) ? '答对' : '答错') : '' }}</small
      >
      <h3>{{ q.Prompt }}</h3>
      <label v-for="(o, i) in q.Options" class="choice" :class="{ picked: p.Answers[q.ID]?.includes(i) }"
        ><input
          :disabled="p.Status !== 'open' || submitting"
          :type="q.Kind === '多选' ? 'checkbox' : 'radio'"
          :name="q.ID"
          :checked="p.Answers[q.ID]?.includes(i)"
          @change="choose(q, i)"
        />{{ String.fromCharCode(65 + i) }}. {{ o }}</label
      >
      <template v-if="grade"
        ><h3>{{ name(q.Concept) }} · {{ options(q, q.Correct) }}</h3>
        <p>你的答案为 {{ options(q, p.Answers[q.ID]) }}</p>
        <p>{{ q.Explanation }}</p>
        <button v-if="q.Quote" class="hit" @click="s.cite(p.DocumentID, q.Source)">
          ¶{{ q.Source }} · {{ q.Quote }}
        </button>
        <div class="row">
          <button class="link" @click="review(q)">{{ q.Favorite ? '取消收藏' : '收藏试题' }}</button><button
            class="link"
            :disabled="q.Invalid || !q.Quote"
            @click="review(q, true)"
          >
            {{ q.Pending ? '重新复核' : '纠错反馈' }}
          </button>
        </div></template
      >
    </article>
    <div v-if="!grade" class="spread card dock">
      <span
        >剩余 {{ unanswered }} 题 ·
        <span role="status" class="badge" :class="{ warn: sync === '未同步', green: sync === '已同步' }">{{
          sync
        }}</span></span
      ><button v-if="sync === '未同步'" @click="save()">重试保存</button
      ><button v-else class="primary" :disabled="sync !== '已同步'" @click="submitPaper">
        {{ p.Status === 'grading' ? '重试评分' : '交卷' }}
      </button>
    </div>
  </template>
</template>

<style scoped>
.exam-actions .badge {
  padding-block: 7px;
}
.exam-actions > button {
  align-self: stretch;
  min-height: 28px;
  padding-block: 0;
}
</style>
