<script setup lang="ts">
// Personal collection view adapted from the upstream project
// frontend/src/views/knowledge/KnowledgeBaseList.vue (MIT).
import { computed, ref } from 'vue'
import {
  ChevronRightIcon,
  FileIcon,
  FolderAddIcon,
  FolderIcon,
  SearchIcon,
  OrderDescendingIcon,
} from '../icons'
import { useWorkspace, formatTime } from '../workspace'
import AppSelect from '../components/AppSelect.vue'
import LibraryActions from '../components/LibraryActions.vue'
import LibraryEditor from '../components/LibraryEditor.vue'

const s = useWorkspace()
const keyword = ref('')
const order = ref('updated')
const creating = ref(false)
const sortOptions = [
  { value: 'updated', label: '最近更新' },
  { value: 'created', label: '最近创建' },
  { value: 'name', label: '名称排序' },
  { value: 'count', label: '文档最多' },
]
const summaries = computed(() => {
  const stats = new Map<string, { count: number; updated: string }>()
  for (const doc of s.w!.Documents) {
    const stat = stats.get(doc.LibraryID) || { count: 0, updated: doc.UpdatedAt }
    stat.count++
    if (Date.parse(doc.UpdatedAt) > Date.parse(stat.updated)) stat.updated = doc.UpdatedAt
    stats.set(doc.LibraryID, stat)
  }
  return s.w!.Libraries.map((library) => {
    const stat = stats.get(library.ID)
    return {
      ...library,
      count: stat?.count || 0,
      updated:
        stat && Date.parse(stat.updated) > Date.parse(library.UpdatedAt) ? stat.updated : library.UpdatedAt,
    }
  })
})
const filtered = computed(() => {
  const query = keyword.value.trim().toLowerCase()
  const cards = summaries.value.filter(
    (item) => !query || [item.Name, item.Description].some((t) => t?.toLowerCase().includes(query)),
  )
  return cards.sort((a, b) => {
    if (order.value === 'name') return a.Name.localeCompare(b.Name, 'zh-CN', { numeric: true })
    if (order.value === 'created') return Date.parse(b.CreatedAt) - Date.parse(a.CreatedAt)
    if (order.value === 'count' && a.count !== b.count) return b.count - a.count
    return Date.parse(b.updated) - Date.parse(a.updated)
  })
})
function created() {
  keyword.value = ''
  order.value = 'updated'
  creating.value = false
}
</script>

<template>
  <header class="library-list-header">
    <div>
      <h1>个人资料库</h1>
      <p>按科目整理学习资料，进入资料库后可上传文档、练习和创建课程。</p>
    </div>
    <div class="library-tools">
      <div class="library-search">
        <SearchIcon aria-hidden="true" />
        <input type="search" aria-label="搜索资料库" v-model="keyword" placeholder="搜索名称或描述" />
      </div>
      <AppSelect label="资料库排序" :options="sortOptions" v-model="order">
        <OrderDescendingIcon aria-hidden="true" />
      </AppSelect>
      <button type="button" class="primary" @click="creating = true">
        <FolderAddIcon aria-hidden="true" />创建资料库
      </button>
    </div>
  </header>
  <div v-if="!summaries.length" class="empty card">
    <FolderIcon />
    <h2>把教材放在一起</h2>
    <p>先为一个科目创建资料库，再上传第一份教材。</p>
  </div>
  <div v-else-if="!filtered.length" class="empty card">
    <SearchIcon />
    <h2>没有匹配的资料库</h2>
    <button class="link" @click="keyword = ''">清除搜索</button>
  </div>
  <section v-else class="library-grid" aria-label="资料库列表">
    <article v-for="item in filtered" :key="item.ID" class="tile-wrap">
      <button
        type="button"
        class="library-tile"
        :aria-label="'打开资料库 ' + item.Name"
        @click="s.go('library', item.ID)"
      >
        <span class="tile-title">
          <span class="folder-icon"><FolderIcon aria-hidden="true" /></span>
          <b :title="item.Name">{{ item.Name }}</b>
          <ChevronRightIcon aria-hidden="true" />
        </span>
        <span class="description" :title="item.Description">{{ item.Description || '暂无描述' }}</span>
        <span class="tile-footer">
          <span><FileIcon aria-hidden="true" />{{ item.count }} 个文档</span>
          <span>{{ formatTime(item.updated) }} 更新</span>
        </span>
      </button>
      <LibraryActions :library="item" />
    </article>
  </section>
  <LibraryEditor v-if="creating" @close="creating = false" @saved="created" />
</template>

<style scoped>
.library-list-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  flex-wrap: wrap;
  gap: 16px;
}
.library-list-header p {
  font-size: 14px;
  margin: 6px 0 0;
  max-width: 33em;
}
.library-tools {
  display: flex;
  align-items: center;
  gap: 10px;
  max-width: 100%;
  margin-top: 6px;
}
.library-search {
  position: relative;
  flex: 1;
  min-width: 0;
  width: clamp(180px, 18vw, 292px);
}
.library-search > svg {
  position: absolute;
  left: 12px;
  top: 50%;
  transform: translateY(-50%);
  font-size: 18px;
  color: var(--muted);
  pointer-events: none;
}
.library-search input {
  padding-left: 38px;
  font-size: 14px;
}
.library-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 280px), 1fr));
  gap: 16px;
}
.tile-wrap {
  position: relative;
  display: grid;
  min-width: 0;
}
.library-tile {
  display: flex;
  flex-direction: column;
  justify-content: flex-start;
  align-items: stretch;
  gap: 14px;
  min-width: 0;
  text-align: left;
  padding: 19px 20px 16px;
  border-radius: var(--lm-radius-panel);
  border-color: var(--line);

  white-space: normal;
  font-weight: 400;
}
.library-tile:enabled:hover {
  background: white;
  border-color: var(--control-hover);
  background: var(--lm-hover);
}
.tile-title,
.tile-footer,
.tile-footer span {
  display: flex;
  align-items: center;
}
.tile-title {
  gap: 10px;
  font-size: 16px;
  line-height: 1.4;
}
.tile-title b {
  flex: 1;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
}
.tile-title > svg {
  color: var(--muted);
  font-size: 14px;
}
.folder-icon {
  display: grid;
  place-items: center;
  flex: none;
  width: 34px;
  height: 34px;
  border-radius: 9px;
  color: var(--brand);
  background: var(--wash);
}
.description {
  font-weight: 400;
  font-size: 14px;
  color: var(--muted);
  line-height: 21px;
  min-height: 42px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  overflow-wrap: anywhere;
}
.tile-footer {
  padding-right: 32px;
  min-height: 24px;
  color: var(--muted);
  font-size: 12px;
  margin-top: auto;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 6px;
}
.tile-footer span:last-child {
  margin-left: auto;
}
.tile-footer span {
  gap: 5px;
}
@container workspace (max-width:950px) {
  .library-tools {
    width: 100%;
    margin-top: 0;
  }
}
@container workspace (max-width:510px) {
  .library-tools {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
  }
  .library-search {
    width: 100%;
    grid-column: 1/-1;
  }
  .library-tools :deep(.select-trigger) {
    padding: 0 7px;
    gap: 4px;
  }
  .library-tools .primary {
    padding-inline: 10px;
  }
}
</style>
