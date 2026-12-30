<script setup lang="ts">
// Adapted from the upstream project frontend/src/components/UserMenu.vue (MIT).
import { nextTick, onUnmounted, ref, watch } from 'vue'
import { ChevronUpIcon, LogoutIcon } from '../icons'
import { useWorkspace } from '../workspace'
import { settingsSections, type SettingsSection } from '../settings'
import UserIdentity from './UserIdentity.vue'

const s = useWorkspace()
const emit = defineEmits(['logout'])
const menuVisible = ref(false)
const trigger = ref<HTMLButtonElement>()
const panel = ref<HTMLElement>()
const placement = ref<Record<string, string>>({})

// The rail scrolls at small heights, so position the teleported panel from
// the trigger and keep it inside the viewport instead of clipping its edges.
function placeMenu() {
  const rect = trigger.value?.getBoundingClientRect()
  if (!rect) return
  const above = rect.top > window.innerHeight - rect.bottom
  const width = Math.min(268, window.innerWidth - 16)
  const left = Math.max(8, Math.min(rect.left - 4, window.innerWidth - width - 8))
  placement.value = {
    left: left + 'px',
    width: width + 'px',
    maxHeight: Math.max(0, (above ? rect.top : window.innerHeight - rect.bottom) - 16) + 'px',
    ...(above ? { bottom: window.innerHeight - rect.top + 8 + 'px' } : { top: rect.bottom + 8 + 'px' }),
  }
}
function closeMenu(restore = false) {
  menuVisible.value = false
  if (restore) trigger.value?.focus({ preventScroll: true })
}
async function toggleMenu(event?: MouseEvent) {
  if (menuVisible.value) {
    closeMenu(true)
    return
  }
  placeMenu()
  menuVisible.value = true
  if (event?.detail) return
  await nextTick()
  panel.value?.querySelector<HTMLButtonElement>('.menu-item')?.focus({ preventScroll: true })
}
function logout() {
  closeMenu(true)
  emit('logout')
}
function handleQuickNav(section: SettingsSection) {
  closeMenu(true)
  s.openSettings(section)
}
function handleOutside(event: Event) {
  const target = event.target as Node
  if (!panel.value?.contains(target) && !trigger.value?.contains(target)) closeMenu()
}
function handleKeys(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    event.preventDefault()
    closeMenu(true)
    return
  }
  if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) return
  const items = Array.from(panel.value?.querySelectorAll<HTMLButtonElement>('.menu-item') ?? [])
  if (!items.length) return
  event.preventDefault()
  const current = items.indexOf(document.activeElement as HTMLButtonElement)
  const index =
    event.key === 'Home'
      ? 0
      : event.key === 'End' || (current === -1 && event.key === 'ArrowUp')
        ? items.length - 1
        : (current + (event.key === 'ArrowUp' ? -1 : 1) + items.length) % items.length
  items[index].focus()
}
function detach() {
  document.removeEventListener('pointerdown', handleOutside, true)
  document.removeEventListener('focusin', handleOutside)
  document.removeEventListener('keydown', handleKeys)
  window.removeEventListener('resize', placeMenu)
  window.removeEventListener('scroll', placeMenu, true)
}
watch(menuVisible, (visible) => {
  if (!visible) {
    detach()
    return
  }
  document.addEventListener('pointerdown', handleOutside, true)
  document.addEventListener('focusin', handleOutside)
  document.addEventListener('keydown', handleKeys)
  window.addEventListener('resize', placeMenu)
  window.addEventListener('scroll', placeMenu, true)
})
onUnmounted(detach)
</script>
<template>
  <div class="user-menu">
    <button
      type="button"
      class="user-button"
      ref="trigger"
      aria-label="用户菜单"
      :aria-expanded="menuVisible"
      aria-controls="user-dropdown"
      @click="toggleMenu"
      @keydown.down.prevent="!menuVisible && toggleMenu()"
    >
      <UserIdentity /><ChevronUpIcon aria-hidden="true" />
    </button>
    <Teleport to="body">
      <section
        v-if="menuVisible"
        id="user-dropdown"
        class="user-dropdown"
        ref="panel"
        :style="placement"
        aria-label="用户选项"
      >
        <div class="dropdown-user-header"><UserIdentity /></div>
        <div class="menu-group">
          <button
            type="button"
            class="menu-item"
            v-for="item in settingsSections"
            :key="item.key"
            @click="handleQuickNav(item.key)"
          >
            <component :is="item.icon" aria-hidden="true" />{{ item.label }}
          </button>
        </div>
        <div class="menu-group">
          <button type="button" class="menu-item danger" @click="logout">
            <LogoutIcon aria-hidden="true" />退出登录
          </button>
        </div>
      </section>
    </Teleport>
  </div>
</template>
<style scoped>
.user-menu {
  border-top: 1px solid var(--line);
  padding-top: 12px;
  margin-top: 12px;
}
.user-button,
.dropdown-user-header {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  text-align: left;
}
.user-button {
  padding: 9px 7px;
  gap: 8px;
}
.user-button[aria-expanded='true'],
.user-button:hover {
  background: #f1f3f9;
}
.user-button > svg {
  color: var(--muted);
  flex: none;
}
.user-button[aria-expanded='true'] > svg {
  transform: rotate(180deg);
}
.user-dropdown {
  position: fixed;
  z-index: 1200;
  overflow: auto;
  overscroll-behavior: contain;
  padding: 8px;
  background: var(--lm-canvas);
  border-radius: var(--lm-radius-panel);
  box-shadow: var(--popup-shadow);
  border: 1px solid var(--line);
}
.dropdown-user-header,
.menu-group {
  background: var(--lm-surface);
  border-radius: var(--lm-radius-menu-item);
}
.dropdown-user-header {
  padding: 12px;
}
.menu-group {
  margin-top: 8px;
  padding: 4px;
}
.menu-item {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  width: 100%;
  gap: 8px;
  min-height: 34px;
  padding: 7px 10px;
  cursor: pointer;
  transition: background 0.16s;
  font-size: 14px;
  font-weight: 500;
  border: none;
  border-radius: 8px;
}
.menu-item :deep(svg) {
  width: 18px;
  height: 18px;
  color: var(--muted);
}
.menu-item.danger :deep(svg) {
  color: inherit;
}
.menu-item.danger:hover {
  background: #fff1f2;
  color: #af2640;
}
@media (max-width: 650px) {
  .user-menu {
    order: -1;
    flex: none;
    position: sticky;
    left: 0;
    background: white;
    margin: 0;
    border: 0;
    padding: 0 5px 0 0;
  }
  .user-button {
    width: auto;
    padding: 2px;
  }
  .user-button :deep(.user-info),
  .user-button > svg {
    display: none;
  }
}
</style>
