<script setup lang="ts">
// Adapted from the upstream project frontend/src/components/SettingsModalShell.vue (MIT).
// Native dialog provides modal keyboard focus for both the browser and Wails.
import { computed, onMounted, onBeforeUnmount, ref, watch } from 'vue'
import { CloseIcon } from '../icons'
import { settingsSections } from '../settings'
import { useWorkspace } from '../workspace'
import UserIdentity from './UserIdentity.vue'
const s = useWorkspace()
const tabs = settingsSections.filter((item) => item.key !== 'account')
const activeTab = computed(() => (s.settingsSection === 'account' ? 'preferences' : s.settingsSection))
const shell = ref<HTMLDialogElement>()
const content = ref<HTMLElement>()
// Native dialogs retarget backdrop clicks to the dialog. Require the press
// and release to be outside, so dragging from a field never dismisses it.
const pressedOutside = ref(false)
function outsidePanel(event: MouseEvent) {
  const rect = shell.value!.getBoundingClientRect()
  return (
    event.clientX < rect.left ||
    event.clientX >= rect.right ||
    event.clientY < rect.top ||
    event.clientY >= rect.bottom
  )
}
function dismissBackdrop(event: MouseEvent) {
  if (pressedOutside.value && outsidePanel(event)) close()
  pressedOutside.value = false
}
function close() {
  if (!s.busy) s.settingsSection = undefined
}
onMounted(() => shell.value?.showModal())
onBeforeUnmount(() => shell.value?.close())
watch(
  () => s.settingsSection,
  () => {
    if (content.value) content.value.scrollTop = 0
  },
)
</script>
<template>
  <Teleport to="body">
    <dialog
      class="settings-modal-shell"
      ref="shell"
      aria-label="个人设置"
      @cancel.prevent="close"
      @pointerdown.capture="pressedOutside = outsidePanel($event)"
      @pointercancel="pressedOutside = false"
      @click.self="dismissBackdrop"
    >
      <button class="close-btn plain" aria-label="关闭设置" :disabled="!!s.busy" @click="close">
        <CloseIcon />
      </button>
      <div class="settings-container">
        <aside class="settings-sidebar">
          <h2 class="sidebar-title">个人设置</h2>
          <nav class="settings-nav" aria-label="设置分区">
            <button
              v-for="item in tabs"
              type="button"
              :key="item.key"
              class="nav-item"
              :class="{ active: activeTab === item.key }"
              :aria-current="activeTab === item.key ? 'page' : undefined"
              @click="s.openSettings(item.key)"
            >
              <component :is="item.icon" aria-hidden="true" />{{ item.label }}
            </button>
          </nav>
          <div class="sidebar-user"><UserIdentity /></div>
        </aside>
        <div class="settings-content" ref="content">
          <div class="settings-body" :class="{ 'usage-body': s.settingsSection === 'usage' }"><slot /></div>
        </div>
      </div>
      <div v-if="s.busy" class="pending">
        <div><i></i>{{ s.busy }}</div>
      </div>
      <div v-if="s.notice" class="toast" :class="{ bad: s.bad }" role="status" @click="s.notice = ''">
        {{ s.notice }}
      </div>
    </dialog>
  </Teleport>
</template>
<style scoped>
:global(html:has(dialog.settings-modal-shell[open])) {
  overflow: hidden;
}
.settings-modal-shell {
  position: fixed;
  inset: 0;
  /* Original all-settings-overlay sizing with a 20px gutter on each edge. */
  width: 1280px;
  height: 900px;
  max-width: calc(100vw - 40px);
  max-height: calc(100vh - 40px);
  max-height: calc(100dvh - 40px);
  margin: auto;
  border-radius: 16px;
  box-shadow: var(--popup-shadow);
  padding: 0;
  overflow: hidden;
  background: white;
}
.settings-modal-shell::backdrop {
  background: rgba(0, 0, 0, 0.5);
  backdrop-filter: blur(4px);
}
.settings-container {
  display: flex;
  width: 100%;
  height: 100%;
}
.close-btn {
  position: absolute;
  right: 16px;
  top: 16px;
  z-index: 2;
  background: white;
  width: 36px;
  height: 36px;
  color: var(--muted);
}
.close-btn :deep(svg) {
  font-size: 18px;
}
.settings-sidebar {
  flex: none;
  display: flex;
  flex-direction: column;
  width: 208px;
  background: #f7f8fc;
  padding: 32px 18px 18px;
  border-right: 1px solid var(--line);
  overflow: auto;
}
.sidebar-title {
  font-size: 18px;
  margin: 0 14px 28px;
}
.settings-nav {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.nav-item {
  justify-content: flex-start;
  padding: 13px 15px;
  gap: 12px;
  border: 0;
  background: transparent;
  font-size: 14px;
  color: var(--muted);
}
.nav-item.active {
  background: var(--wash);
  color: var(--brand);
}
.nav-item :deep(svg) {
  width: 18px;
  height: 18px;
}
.sidebar-user {
  margin-top: auto;
  padding: 18px 10px 0;
  border-top: 1px solid var(--line);
  display: flex;
  align-items: center;
  gap: 10px;
}
.settings-content {
  min-width: 0;
  flex: 1;
  overflow: auto;
  overscroll-behavior: contain;
}
.settings-body {
  max-width: 900px;
  margin: 0 auto;
  padding: clamp(40px, 7vh, 78px) 64px 60px;
}
.usage-body {
  max-width: none;
  padding: 32px clamp(24px, 3.4vw, 48px) 42px;
}
@media (max-width: 840px) {
  .settings-container {
    flex-direction: column;
  }
  .settings-sidebar {
    width: 100%;
    padding: 14px;
    border: 0;
    border-bottom: 1px solid var(--line);
  }
  .sidebar-title {
    margin: 0 6px 12px;
    font-size: 18px;
  }
  .sidebar-user {
    display: none;
  }
  .settings-nav {
    flex-direction: row;
    overflow: auto;
  }
  .nav-item {
    padding: 9px 12px;
    flex: none;
    gap: 6px;
    font-size: 14px;
  }
  .settings-body {
    padding: 22px 18px;
  }
  .close-btn {
    right: 14px;
    top: 10px;
  }
}
</style>
