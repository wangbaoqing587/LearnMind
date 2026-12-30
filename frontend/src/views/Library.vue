<script setup lang="ts">
import MoreActions from '../components/MoreActions.vue'
import AppSelect from '../components/AppSelect.vue'
import LibraryList from './LibraryList.vue'
import { removalImpact } from '../utils/removalImpact'
import { confirmAction } from '../utils/confirmation'
import { computed, ref } from 'vue'
import {
  ChevronRightIcon,
  CloudUploadIcon,
  FolderIcon,
  FileIcon,
  FilePdfIcon,
  FileWordIcon,
  FileMarkdownIcon,
  LoadingIcon,
  StarIcon,
  SearchIcon,
} from '../icons'
import { useWorkspace, labels, formatTime, isDocumentProcessing } from '../workspace'
import { api } from '../api/client'
import { pages } from '../utils/pdf'
import Dialog from '../components/Dialog.vue'
import type { Material, Citation, Passage } from '../api/types'
const s = useWorkspace(),
  w = computed(() => s.w!),
  selected = computed(() => s.focus)
const lib = computed(() => w.value.Libraries.find((l) => l.ID === selected.value))
const fileInput = ref<HTMLInputElement>(),
  editing = ref<Material>(),
  draft = ref<Material>()
const first = ref(1),
  last = ref(1),
  query = ref(''),
  status = ref(''),
  format = ref(''),
  star = ref(false),
  folder = ref('')
const hits = ref<Citation[]>([]),
  searched = ref(false),
  errors = ref<string[]>([])
