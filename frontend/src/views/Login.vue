<script setup lang="ts">
import { ref, computed } from 'vue'
import { ChevronRightIcon } from '../icons'
import { api, setSession } from '../api/client'
import { useWorkspace } from '../workspace'
import Brand from '../components/Brand.vue'
import Landscape from '../components/Landscape.vue'
const store = useWorkspace()
const email = ref(''),
  password = ref(''),
  code = ref(location.hash.startsWith('#reset=') ? location.hash.slice(7) : '')
const mode = ref(code.value ? 'reset' : 'login'),
  local = ref(false),
  sent = ref(false)
const button = computed(() =>
  mode.value === 'register' ? '创建帐号' : mode.value === 'reset' ? '重置密码' : '登录',
)
function switchMode(v: string) {
  mode.value = v
  sent.value = local.value = false
  code.value = ''
  password.value = ''
}
function submit(send = false) {
  store.run(
    async () => {
      const action = send ? (mode.value === 'reset' ? 'forgot' : 'verify') : mode.value
      const res = await api<{ Token?: string; LocalCode?: string }>('account', {
        Action: action,
        Email: email.value,
        Code: code.value,
        Password: send ? '' : password.value,
        Timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
      })
      if (send) {
        sent.value = true
        local.value = !!res.LocalCode
        code.value = res.LocalCode || ''
        return
      }
      if (res.Token) {
        setSession(res.Token)
        await store.load()
        store.go('home')
      } else {
        switchMode('login')
        store.notify('密码已重置，请登录')
        location.hash = ''
      }
    },
    send ? '正在发送…' : '正在验证…',
  )
}
</script>
<template>
  <main class="login">
    <section class="poster">
      <Brand />
      <div>
        <h1>从一本书，<br />开始一段学习旅程。</h1>
        <p>用自己的资料，学懂每一章。</p>
      </div>
      <Landscape /><small>LEARNMIND &nbsp; / &nbsp; 智能自学平台</small>
    </section>
    <section class="entry">
      <form @submit.prevent="submit()">
        <h1>{{ mode === 'login' ? '欢迎回来' : button }}</h1>
        <p>
          {{
            mode === 'login'
              ? '登录 LearnMind，继续今天的学习。'
              : mode === 'register'
                ? '用邮箱创建你的个人学习空间。'
                : '验证邮箱后设置新密码。'
          }}
        </p>
        <label
          >邮箱<input
            type="email"
            v-model.trim="email"
            autocomplete="email"
            placeholder="name@example.com"
            required
        /></label>
        <label v-if="mode !== 'login'"
          >验证码
          <div class="row">
            <input v-model.trim="code" required placeholder="输入邮件中的验证码" /><button
              type="button"
              @click="submit(true)"
              :disabled="!email"
            >
              {{ sent ? '重新发送' : '获取验证码' }}
            </button>
          </div>
          <small v-if="sent">{{
            local ? '本机测试模式已自动填入验证码' : '已发送，验证码在 10 分钟内有效'
          }}</small></label
        >
        <div class="login-password">
          <div class="spread">
            <label for="account-password">{{ mode === 'reset' ? '新密码' : '密码' }}</label>
            <button type="button" v-if="mode === 'login'" class="link" @click="switchMode('reset')">
              忘记密码？
            </button>
          </div>
          <input
            id="account-password"
            type="password"
            v-model="password"
            :autocomplete="mode === 'login' ? 'current-password' : 'new-password'"
            required
            minlength="8"
            placeholder="至少 8 位"
          />
        </div>
        <button class="primary full">{{ button }} <ChevronRightIcon aria-hidden="true" /></button>
        <div class="center">
          {{ mode === 'login' ? '还没有帐号？' : ''
          }}<button type="button" class="link" @click="switchMode(mode === 'login' ? 'register' : 'login')">
            {{ mode === 'login' ? '注册帐号' : '返回登录' }}
          </button>
        </div>
      </form>
    </section>
  </main>
</template>

<style scoped>
.login-password {
  display: grid;
  gap: 6px;
  margin: 14px 0;
}
.login-password label {
  margin: 0;
}
</style>
