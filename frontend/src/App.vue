<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { token, api } from './api/client'
import { isDocumentProcessing, useWorkspace } from './workspace'
import Login from './views/Login.vue'
import Schedule from './views/Schedule.vue'
import Home from './views/Home.vue'
import Library from './views/Library.vue'
import Settings from './views/Settings.vue'
import WorkspaceSidebar from './components/WorkspaceSidebar.vue'
import Courses from './views/Courses.vue'
import Reader from './views/Reader.vue'
import Exams from './views/Exams.vue'
import LearningAssistant from './views/LearningAssistant.vue'
import GenerationTasks from './views/GenerationTasks.vue'
import Brand from './components/Brand.vue'
import Preview from './components/Preview.vue'
import Practice from './components/Practice.vue'
import Dialog from './components/Dialog.vue'
import GenerationJobs from './components/GenerationJobs.vue'
const s = useWorkspace()
const view: Record<string, unknown> = {
  home: Home,
  tasks: Schedule,
  plan: Schedule,
  library: Library,
  courses: Courses,
  reader: Reader,
  exams: Exams,
  graph: Exams,
  paper: Exams,
  assistant: LearningAssistant,
  generations: GenerationTasks,
}
const ready = ref(!token.value)
let timer: number
async function init() {
  try {
    if (token.value) {
      await s.load()
      const [page, id] = JSON.parse(sessionStorage.getItem('learnmind_view') || '["home",""]')
      if (page === 'settings') {
        s.go('home')
        s.openSettings('models')
      } else if (page in view && (page !== 'reader' || s.w?.Tasks.some((t) => t.ID === id && s.available(t))))
        s.go(page, id)
    }
  } catch (e) {
    s.error(e)
  } finally {
    ready.value = true
  }
}
onMounted(() => {
  init()
  timer = window.setInterval(() => {
    if (
      token.value &&
      (s.jobCount || s.background.size || s.w?.Documents.some(isDocumentProcessing)) &&
      !s.busy
    )
      s.load().catch(s.error)
  }, 1500)
})
onUnmounted(() => clearInterval(timer))
watch(token, (v) => {
  s.background.clear()
  s.submitting.clear()
  if (!v) {
    s.w = undefined
    s.go('home')
  }
})
function logout() {
  s.run(async () => {
    await api('logout')
    s.clear()
  }, '正在退出…')
}
</script>
<template>
  <main v-if="!ready" class="splash"><Brand />正在加载…</main>
  <Login v-else-if="!token" />
  <main v-else-if="!s.w" class="splash">
    <Brand /><button @click="init">重新连接</button><button @click="s.clear()">返回登录</button>
  </main>
  <div v-else class="shell" :class="{ immersive: s.page === 'reader' }">
    <WorkspaceSidebar v-if="s.page !== 'reader'" @logout="logout" />
    <main class="body"><component :is="view[s.page]" :key="s.page + s.focus" /></main>
    <Settings v-if="s.settingsSection" />
    <Practice v-if="s.practice" />
    <Dialog v-if="s.jobs" :class="{ 'reader-jobs': s.jobs === 'all' }" title="生成任务" @close="s.jobs = ''">
      <GenerationJobs :dialog-job="s.jobs" />
    </Dialog>
    <Preview v-if="s.preview" :key="s.preview.id + s.preview.line" />
  </div>
  <Teleport v-if="!s.settingsSection" :to="'body'"
    ><div v-if="s.notice" role="status" class="toast" :class="{ bad: s.bad }" @click="s.notice = ''">
      {{ s.notice }}
    </div>
    <div v-if="s.busy" class="pending">
      <div><i></i>{{ s.busy }}</div>
    </div></Teleport
  >
</template>
