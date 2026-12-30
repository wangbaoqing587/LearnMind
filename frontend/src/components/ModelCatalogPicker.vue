<script setup lang="ts">
// Provider option content adapted from the upstream project ModelEditorDialog.vue (MIT).
// Keep the popup inside the native settings dialog on both WebKit and Chromium.
import { computed, nextTick, ref, useId, watch } from 'vue'
import { CheckIcon, ChevronDownIcon, SearchIcon } from '../icons'
import type { ModelCatalogEntry, ModelProviderOption } from '../api/modelProviders'
import { providerDescription, providerIcon, providerLabel } from '../stores/modelProvidersState'

const props = defineProps<{
  providers?: ModelProviderOption[]
  models?: ModelCatalogEntry[]
  loading?: boolean
}>()
const value = defineModel<string>({ required: true })
const id = useId()
const root = ref<HTMLElement>()
const trigger = ref<HTMLButtonElement>()
const search = ref<HTMLInputElement>()
const modelInput = ref<HTMLInputElement>()
const list = ref<HTMLElement>()
const query = ref('')
const open = ref(false)
const active = ref(-1)
const above = ref(false)
const height = ref(360)
const selected = computed(() => props.providers?.find((p) => p.value === value.value))
const label = computed(() => (props.providers ? '服务商' : '模型名称'))
const options = computed(() => {
  const keyword = query.value.trim().toLowerCase()
  if (props.providers)
    return props.providers
      .filter(
        (p) =>
          !keyword ||
          [p.value, p.label, providerLabel(p, 'zh-CN'), providerDescription(p, 'zh-CN'), p.description].some(
            (s) => s?.toLowerCase().includes(keyword),
          ) ||
          p.models?.some(
            (m) => m.id.toLowerCase().includes(keyword) || m.name.toLowerCase().includes(keyword),
          ),
      )
      .map((p) => ({
        value: p.value,
        name: providerLabel(p, 'zh-CN'),
        desc: providerDescription(p, 'zh-CN'),
        icon: providerIcon(p),
      }))
  return (props.models || [])
    .filter((m) => !keyword || m.id.toLowerCase().includes(keyword) || m.name.toLowerCase().includes(keyword))
    .map((m) => ({ value: m.id, name: m.id, desc: m.name !== m.id ? m.name : '', icon: '' }))
})
const activeId = computed(() =>
  open.value && options.value[active.value] ? id + '-' + active.value : undefined,
)
async function highlight(index: number) {
  active.value = index
  await nextTick()
  const container = list.value
  const option = container?.children[index] as HTMLElement | undefined
  if (!container || !option) return
  const item = option.getBoundingClientRect()
  const viewport = container.getBoundingClientRect()
  if (item.top < viewport.top) container.scrollTop += item.top - viewport.top
  else if (item.bottom > viewport.bottom) container.scrollTop += item.bottom - viewport.bottom
}
function show() {
  if (open.value || (!props.providers && !props.models?.length)) return
  const anchor = trigger.value || modelInput.value
  if (!anchor) return
  const box = anchor.getBoundingClientRect()
  const bounds = anchor.closest('.settings-content')!.getBoundingClientRect()
  const down = bounds.bottom - box.bottom - 12,
    up = box.top - bounds.top - 12
  above.value = down < 280 && up > down
  height.value = Math.min(390, Math.max(160, above.value ? up : down))
  query.value = ''
  open.value = true
  void highlight(options.value.findIndex((o) => o.value === value.value))
  nextTick(() => search.value?.focus({ preventScroll: true }))
}
function close(restore = false) {
  if (!open.value) return
  open.value = false
  if (restore) (trigger.value || modelInput.value)?.focus({ preventScroll: true })
}
function choose(index: number) {
  if (options.value[index]) value.value = options.value[index].value
  close(true)
}
function typed(e: Event) {
  const text = (e.target as HTMLInputElement).value
  value.value = text
  show()
  query.value = text
  active.value = -1
}
function keyboard(e: KeyboardEvent) {
  if (e.isComposing) return
  if (e.key === 'Escape' && open.value) {
    e.preventDefault()
    e.stopPropagation()
    close(true)
  } else if (['ArrowDown', 'ArrowUp'].includes(e.key) && (props.providers || props.models?.length)) {
    e.preventDefault()
    show()
    const count = options.value.length
    if (count)
      void highlight(
        e.key === 'ArrowDown' ? (active.value + 1) % count : (active.value <= 0 ? count : active.value) - 1,
      )
  } else if (e.key === 'Enter' && open.value) {
    e.preventDefault()
    choose(active.value)
  } else if (e.key === 'Tab') close()
}
function outside(e: Event) {
  if (!root.value?.contains(e.target as Node)) close()
}
watch(open, (visible, _, cleanup) => {
  if (!visible) return
  document.addEventListener('pointerdown', outside, true)
  document.addEventListener('focusin', outside, true)
  cleanup(() => {
    document.removeEventListener('pointerdown', outside, true)
    document.removeEventListener('focusin', outside, true)
  })
})
</script>
<template>
  <div class="catalog-field">
    <label :for="id">{{ label }}</label>
    <div class="picker" ref="root" @keydown="keyboard">
      <button
        v-if="providers"
        type="button"
        class="provider-value select-trigger"
        ref="trigger"
        :id="id"
        aria-haspopup="listbox"
        :aria-expanded="open"
        :aria-controls="open ? id + '-list' : undefined"
        :disabled="loading || !providers.length"
        @click="open ? close(true) : show()"
      >
        <img v-if="providerIcon(selected)" :src="providerIcon(selected)" alt="" class="provider-icon" />
        <span>{{
          loading ? '正在加载服务商…' : providerLabel(selected, 'zh-CN') || value
        }}</span><ChevronDownIcon class="select-arrow" aria-hidden="true" />
      </button>
      <template v-else>
        <input
          :id="id"
          ref="modelInput"
          required
          :value="value"
          placeholder="模型 ID"
          autocomplete="off"
          role="combobox"
          aria-autocomplete="list"
          :aria-expanded="open"
          :aria-controls="open ? id + '-list' : undefined"
          :aria-activedescendant="activeId"
          @input="typed"
          @click="show"
        />
        <ChevronDownIcon v-if="models?.length" class="model-chevron" aria-hidden="true" />
      </template>
      <div
        v-if="open"
        class="catalog-panel select-panel"
        :class="{ above }"
        :style="{ maxHeight: height + 'px' }"
      >
        <div class="search" v-if="providers">
          <SearchIcon aria-hidden="true" />
          <input
            ref="search"
            v-model="query"
            role="combobox"
            aria-label="搜索服务商"
            aria-autocomplete="list"
            :aria-controls="id + '-list'"
            :aria-expanded="open"
            :aria-activedescendant="activeId"
            placeholder="搜索服务商或模型"
            autocomplete="off"
            @input="highlight(0)"
          />
        </div>
        <div role="listbox" :aria-label="label" :id="id + '-list'" ref="list" class="option-list">
          <div
            v-for="(opt, i) in options"
            :id="id + '-' + i"
            :key="opt.value"
            role="option"
            :aria-selected="value === opt.value"
            :class="{ highlight: active === i }"
            class="provider-option select-option"
            @mousedown.prevent
            @click="choose(i)"
          >
            <img v-if="opt.icon" :src="opt.icon" class="provider-icon" alt="" />
            <span v-else-if="providers" class="provider-icon fallback">{{ opt.name.slice(0, 1) }}</span>
            <div class="provider-option__text">
              <span class="provider-name">{{ opt.name }}</span>
              <span v-if="opt.desc" class="provider-desc">{{ opt.desc }}</span>
            </div>
            <CheckIcon v-if="value === opt.value" class="select-check" aria-hidden="true" />
          </div>
        </div>
        <small v-if="!options.length" role="status">{{
          providers ? '未找到匹配的服务商' : '可直接使用输入的模型 ID'
        }}</small>
      </div>
    </div>
  </div>
