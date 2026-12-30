<script setup lang="ts">
// Layout, toggle glyph and resize interaction adapted from the upstream project
// frontend/src/components/menu.vue (MIT). See licenses/ThirdPartyNotices.txt.
import { computed } from 'vue'
import {
  PanelLeftOpenIcon,
  PanelLeftCloseIcon,
  HomeIcon,
  FolderIcon,
  BookOpenIcon,
  TaskIcon,
  TimeIcon,
  ChartBubbleIcon,
  ChatIcon,
} from '../icons'
import { useWorkspace } from '../workspace'
import { useUIStore } from '../stores/ui'
import { SIDEBAR_COLLAPSED_WIDTH, SIDEBAR_MAX_WIDTH } from '../utils/sidebarWidth'
import Brand from './Brand.vue'
import UserMenu from './UserMenu.vue'
import PanelResizeHandle from './PanelResizeHandle.vue'

defineEmits<{ logout: [] }>()
const s = useWorkspace()
const ui = useUIStore()
const toggleLabel = computed(() => (ui.sidebarCollapsed ? '展开侧边栏' : '收起侧边栏'))
const menu = [
  { id: 'home', label: '学习首页', icon: HomeIcon },
  { id: 'library', label: '学习资料', icon: FolderIcon },
  { id: 'courses', label: '我的课程', icon: BookOpenIcon },
  { id: 'exams', label: '测验记录', icon: TaskIcon },
  { id: 'graph', label: '知识图谱', icon: ChartBubbleIcon },
  { id: 'assistant', label: '学习助手', icon: ChatIcon },
  { id: 'generations', label: '生成任务', icon: TimeIcon },
]
const activeMenu = computed(() =>
  s.page === 'paper' ? 'exams' : ['tasks', 'plan'].includes(s.page) ? 'home' : s.page,
)
const visibleMenu = computed(() => {
  const examInProgress = s.page === 'paper' && s.paper?.Status !== 'graded' && !s.paper?.Practice
  return examInProgress ? menu.filter((m) => m.id !== 'assistant') : menu
})
</script>
<template>
  <aside
    class="rail"
    aria-label="侧边栏"
    :class="{ 'rail--collapsed': ui.sidebarCollapsed, 'rail--resizing': ui.sidebarResizing }"
    :style="{ '--sidebar-width': ui.sidebarDisplayWidth + 'px' }"
  >
    <div class="rail-header">
      <Brand v-if="!ui.sidebarCollapsed" />
      <button
        type="button"
        class="rail-toggle plain"
        :aria-label="toggleLabel"
        :aria-expanded="!ui.sidebarCollapsed"
        aria-controls="workspace-nav"
        :title="toggleLabel"
        @click="ui.toggleSidebar"
      >
        <PanelLeftOpenIcon v-if="ui.sidebarCollapsed" /><PanelLeftCloseIcon v-else />
      </button>
    </div>
    <nav id="workspace-nav" aria-label="一级导航">
      <button
        v-for="m in visibleMenu"
        :key="m.id"
        type="button"
        class="nav-item"
        :class="{ active: activeMenu === m.id }"
        :aria-current="activeMenu === m.id ? 'page' : undefined"
        @click="s.go(m.id)"
      >
        <component :is="m.icon" aria-hidden="true" />
        <span class="nav-label"
          >{{ m.label }}{{ m.id === 'generations' && s.jobCount ? ' · ' + s.jobCount : '' }}</span
        >
        <span v-if="m.id === 'generations' && s.jobCount" class="job-dot" aria-hidden="true" />
      </button>
    </nav>
    <UserMenu @logout="$emit('logout')" />
    <PanelResizeHandle
      edge="right"
      label="调整侧边栏宽度"
      aria-controls="workspace-nav"
      :aria-valuetext="ui.sidebarCollapsed ? '已收起' : ui.sidebarDisplayWidth + ' 像素'"
      :value="ui.sidebarDisplayWidth"
      :min="SIDEBAR_COLLAPSED_WIDTH"
      :max="SIDEBAR_MAX_WIDTH"
      @start="ui.startSidebarResize"
      @resize="ui.resizeSidebar"
      @end="ui.endSidebarResize"
    />
  </aside>
