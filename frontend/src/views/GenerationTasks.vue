<script setup lang="ts">
import { RefreshIcon, TimeIcon } from '../icons'
import { useWorkspace } from '../workspace'
import GenerationJobs from '../components/GenerationJobs.vue'

const s = useWorkspace()
</script>

<template>
  <header class="spread">
    <div>
      <h1>生成任务</h1>
      <p>最近 40 条课程和试卷生成记录。重试会再次调用个人模型，可能产生费用。</p>
    </div>
    <button @click="s.run(s.load, '正在刷新…')"><RefreshIcon />刷新</button>
  </header>
  <section v-if="s.w?.Generations.length" class="card compact">
    <GenerationJobs />
  </section>
  <section v-else class="card empty">
    <TimeIcon />
    <h2>暂无生成任务</h2>
    <p>从资料创建课程或开始测验后，可以在这里查看生成进度和历史记录。</p>
    <button @click="s.go('library')">打开资料库</button>
  </section>
</template>