const docs = computed(() => w.value.Documents.filter((d) => d.LibraryID === selected.value))
const folders = computed(() => [
  { value: '', label: '所有文件夹' },
  ...Array.from(new Set(docs.value.map((d) => d.Folder).filter(Boolean)), (name) => ({
    value: name,
    label: name,
  })),
])
const formats = [
  { value: '', label: '全部格式' },
  ...['pdf', 'docx', 'md', 'txt'].map((value) => ({ value, label: value.toUpperCase() })),
]
const fileIcons: Record<string, typeof FileIcon> = {
  pdf: FilePdfIcon,
  docx: FileWordIcon,
  md: FileMarkdownIcon,
}
const statuses = [
  { value: '', label: '全部状态' },
  ...['queued', 'parsing', 'indexing', 'ready', 'failed', 'canceled'].map((value) => ({
    value,
    label: labels[value],
  })),
]
const results = computed(() =>
  docs.value.filter(
    (d) =>
      (!status.value || d.Status === status.value) &&
      (!format.value || d.Format === format.value) &&
      (!star.value || d.Favorite) &&
      (!folder.value || folder.value === d.Folder) &&
      ([d.Name, d.Folder, d.Tags].join(' ').toLowerCase().includes(query.value.toLowerCase()) ||
        hits.value.some((h) => h.DocumentID === d.ID)),
  ),
)
function clearFilters() {
  folder.value = format.value = status.value = ''
  star.value = false
}
async function remove(id: string) {
  const ids = [id]
  const { courses, tasks, refs } = removalImpact(w.value, ids)
  if (
    !(await confirmAction(
      '确认删除？涉及 ' +
        ids.length +
        ' 份资料、' +
        tasks.length +
        ' 个任务、' +
        refs.length +
        ' 条对话。相关引用失效，成绩保留。\n' +
        courses.map((c) => c.Title).join('、'),
    ))
  )
    return
  s.run(async () => {
    await s.update('documents/remove', { ID: id, Library: false })

    if (!folders.value.some((f) => f.value === folder.value)) folder.value = ''
    hits.value = hits.value.filter((h) => h.DocumentID !== id)
  })
}
function upload(e: Event) {
  const el = e.target as HTMLInputElement
  const files = Array.from(el.files || [])
  el.value = ''
  errors.value = []
  s.run(async () => {
    for (const file of files) {
      try {
        if (file.size > 25 * 1024 * 1024) throw new Error('文件超过 25 MB')
        const form = new FormData()
        form.set('file', file)
        form.set('library', selected.value)
        if (docs.value.some((d) => d.Name === file.name))
          form.set(
            'mode',
            (await confirmAction('同名文件。确认创建新版本，取消则另存。')) ? 'version' : 'copy',
          )
        if (file.name.toLowerCase().endsWith('.pdf')) form.set('pages', await pages(file))
        await api('documents/upload', form)
        await s.load()
      } catch (e) {
        errors.value.push(file.name + ' · ' + (e as Error).message)
      }
    }
  }, '正在读取并上传资料…')
}
function search() {
  s.run(async () => {
    hits.value = query.value
      ? await api<Citation[]>('search', { Text: query.value, LibraryID: selected.value })
      : []
    searched.value = true
  }, '检索正文…')
}
function save(d: Material, retry = false) {
  s.run(async () => {
    await s.update('documents/edit', { Document: d, Retry: retry })
    editing.value = undefined
  })
}
const outline = ref<{ first: number; last: number; name: string }[]>([])
async function selectRange(file: Material) {
  outline.value = []
  first.value = 1
  last.value = file.Count
  draft.value = file
  try {
    const parts: Passage[] = await s.passages(file.ID)
    if (draft.value?.ID !== file.ID) return
    const headings = parts.filter((p, i) => p.Heading && p.Heading !== parts[i - 1]?.Heading)
    outline.value = headings.map((p, i) => {
      const depth = p.Heading.split(' › ').length
      const following = headings.slice(i + 1).find((h) => h.Heading.split(' › ').length <= depth)
      return { first: p.Number, last: following ? following.Number - 1 : file.Count, name: p.Heading }
    })
  } catch (e) {
    s.error(e)
  }
}
function chooseHeading(from: number, to: number) {
  first.value = from
  last.value = to
}
function build() {
  s.run(async () => {
    await s.draftCourse({
      DocumentID: draft.value!.ID,
      Start: first.value,
      End: last.value,
    })
    draft.value = undefined
  }, '正在生成课程与知识点…')
}
</script>
<template>
  <LibraryList v-if="!lib" />
  <template v-else>
    <!-- Breadcrumb and in-place library switch adapted from the upstream project KnowledgeBase.vue (MIT). -->
    <header class="library-heading">
      <nav class="library-path" aria-label="资料库路径">
        <button class="link" aria-label="返回资料库列表" @click="s.go('library')">资料库</button>
        <ChevronRightIcon aria-hidden="true" />
        <AppSelect
          label="选择资料库"
          aria-current="page"
          class="library-picker"
          :model-value="selected"
          @change="s.go('library', $event)"
          :options="w.Libraries.map((l) => ({ value: l.ID, label: l.Name }))"
        >
          <FolderIcon aria-hidden="true" />
        </AppSelect>
      </nav>
      <p>支持 PDF、DOCX、Markdown 和 TXT，每份不超过 25 MB。</p>
    </header>
    <div class="spread wrap library-actions">
      <div class="row library-switch">
        <h1>文档列表</h1>
        <small>{{ docs.length }} 个文档</small>
      </div>
      <input ref="fileInput" hidden type="file" multiple accept=".pdf,.docx,.md,.txt" @change="upload" />
      <button class="primary" @click="fileInput?.click()"><CloudUploadIcon />上传资料</button>
    </div>
    <p v-for="error in errors" class="danger">{{ error }}</p>
    <div class="card compact library-card">
      <form class="library-filters" @submit.prevent="search" role="search">
        <div class="row library-search">
          <input
            type="search"
            aria-label="检索"
            placeholder="文件名、标签或正文"
            v-model.trim="query"
            @input="
              () => {
                hits = []
                searched = false
              }
            "
          /><button><SearchIcon />搜索</button>
        </div>
        <AppSelect v-model="folder" label="文件夹" :options="folders" :class="{ filtered: folder }" />
        <AppSelect
          v-model="format"
          label="格式"
          placeholder="格式"
          :options="formats"
          :class="{ filtered: format }"
        />
        <AppSelect
          v-model="status"
          label="处理状态"
          placeholder="状态"
          :options="statuses"
          :class="{ filtered: status }"
        />
        <button type="button" :aria-pressed="star" :class="{ filtered: star }" @click="star = !star">
          <StarIcon :fill="star ? 'currentColor' : 'none'" />收藏
        </button>
      </form>
      <div v-if="folder || format || status || star" class="row filter-summary">
        <span>已筛选出 {{ results.length }} 份资料</span>
        <button class="link" @click="clearFilters">清除筛选</button>
      </div>
      <div v-if="!results.length" class="empty">
        <FileIcon />
        <h3>{{ docs.length ? '没有匹配的资料' : '等待上传第一份资料' }}</h3>
        <p>
          {{
            docs.length
              ? searched
                ? '请更换关键词，或调整筛选条件。'
                : '按回车搜索正文，或调整筛选条件。'
              : '可一次选择多个文件。'
          }}
        </p>
      </div>
      <div v-for="d in results" :key="d.ID" class="docrow">
        <div class="listItem wrap">
          <div class="row grow document-info">
            <span class="file-icon" :data-format="d.Format" aria-hidden="true"
              ><component :is="fileIcons[d.Format] || FileIcon"
            /></span>
            <div class="grow">
              <div class="row document-title">
                <b>{{ d.Name }}</b><span>v{{ d.Version }}</span>
                <button
                  class="plain favorite"
                  aria-label="切换收藏"
                  :aria-pressed="d.Favorite"
                  @click="save({ ...d, Favorite: !d.Favorite })"
                >
                  <StarIcon :fill="d.Favorite ? 'currentColor' : 'none'" />
                </button>
              </div>
              <small>{{
                [d.Folder, d.Tags, (d.Size / 1024).toFixed(1) + ' KB', formatTime(d.UpdatedAt)]
                  .filter(Boolean)
                  .join(' · ')
              }}</small>
            </div>
          </div>
          <span class="badge document-status" :data-status="d.Status" role="status">
            <LoadingIcon
              v-if="isDocumentProcessing(d)"
              class="document-spinner"
              size="16px"
              aria-hidden="true"
            />
            <span>{{ labels[d.Status] }}</span>
          </span>
          <div class="row document-actions">
            <button v-if="d.Status === 'ready'" class="course-action" @click="selectRange(d)">
              创建课程
            </button>
            <button
              v-if="isDocumentProcessing(d)"
              @click="s.run(() => s.update('documents/cancel', { ID: d.ID }))"
            >
              取消处理
            </button>
            <button v-if="['failed', 'canceled'].includes(d.Status)" @click="save(d, true)">重试</button>
            <MoreActions
              :name="d.Name"
              :document-ready="d.Status === 'ready'"
              @preview="s.cite(d.ID, 1)"
              @practice="s.practice = { doc: d.ID }"
              @edit="editing = { ...d }"
              @remove="remove(d.ID)"
            />
          </div>
        </div>
        <small v-if="d.Problem" class="danger">{{ d.Problem }}</small>
        <button
          v-for="h in hits.filter((h) => h.DocumentID === d.ID)"
          class="hit"
          @click="s.cite(d.ID, h.Number)"
        >
          ¶{{ h.Number }} · {{ h.Excerpt }}
        </button>
      </div>
    </div></template
  >
  <Dialog v-if="editing" title="整理资料" @close="editing = undefined"
    ><label>文件夹<input v-model.trim="editing.Folder" placeholder="输入或创建文件夹名称" /></label
    ><label>标签<input v-model.trim="editing.Tags" placeholder="用空格分隔" /></label
    ><button class="primary" @click="save(editing)">保存</button></Dialog
  >
  <Dialog v-if="draft" title="从资料创建课程" @close="draft = undefined"
    ><p>{{ draft.Name }} · 共 {{ draft.Count }} 段</p>
    <details v-if="outline.length">
      <summary>按原文标题选择范围</summary>
      <button
        type="button"
        class="hit"
        v-for="section in outline"
        :key="section.first"
        @click="chooseHeading(section.first, section.last)"
      >
        {{ section.name }} · ¶{{ section.first }}–{{ section.last }}
      </button>
    </details>
    <button @click="s.cite(draft.ID, first)">预览起始段落</button>
    <button @click="s.cite(draft.ID, last)">预览结束段落</button>
    <div class="grid">
      <label>起始段落<input type="number" min="1" :max="draft.Count" v-model.number="first" /></label
      ><label>结束段落<input type="number" :min="first" :max="draft.Count" v-model.number="last" /></label>
    </div>
    <button class="primary" :disabled="first < 1 || last > draft.Count || first > last" @click="build">
      生成课程草稿
    </button></Dialog
  >