</template>
<style scoped>
.catalog-field {
  margin: 16px 0;
  min-width: 0;
}
.catalog-field label {
  margin: 0 0 6px;
}
.picker {
  position: relative;
}
.picker input:not([type='radio']) {
  margin: 0;
  padding-right: 36px;
}
.provider-value {
  width: 100%;
}
.provider-value span {
  overflow: hidden;
  text-overflow: ellipsis;
}
.model-chevron {
  color: var(--muted);
  transition:
    transform 0.16s,
    color 0.16s;
  font-size: 18px;
  position: absolute;
  right: 13px;
  top: 50%;
  transform: translateY(-50%);
  pointer-events: none;
}
input[aria-expanded='true'] + .model-chevron {
  color: var(--brand);
  transform: translateY(-50%) rotate(180deg);
}
.catalog-panel {
  position: absolute;
  top: calc(100% + 6px);
  left: 0;
  width: 100%;
  z-index: 4;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.catalog-panel.above {
  top: auto;
  bottom: calc(100% + 6px);
}
.search {
  display: flex;
  gap: 10px;
  align-items: center;
  margin: 0 13px;
  border-bottom: 1px solid var(--line);
  color: var(--muted);
  font-size: 17px;
}
.search input:not([type='radio']) {
  border: none;
  padding: 11px 0;
  font-size: 14px;
  color: var(--ink);
  outline: none;
  box-shadow: none;
}
.option-list {
  overflow: auto;
  overscroll-behavior: contain;
  padding: 5px;
}
.provider-option {
  padding: 9px 12px;
}
.provider-icon {
  width: 22px;
  height: 22px;
  object-fit: contain;
  flex: none;
}
.provider-value .provider-icon {
  width: 19px;
  height: 19px;
}
.fallback {
  text-align: center;
  background: var(--wash);
  border-radius: 5px;
}
.provider-option__text {
  display: flex;
  flex-direction: column;
  min-width: 0;
  gap: 2px;
}
.provider-name {
  font-size: 14px;
  font-weight: 540;
  overflow-wrap: anywhere;
}
.provider-desc {
  font-size: 12px;
  color: var(--muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.catalog-panel small {
  padding: 8px 12px 14px;
  text-align: center;
}
</style>