</template>
<style scoped>
.rail {
  display: flex;
  flex-direction: column;
  position: sticky;
  top: 0;
  z-index: 3;
  width: var(--sidebar-width);
  height: 100vh;
  height: 100dvh;
  flex: none;
  background: white;
  border-right: 1px solid var(--line);
  padding: 20px 12px 12px;
  transition: width 0.18s ease;
}
.rail--resizing {
  transition: none;
}
.rail-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 1px 0 8px;
  margin-bottom: 24px;
  flex: none;
  gap: 4px;
  overflow: hidden;
}
.rail-header .brand {
  font-size: 21px;
  gap: 9px;
  white-space: nowrap;
  overflow: hidden;
}
.rail-header :deep(.brand svg) {
  flex: none;
}
.rail-toggle {
  flex: none;
  width: 32px;
  height: 32px;
  color: var(--muted);
  padding: 0;
  border-radius: 8px;
}
nav {
  display: flex;
  flex-direction: column;
  gap: 4px;
  flex: 1;
  min-height: 0;
  overflow: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
}
.nav-item {
  position: relative;
  flex: none;
  justify-content: flex-start;
  gap: 8px;
  color: var(--ink);
  font-size: 14px;
  font-weight: 400;
  min-height: 36px;
  padding: 7px 12px;
  border-radius: var(--lm-radius-menu-item);
  overflow: hidden;
}
.nav-item:focus-visible,
.rail-toggle:focus-visible {
  outline-offset: -2px;
}
.nav-item.active,
.nav-item.active:enabled:hover {
  color: var(--brand);
  background: var(--wash);
  border-color: transparent;
  font-weight: 600;
}
.job-dot {
  display: none;
}
@media (min-width: 651px) {
  .rail--collapsed {
    padding: 15px 0 12px;
    align-items: center;
  }
  .rail--collapsed .rail-header {
    margin-bottom: 17px;
    padding: 0;
  }
  .rail--collapsed nav {
    width: 100%;
    align-items: center;
    gap: 8px;
    scrollbar-width: none;
  }
  .rail--collapsed nav::-webkit-scrollbar {
    display: none;
  }
  .rail--collapsed .nav-item {
    justify-content: center;
    width: 34px;
    height: 34px;
    min-height: 34px;
    padding: 0;
    gap: 0;
    border-radius: 8px;
    overflow: visible;
  }
  .rail--collapsed .nav-item svg {
    width: 21px;
    height: 21px;
  }
  .rail--collapsed .nav-label {
    position: fixed;
    left: 56px;
    border-radius: 7px;
    background: #252b47;
    color: white;
    padding: 6px 10px;
    font-size: 13px;
    font-weight: 500;
    box-shadow: 0 3px 12px #252b471a;
    pointer-events: none;
    opacity: 0;
  }
  .rail--collapsed:not(.rail--resizing) .nav-item:is(:hover, :focus-visible) .nav-label {
    opacity: 1;
    transition: opacity 0.12s ease 0.15s;
  }
  .rail--collapsed .job-dot {
    position: absolute;
    display: block;
    width: 7px;
    height: 7px;
    right: 3px;
    top: 3px;
    border-radius: 50%;
    background: var(--brand);
    box-shadow: 0 0 0 1px white;
  }
  .rail--collapsed :deep(.user-menu) {
    width: 36px;
  }
  .rail--collapsed :deep(.user-button) {
    padding: 0;
    gap: 0;
    border-radius: 50%;
    width: 36px;
    min-height: 36px;
  }
  .rail--collapsed :deep(.user-button .user-info),
  .rail--collapsed :deep(.user-button > svg) {
    display: none;
  }
  .rail--collapsed :deep(.user-avatar) {
    width: 28px;
    height: 28px;
    font-size: 13px;
  }
}
@media (min-width: 651px) and (max-height: 650px) {
  .rail {
    padding-block: 12px;
  }
  .rail-header {
    margin-bottom: 10px;
  }
  .nav-item {
    padding-block: 7px;
  }
}
@media (max-width: 650px) {
  .rail {
    width: 100%;
    height: auto;
    flex-direction: row;
    padding: 6px;
    gap: 6px;
    transition: none;
  }
  .rail-header,
  .panel-resize-handle {
    display: none;
  }
  nav {
    flex-direction: row;
    min-width: 0;
    align-items: center;
  }
  .nav-item {
    font-size: 13px;
    padding: 8px;
    gap: 4px;
  }
}
</style>