</template>
<style scoped>
.library-heading p {
  margin: 12px 0 0;
  font-size: 14px;
}
.library-path {
  display: flex;
  gap: 10px;
  align-items: center;
  min-width: 0;
  color: var(--muted);
}
.library-path .link {
  font-size: 20px;
  font-weight: 600;
  color: var(--muted);
}
.library-path > svg {
  flex: none;
  font-size: 18px;
}
.library-path :deep(.library-picker) {
  max-width: min(56%, 560px);
  font-size: 17px;
  font-weight: 600;
  color: var(--ink);
}
.library-path :deep(.library-picker > svg:first-child) {
  color: var(--brand);
}
.library-switch {
  gap: 14px;
  flex-wrap: wrap;
}
.library-switch h1 {
  font-size: 20px;
  letter-spacing: 0;
}
.library-switch small {
  margin-right: 6px;
}
.library-card {
  container-type: inline-size;
  margin-top: 20px;
}
.library-card .library-filters {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(138px, 18%) 100px 128px auto;
  gap: 10px;
  padding: 10px 0 20px;
  border-bottom: 1px solid var(--line);
}
.library-search {
  gap: 10px;
}
.library-search input {
  font-size: 14px;
}
.library-filters :deep(.filtered),
.course-action {
  color: var(--brand);
  background: #f3f3ff;
  border-color: #d6d5fc;
}
.library-filters :deep(.filtered:hover),
.course-action:hover {
  background: var(--wash);
  border-color: var(--control-hover);
}
.filter-summary {
  margin-top: 10px;
  color: var(--muted);
  font-size: 13px;
}
.filter-summary .link {
  font-size: inherit;
}
.docrow {
  padding: 18px 0;
}
.docrow + .docrow {
  border-top: 1px solid var(--line);
}
.docrow .listItem {
  padding: 0;
  border: 0;
  gap: 18px;
}
.docrow .danger:not(button) {
  margin-top: 6px;
}
.document-info {
  gap: 12px;
}
.document-title {
  gap: 7px;
  line-height: 1.4;
}
.document-title b {
  font-weight: 600;
  min-width: 0;
}
.document-title > span {
  color: var(--muted);
  font-size: 12px;
}
.document-info small {
  margin-top: 2px;
}
.file-icon {
  display: grid;
  place-items: center;
  width: 40px;
  height: 44px;
  flex: none;
  font-size: 24px;
  border-radius: 10px;
  color: var(--brand);
  background: var(--wash);
}
.file-icon[data-format='pdf'] {
  color: #bf4352;
  background: #fff0f1;
}
.file-icon[data-format='docx'] {
  color: #2463ba;
  background: #ecf4ff;
}
.file-icon[data-format='txt'] {
  color: #137663;
  background: #e6f7f1;
}
.favorite {
  color: #7986a2;
  padding: 4px;
  flex: none;
}
.favorite[aria-pressed='true'],
.favorite:enabled:hover {
  color: #bd7400;
}
.document-actions {
  gap: 8px;
  flex-wrap: wrap;
}
.document-actions > button {
  min-height: 36px;
  padding: 7px 12px;
}
.document-status[data-status='ready'],
.document-actions > .course-action {
  height: 29px;
  min-height: 0;
  padding-block: 0;
}
.document-status[data-status='ready'] {
  color: #096b54;
  background: #e4f7ef;
}
.document-status[data-status='failed'] {
  color: #af2640;
  background: #ffedf0;
}
.document-status[data-status='canceled'] {
  color: #57637d;
  background: #f1f3f8;
}
@container (max-width: 810px) {
  .library-card .library-filters {
    grid-template-columns: minmax(130px, 1.5fr) 1fr minmax(124px, 1.1fr) auto;
  }
  .library-search {
    grid-column: 1/-1;
  }
  .docrow .listItem {
    gap: 12px;
  }
}
@container (max-width: 660px) {
  .document-actions {
    margin-left: auto;
  }
}
@container (max-width: 490px) {
  .library-card .library-filters {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
    padding: 6px 0 16px;
  }
  .document-actions {
    padding: 0;
    gap: 6px;
  }
  .document-actions > button {
    padding: 7px 9px;
  }
  .file-icon {
    display: none;
  }
  .document-title {
    gap: 4px;
  }
  .document-info small {
    font-size: 12px;
  }
}
@media (max-width: 650px) {
  .library-heading {
    margin-bottom: 18px;
  }
  .library-path {
    gap: 4px;
  }
  .library-path .link {
    font-size: 14px;
  }
  .library-path :deep(.library-picker) {
    font-size: 14px;
    padding: 0 7px;
    gap: 4px;
  }
  .library-switch {
    gap: 10px;
  }
  .library-switch h1 {
    font-size: 17px;
  }
  .library-actions > .primary {
    width: 100%;
  }
  .library-card {
    margin-top: 14px;
    padding: 10px 14px;
  }
}
</style>
