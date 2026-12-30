<script setup lang="ts">
import { computed, ref, nextTick, onMounted, onUnmounted } from 'vue'
import { AddIcon, AttachIcon, ChevronRightIcon, CloseIcon, FileIcon, FolderIcon, SearchIcon } from '../icons'
import Dialog from './Dialog.vue'
import { useWorkspace } from '../workspace'
const props = defineProps<{ scope: string; disabled: boolean }>()
const emit = defineEmits<{ choose: [scope: string] }>()
const workspace = useWorkspace()
const root = ref<HTMLElement>(),
  trigger = ref<HTMLButtonElement>(),
  action = ref<HTMLButtonElement>()
const menu = ref(false),
  open = ref(false),
  search = ref(''),
  current = ref('')
const searchInput = ref<HTMLInputElement>()
const selected = ref<string[]>([]),
  library = ref('')
const currentName = computed(() => workspace.w!.Libraries.find((l) => l.ID === current.value)?.Name)
const selectedName = computed(() => workspace.w!.Libraries.find((l) => l.ID === library.value)?.Name)
const ready = computed(() => workspace.w!.Documents.filter((d) => d.Status === 'ready'))
const rows = computed(() => {
  const query = search.value.trim().toLowerCase()
  if (current.value)
    return ready.value
      .filter((d) => d.LibraryID === current.value)
      .map((d) => ({
        id: d.ID,
        name: d.Name + ' v' + d.Version,
        location: d.Folder || '根目录',
        date: d.UpdatedAt,
      }))
      .filter((r) => (r.name + ' ' + r.location).toLowerCase().includes(query))
      .sort((a, b) => (b.date || '').localeCompare(a.date || ''))
  const counts = new Map<string, number>()
  const checked = new Set(selected.value)
  const picks = new Map<string, number>()
  for (const d of ready.value) {
    counts.set(d.LibraryID, (counts.get(d.LibraryID) ?? 0) + 1)
    if (checked.has(d.ID)) picks.set(d.LibraryID, (picks.get(d.LibraryID) ?? 0) + 1)
  }
  return workspace
    .w!.Libraries.filter((l) => l.Name.toLowerCase().includes(query))
    .map((l) => ({
      id: l.ID,
      name: l.Name,
      date: l.UpdatedAt,
      location: picks.has(l.ID) ? '已选 ' + picks.get(l.ID) + ' 份' : (counts.get(l.ID) ?? 0) + ' 份文档',
    }))
    .sort((a, b) => (b.date || '').localeCompare(a.date || ''))
})
function closeMenu() {
  menu.value = false
  trigger.value?.focus()
}
function showMenu() {
  menu.value = true
  nextTick(() => action.value?.focus())
}
function outside(e: Event) {
  if (!root.value?.contains(e.target as Node)) menu.value = false
}
onMounted(() => {
  document.addEventListener('pointerdown', outside)
  document.addEventListener('focusin', outside)
})
onUnmounted(() => {
  document.removeEventListener('pointerdown', outside)
  document.removeEventListener('focusin', outside)
})
function browse(id: string) {
  current.value = id
  search.value = ''
  nextTick(() => searchInput.value?.focus())
}
function choose() {
  closeMenu()
  search.value = ''
  current.value = ''
  library.value = props.scope.startsWith('lib:') ? props.scope.slice(4) : ''
  selected.value = !library.value && props.scope ? props.scope.split(',') : []
  open.value = true
}
function close() {
  open.value = false
  nextTick(() => trigger.value?.focus())
}
function confirm() {
  open.value = false
  emit('choose', library.value ? 'lib:' + library.value : selected.value.sort().join(','))
}
</script>
<template>
  <div class="attach" ref="root" @keydown.esc.stop.prevent="closeMenu">
    <button
      ref="trigger"
      class="plus"
      aria-label="添加"
      title="添加"
      aria-haspopup="menu"
      :aria-expanded="menu"
      :disabled="disabled"
      @click="menu ? closeMenu() : showMenu()"
      @keydown.down.prevent="showMenu"
      @keydown.up.prevent="showMenu"
    >
      <CloseIcon v-if="menu" /><AddIcon v-else />
    </button>
    <div v-if="menu" role="menu" aria-label="添加选项" class="popup">
      <button ref="action" role="menuitem" @click="choose"><AttachIcon />添加资料<ChevronRightIcon /></button>
    </div>
  </div>
  <Dialog v-if="open" title="从资料库中选择" aria-label="从资料库中选择" class="picker" @close="close">
    <div class="spread wrap filters">
      <div class="path">
        <template v-if="current"
          ><button class="link" @click="browse('')">全部资料库</button><ChevronRightIcon /><strong
            :title="currentName"
            >{{ currentName }}</strong
          ></template
        >
        <strong v-else>全部资料库</strong>
      </div>
      <div class="search">
        <SearchIcon /><input
          ref="searchInput"
          type="search"
          autofocus
          v-model="search"
          :aria-label="current ? '搜索库内文档' : '搜索资料库'"
          :placeholder="current ? '搜索文档名称或位置' : '搜索资料库'"
        />
      </div>
    </div>
    <div class="items" :key="current + '/' + search">
      <template v-if="!current">
        <div class="item library heading"><span>资料库</span><span>可用文档</span><span>选择范围</span></div>
        <div v-for="r in rows" :key="r.id" class="item library">
          <button class="name open-library" :aria-label="'打开资料库 ' + r.name" @click="browse(r.id)">
            <FolderIcon /><span :title="r.name">{{ r.name }}</span
            ><ChevronRightIcon />
          </button>
          <small>{{ r.location }}</small>
          <label class="whole"
            ><input
              type="radio"
              name="library"
              v-model="library"
              :value="r.id"
              :aria-label="'选择整库 ' + r.name"
              @change="selected = []"
            />选择整库</label
          >
        </div>
      </template>
      <template v-else>
        <div class="item heading"><span>文档名称</span><span>位置</span><span>更新时间</span></div>
        <label v-for="r in rows" :key="r.id" class="item">
          <span class="name"
            ><input
              type="checkbox"
              v-model="selected"
              :value="r.id"
              :aria-label="r.name"
              @change="library = ''"
            /><FileIcon /><span :title="r.name">{{ r.name }}</span></span
          >
          <small :title="r.location">{{ r.location }}</small><small>{{ r.date?.slice(0, 10) }}</small>
        </label>
      </template>
      <p v-if="!rows.length">
        {{ search ? '没有匹配的结果' : current ? '该资料库暂无已解析的文档。' : '暂无资料库' }}
      </p>
    </div>
    <div class="spread footer">
      <span class="summary" aria-live="polite" :title="selectedName">{{
        library ? '已选整库 · ' + selectedName : '已选择 ' + selected.length + ' 份文档'
      }}</span>
      <div class="row">
        <button @click="close">取消</button
        ><button class="primary" :disabled="!library && !selected.length" @click="confirm">确定</button>
      </div>
    </div>
  </Dialog>
