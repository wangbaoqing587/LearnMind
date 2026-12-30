<script setup lang="ts">
import SettingsModalShell from '../components/SettingsModalShell.vue'
import { confirmAction } from '../utils/confirmation'
import { EditIcon } from '../icons'
import { computed, ref } from 'vue'
import ModelSettings from '../components/ModelSettings.vue'
import ModelUsage from '../components/ModelUsage.vue'
import { useWorkspace } from '../workspace'
import { api } from '../api/client'
const s = useWorkspace(),
  w = computed(() => s.w!)
const { Nickname, Avatar, Minutes, Timezone, Preference } = w.value.Profile
const profile = ref({ Nickname, Avatar, Minutes, Timezone, Preference })
const details = computed(() => [
  ['用户 ID', '账号的唯一标识', w.value.UserID],
  ['用户名', '登录时使用的用户名', w.value.Username],
  ['邮箱', '注册时使用的邮箱地址', w.value.Email],
  [
    '注册时间',
    '账号创建时间',
    new Date(w.value.RegisteredAt).toLocaleString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      hour12: false,
    }),
  ],
])
const old = ref(''),
  next = ref('')
async function credentials(remove = false) {
  if (
    remove &&
    !(await confirmAction(
      '将立即删除本人全部资料、课程、学习记录和帐号。内置本地备份保留 7 个自然日，到期后下次运行时清理，恢复时会执行删除记录。确定注销？',
    ))
  )
    return
  s.run(async () => {
    await api('profile/password', { Old: old.value, New: next.value, Remove: remove })
    s.clear()
    s.notify(remove ? '帐号已注销' : '密码已修改，请重新登录')
  })
}
const avatarInput = ref<HTMLInputElement>()
function avatar(e: Event) {
  const f = (e.target as HTMLInputElement).files?.[0]
  if (!f) return
  if (f.size > 280000) return s.notify('请选择 280 KB 以内图片', true)
  const reader = new FileReader()
  reader.onload = () => (profile.value.Avatar = String(reader.result))
  reader.readAsDataURL(f)
}
</script>
<template>
  <SettingsModalShell>
    <ModelSettings v-if="s.settingsSection === 'models'" />
    <ModelUsage v-else-if="s.settingsSection === 'usage'" />
    <form
      v-else-if="s.settingsSection === 'preferences'"
      @submit.prevent="s.run(() => s.update('profile', profile, '个人信息已保存'))"
    >
      <header>
        <h1>个人信息</h1>
        <p>查看账号基本信息，或修改登录密码。</p>
      </header>
      <div class="identity row">
        <img v-if="profile.Avatar" :src="profile.Avatar" alt="头像预览" />
        <b v-else>{{ profile.Nickname[0]?.toUpperCase() }}</b>
        <input hidden ref="avatarInput" type="file" accept="image/png,image/jpeg" @change="avatar" />
        <button type="button" @click="avatarInput?.click()">更换头像</button>
        <div>
          <strong>{{ profile.Nickname }}</strong><small>{{ w.Email }}</small>
        </div>
      </div>
      <dl class="account-details">
        <div v-for="[label, hint, value] in details" :key="label">
          <dt>
            {{ label }}<small>{{ hint }}</small>
          </dt>
          <dd>{{ value }}</dd>
        </div>
      </dl>
      <label>昵称<input required v-model="profile.Nickname" /></label
      ><label>每日学习分钟数<input type="number" min="1" max="1440" v-model.number="profile.Minutes" /></label
      ><label>时区<input v-model="profile.Timezone" /></label
      ><label
        >讲解偏好<textarea
          v-model="profile.Preference"
          placeholder="例如，多举生活中的例子"
        ></textarea></label
      ><button class="primary">保存个人信息</button>
      <dl class="account-details password-row">
        <div>
          <dt>修改密码<small>验证当前密码后可设置新密码。修改后，所有设备都需要重新登录。</small></dt>
          <dd>
            <button
              type="button"
              class="plain edit-password"
              aria-label="修改密码"
              title="修改密码"
              @click="s.openSettings('account')"
            >
              <span aria-hidden="true">••••••••</span><EditIcon aria-hidden="true" />
            </button>
          </dd>
        </div>
      </dl>
    </form>
    <article v-else-if="s.settingsSection === 'account'">
      <header>
        <h1>密码修改</h1>
        <p>{{ w.Email }}</p>
      </header>
      <label>当前密码<input type="password" v-model="old" /></label
      ><label>新密码<input type="password" v-model="next" /></label>
      <div class="spread">
        <button @click="credentials()">修改密码</button
        ><button class="danger" @click="credentials(true)">注销帐号</button>
      </div>
    </article>
  </SettingsModalShell>
</template>
<style scoped>
h1 {
  margin-bottom: 24px;
  font-size: 22px;
}
.account-details {
  margin: 0 0 22px;
  border-bottom: 1px solid var(--line);
}
.account-details > div {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 20px;
  padding: 20px 0;
}
.account-details > div + div {
  border-top: 1px solid var(--line);
}
dt {
  font-weight: 600;
}
dt small {
  display: block;
  margin-top: 5px;
  font-weight: 400;
  line-height: 1.6;
}
dd {
  margin: 0;
  min-width: 0;
  max-width: 64%;
  text-align: right;
  overflow-wrap: anywhere;
  user-select: text;
}
.edit-password {
  gap: 12px;
  padding: 0 4px;
  min-height: 28px;
  letter-spacing: 3px;
  white-space: nowrap;
}
.edit-password svg {
  font-size: 18px;
  color: var(--brand);
}
.password-row {
  margin: 28px 0 0;
  border-top: 1px solid var(--line);
  border-bottom: none;
}
@media (max-width: 640px) {
  .account-details > div {
    flex-direction: column;
    gap: 8px;
    padding: 16px 0;
  }
  dd {
    max-width: 100%;
    text-align: left;
  }
  .identity {
    flex-wrap: wrap;
  }
}
.identity {
  border-bottom: 1px solid var(--line);
  padding: 0 0 18px;
  margin-bottom: 0;
  overflow-wrap: anywhere;
}
.identity button {
  flex: none;
}
.identity img,
.identity b {
  display: grid;
  place-items: center;
  flex: none;
  width: 48px;
  height: 48px;
  border-radius: 50%;
  object-fit: cover;
  color: white;
  background: var(--brand);
  font-size: 20px;
}
</style>
