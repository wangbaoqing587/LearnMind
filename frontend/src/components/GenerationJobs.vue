<script setup lang="ts">
import { RefreshIcon } from '../icons'
import { computed, watch } from 'vue'
import { useWorkspace, labels, formatTime } from '../workspace'
import type { Generation } from '../api/types'
import { confirmAction } from '../utils/confirmation'
import { api } from '../api/client'
const props = defineProps<{ dialogJob?: string }>()
const s = useWorkspace()
const selected = computed(() =>
  props.dialogJob && props.dialogJob !== 'all'
    ? s.w?.Generations.find((j) => j.ID === props.dialogJob)
    : undefined,
)
const jobs = computed(() => (selected.value ? [selected.value] : s.w?.Generations || []))
function open(job: Generation) {
  s.go(job.TaskType === 'course' ? 'courses' : 'paper', job.ResultID)
}
watch(
  selected,
  (job) => {
    if (job?.Status === 'succeeded') open(job)
  },
  { immediate: true },
)
async function change(job: Generation, Action: string) {
  if (
    Action === 'delete' &&
    !(await confirmAction('确定删除这条生成记录吗？只删除记录，不删除课程或试卷结果。'))
  )
    return
  s.run(async () => {
    await api('generations/action', { ID: job.ID, Action })
    await s.load()
    if (Action === 'retry' && props.dialogJob && props.dialogJob !== 'all') s.jobs = job.ID
  })
}
</script>
<template>
  <p v-if="dialogJob">
    生成时可以继续学习，稍后可在“我的课程”或“测验记录”查看结果。重试会再次调用个人模型，可能产生费用。
  </p>
  <p v-if="!jobs.length" class="callout">暂无记录。从资料库创建课程或开始测验后，可在这里查看进度。</p>
  <div v-for="job in jobs" :key="job.ID" class="job">
    <div class="spread">
      <div class="row job-title">
        <b>{{ job.TaskType === 'course' ? '课程草稿' : '试卷与复核' }} · {{ labels[job.Status] }}</b>
        <button
          v-if="['failed', 'canceled'].includes(job.Status)"
          class="retry"
          title="重试"
          aria-label="重试"
          @click="change(job, 'retry')"
        >
          <RefreshIcon aria-hidden="true" />
        </button>
      </div>
      <div class="job-actions">
        <button v-if="dialogJob && job.Status === 'succeeded'" class="primary" @click="open(job)">
          打开结果
        </button>
        <button v-else-if="['running', 'queued'].includes(job.Status)" @click="change(job, 'cancel')">
          取消生成
        </button>
        <button
          v-if="['succeeded', 'failed', 'canceled'].includes(job.Status)"
          class="delete"
          @click="change(job, 'delete')"
        >
          删除记录
        </button>
      </div>
    </div>
    <small>{{ s.documentByID(job.ScopeID)?.Name }} · {{ formatTime(job.CreatedAt) }}</small>
    <progress v-if="['running', 'queued'].includes(job.Status)" aria-label="生成中" />
    <p v-if="job.Problem" role="alert">{{ job.Problem }}</p>
  </div>
  <button v-if="selected" @click="s.jobs = ''">{{ s.jobCount ? '转到后台' : '返回' }}</button>
</template>
<style scoped>
.job {
  border-top: 1px solid var(--line);
  padding: 16px 0;
}
.job-actions {
  display: flex;
  gap: 8px;
  margin-left: auto;
}
.reader-jobs .job-actions button {
  min-height: 32px;
  padding: 5px 10px;
  font-size: 13px;
}
.reader-jobs .job > small,
.reader-jobs .job > p[role='alert'] {
  font-size: 13px;
}
.job-title {
  gap: 4px;
}
.retry {
  width: 32px;
  min-height: 32px;
  padding: 0;
  color: var(--brand);
  background: transparent;
  border-color: transparent;
}
.job:first-child {
  border-top: 0;
}
.job progress {
  width: 100%;
  height: 6px;
  accent-color: var(--brand);
  margin-top: 10px;
}
.job p {
  color: #963243;
}
.delete {
  color: #963243;
}
</style>