</template>
<style scoped>
.attach {
  position: relative;
}
.plus {
  width: 36px;
  min-height: 36px;
  padding: 0;
  border-radius: 50%;
  border-color: transparent;
  font-size: 17px;
}
.plus[aria-expanded='true'] {
  background: var(--wash);
  color: var(--brand);
}
.popup {
  position: absolute;
  bottom: calc(100% + 8px);
  left: 0;
  z-index: 5;
  width: 188px;
  border: 1px solid var(--line);
  background: white;
  padding: 6px;
  border-radius: 14px;
  box-shadow: var(--popup-shadow);
}
.popup button {
  width: 100%;
  border: 0;
  justify-content: flex-start;
  gap: 10px;
}
.popup button svg:last-child {
  margin-left: auto;
  color: var(--muted);
}
.picker {
  width: min(790px, 94vw);
}
.filters {
  margin-bottom: 14px;
}
.path,
.whole {
  display: flex;
  align-items: center;
  gap: 8px;
}
.path {
  flex: 1;
  min-width: min(200px, 100%);
}
.path strong,
.summary {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.path svg,
.footer .row {
  flex: none;
}
.summary {
  flex: 1;
  min-width: 0;
}
.whole {
  margin: 0;
  cursor: pointer;
  min-height: 36px;
}
.item.library {
  cursor: default;
}
.item.library:not(.heading) {
  padding-block: 7px;
}
.open-library {
  background: transparent;
  border-color: transparent;
  justify-content: flex-start;
  padding: 6px;
  width: 100%;
}
.open-library svg:last-child {
  margin-left: auto;
  color: var(--muted);
}
.search {
  position: relative;
  width: min(250px, 100%);
}
.search svg {
  position: absolute;
  top: 11px;
  left: 11px;
  color: var(--muted);
  font-size: 18px;
}
.search input[type='search'] {
  padding-left: 36px;
}
.items {
  height: min(43vh, 390px);
  overflow: auto;
  border: 1px solid var(--line);
  border-radius: 12px;
}
.item {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 24% 100px;
  gap: 12px;
  align-items: center;
  padding: 13px 16px;
  margin: 0;
  cursor: pointer;
  border-bottom: 1px solid #edf0f6;
  font-weight: 450;
}
.item:has(:checked) {
  background: #f3f4ff;
}
label.item:hover {
  background: #f6f8fc;
}
.item:focus-within {
  box-shadow: inset 0 0 0 2px var(--control-hover);
}
.heading {
  position: sticky;
  top: 0;
  background: #f8f9fc;
  color: var(--muted);
  font-size: 13px;
  cursor: default;
  z-index: 1;
}
.name {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}
.name svg {
  color: var(--brand);
  font-size: 18px;
  flex: none;
}
.name span,
.item small {
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.items p {
  color: var(--muted);
  text-align: center;
  padding: 40px 12px;
}
.footer {
  margin-top: 20px;
  font-size: 14px;
}
.footer button {
  padding-inline: 20px;
}
@media (max-width: 620px) {
  .item {
    grid-template-columns: minmax(0, 1fr) 28%;
    padding: 12px 8px;
  }
  .item.library {
    grid-template-columns: minmax(0, 1fr) 94px;
  }
  .library > :nth-child(2),
  .item:not(.library) > :last-child {
    display: none;
  }
  .footer button {
    padding-inline: 12px;
  }
}
</style>
