// Sidebar state adapted from the upstream project frontend/src/stores/ui.ts and
// components/menu.vue (MIT). See licenses/ThirdPartyNotices.txt.
import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import {
  clampSidebarWidth,
  SIDEBAR_COLLAPSED_WIDTH,
  SIDEBAR_COLLAPSE_THRESHOLD,
  SIDEBAR_MIN_WIDTH,
} from '../utils/sidebarWidth'

const widthKey = 'learnmind_sidebar_width'
const collapsedKey = 'learnmind_sidebar_collapsed'

export const useUIStore = defineStore('ui', () => {
  const sidebarWidth = ref(clampSidebarWidth(Number(localStorage.getItem(widthKey))))
  const sidebarCollapsed = ref(localStorage.getItem(collapsedKey) === 'true')
  const sidebarResizing = ref(false)
  const sidebarDisplayWidth = computed(() =>
    sidebarCollapsed.value ? SIDEBAR_COLLAPSED_WIDTH : sidebarWidth.value,
  )

  function persistSidebar() {
    try {
      localStorage.setItem(widthKey, String(sidebarWidth.value))
      localStorage.setItem(collapsedKey, String(sidebarCollapsed.value))
    } catch {
      // Keep resizing usable when the browser refuses preference writes.
    }
  }

  function toggleSidebar() {
    sidebarCollapsed.value = !sidebarCollapsed.value
    persistSidebar()
  }

  let startWidth = 0
  let previousExpandedWidth = 0
  function startSidebarResize() {
    startWidth = sidebarDisplayWidth.value
    previousExpandedWidth = sidebarWidth.value
    sidebarResizing.value = true
  }

  function resizeSidebar(delta: number, arrowKey: boolean) {
    const width = startWidth + delta
    if (!Number.isFinite(width)) return
    if (arrowKey && sidebarCollapsed.value && delta > 0) {
      sidebarCollapsed.value = false
    } else if (
      width < SIDEBAR_COLLAPSE_THRESHOLD ||
      (arrowKey && startWidth === SIDEBAR_MIN_WIDTH && delta < 0)
    ) {
      sidebarCollapsed.value = true
      // A slow drag crosses the minimum before collapsing. Remember the
      // width from before that gesture, not the last intermediate frame.
      sidebarWidth.value = previousExpandedWidth
    } else {
      sidebarWidth.value = clampSidebarWidth(width)
      sidebarCollapsed.value = false
    }
  }
  function endSidebarResize() {
    sidebarResizing.value = false
    persistSidebar()
  }
  return {
    sidebarCollapsed,
    sidebarResizing,
    sidebarDisplayWidth,
    toggleSidebar,
    startSidebarResize,
    resizeSidebar,
    endSidebarResize,
  }
})
