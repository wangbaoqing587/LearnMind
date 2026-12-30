<script setup lang="ts">
import AppSelect from './AppSelect.vue'
import { computed, ref, watch } from 'vue'
import { api } from '../api/client'
import ModelPriceLookup from './ModelPriceLookup.vue'
import type { Model, ModelPrice } from '../api/types'
import { CheckCircleIcon, ErrorCircleIcon } from '../icons'
import ModelCatalogPicker from './ModelCatalogPicker.vue'
import { useWorkspace } from '../workspace'
import { confirmAction } from '../utils/confirmation'
import { useModelProvidersStore } from '../stores/modelProviders'
import {
  credentialLabelForModelType,
  extraFieldsForModelType,
  extraFieldLabel,
  extraFieldOptionLabel,
  extraFieldPlaceholder,
  pickLocalized,
} from '../stores/modelProvidersState'

const s = useWorkspace()
const catalog = useModelProvidersStore()
const kinds = [
  ['chat', '生成模型'],
  ['embedding', '向量模型'],
  ['rerank', '重排序'],
]
const kind = ref('chat')
const saved = computed(() => s.w?.Models.find((m) => m.Kind === kind.value))
const savedProvider = computed(() => (saved.value?.Catalog ? saved.value.Provider : 'generic'))
// Price fields adapted from the upstream project ModelPolicyEditor.vue (MIT).
// An empty price and a zero-cost tier must survive save/reopen distinctly.
function prices(m?: Model) {
  const legacy = m?.Price || ''
  return {
    InputPrice: m?.InputPrice ?? legacy,
    CachedInputPrice: m?.CachedInputPrice ?? legacy,
    OutputPrice: m?.OutputPrice ?? legacy,
  }
}
const priceKeys = ['InputPrice', 'CachedInputPrice', 'OutputPrice'] as const
const savedPrices = computed(() => prices(saved.value))
function model() {
  const m = saved.value
  return {
    Kind: kind.value,
    Provider: savedProvider.value,
    price: s.w?.ModelPrices?.find((p) => p.ID === m?.PriceID),
    URL: m?.URL || '',
    Name: m?.Name || '',
    Key: '',
    SecondaryKey: '',
    Extra: { ...m?.Extra },
    ...savedPrices.value,
  }
}
const cfg = ref(model())
const providers = computed(() => catalog.providersFor(kind.value))
const selected = computed(() => providers.value.find((p) => p.value === cfg.value.Provider))
const loading = computed(() => catalog.isLoading(kind.value))
const fields = computed(() => extraFieldsForModelType(selected.value?.extraFields, kind.value))
const publicFields = computed(() => fields.value.filter((f) => !f.secret && f.type !== 'password'))
const secondary = computed(() => fields.value.find((f) => f.secret || f.type === 'password'))
const signed = computed(() => selected.value?.auth === 'signed')
const credential = computed(() => credentialLabelForModelType(selected.value?.credentialLabels, kind.value))
const sameEndpoint = computed(
  () => savedProvider.value === cfg.value.Provider && saved.value?.URL === cfg.value.URL.replace(/\/+$/, ''),
)
const retainKey = computed(() => sameEndpoint.value && saved.value?.HasKey)
const retainSecondary = computed(() => sameEndpoint.value && saved.value?.HasSecondaryKey)
const keyHint = computed(() =>
  retainKey.value
    ? '••••••••  留空保留已保存的凭据'
    : signed.value
      ? '请输入 App ID'
      : pickLocalized(
          credential.value?.placeholders,
          'zh-CN',
          credential.value?.placeholder ||
            (selected.value?.requiresAuth ? '请输入服务商提供的密钥' : '本地服务可留空'),
        ),
)
const target = computed(() => ({
  Kind: cfg.value.Kind,
  Provider: cfg.value.Provider,
  Name: cfg.value.Name.trim(),
  URL: cfg.value.URL.replace(/\/+$/, ''),
}))
watch(
  [() => cfg.value, () => cfg.value.URL, () => cfg.value.Name],
  ([now], [prev]) => {
    if (now !== prev) return
    if (now.price) Object.assign(now, prices(), { price: undefined })
  },
  { flush: 'sync' },
)
function applyPrice(record: ModelPrice) {
  const r = record.Quote.CNY
  Object.assign(cfg.value, {
    InputPrice: r.input,
    CachedInputPrice: r.cache_read ?? '',
    OutputPrice: r.output ?? '',
    price: record,
  })
}
async function savePrice(record: ModelPrice) {
  const m = saved.value
  if (!m || dirty.value) return
  await s.run(async () => {
    const before = revision
    await api('models', {
      Action: 'price',
      Kind: m.Kind,
      ID: m.ID,
      UpdatedAt: m.UpdatedAt,
      PriceID: record.ID,
    })
    await s.load()
    if (before === revision) cfg.value = model()
    s.notify('价格已保存，后续请求将按新单价估算')
  }, '正在保存价格…')
}
const dirty = computed(
  () =>
    !sameEndpoint.value ||
    cfg.value.Name !== saved.value?.Name ||
    cfg.value.Key ||
    cfg.value.SecondaryKey ||
    (cfg.value.price?.ID || '') !== (saved.value?.PriceID || '') ||
    priceKeys.some((key) => cfg.value[key] !== savedPrices.value[key]) ||
    publicFields.value.some((f) => (cfg.value.Extra[f.key] || '') !== (saved.value?.Extra?.[f.key] || '')),
)
const form = ref<HTMLFormElement>()
// A check is valid only for this draft. Never retain a previous key as a comparison value.
const feedback = ref<{ ok: boolean; message: string }>()
let revision = 0
watch(
  cfg,
  () => {
    revision++
    feedback.value = undefined
  },
  { deep: true, flush: 'sync' },
)
watch(
  kind,
  () => {
    cfg.value = model()
    void catalog.ensureLoaded(kind.value)
  },
  { immediate: true },
)
watch(
  () => cfg.value.URL,
  () => {
    cfg.value.Key = ''
    cfg.value.SecondaryKey = ''
  },
  { flush: 'sync' },
)
function chooseProvider(id: string) {
  if (cfg.value.Provider === id) return
  if (id === savedProvider.value && saved.value) {
    cfg.value = model()
    return
  }
  const provider = providers.value.find((p) => p.value === id)
  if (!provider) return
  const defaults = extraFieldsForModelType(provider.extraFields, kind.value).filter(
    (f) => !f.secret && f.type !== 'password' && f.default,
  )
  cfg.value = {
    Kind: kind.value,
    Provider: id,
    price: undefined,
    URL: provider.defaultUrls[kind.value] || '',
    Name: '',
    Key: '',
    SecondaryKey: '',
    Extra: Object.fromEntries(defaults.map((f) => [f.key, f.default!])),
    ...prices(),
  }
}
async function configure(action: string) {
  const updating = action === 'test' || action === 'enable'
  if (updating && (!selected.value || !form.value?.reportValidity())) return
  if (updating) {
    const missing = publicFields.value.find(
      (f) => f.type === 'select' && f.required && !cfg.value.Extra[f.key],
    )
    if (missing) {
      feedback.value = { ok: false, message: '请选择' + extraFieldLabel(missing, 'zh-CN') }
      return
    }
  }
  if (action === 'delete' && !(await confirmAction('删除本帐号的模型配置及密钥？'))) return
  const body = updating
    ? {
        ...cfg.value,
        price: undefined,
        PriceID: cfg.value.price?.ID || '',
        Action: action,
        InputPrice: cfg.value.InputPrice === '' ? null : cfg.value.InputPrice,
        CachedInputPrice:
          kind.value === 'chat' && cfg.value.CachedInputPrice !== '' ? cfg.value.CachedInputPrice : null,
        OutputPrice: kind.value === 'chat' && cfg.value.OutputPrice !== '' ? cfg.value.OutputPrice : null,
      }
    : { Kind: kind.value, Action: action }
  await s.run(
    async () => {
      const checkedRevision = revision
      feedback.value = undefined
      s.notice = ''
      try {
        await api('models', body)
      } catch (error) {
        if (!updating) throw error
        if (revision === checkedRevision) {
          feedback.value = {
            ok: false,
            message: error instanceof Error ? error.message : '无法完成模型验证，请重试。',
          }
        }
        // A failed probe also writes a usage entry. Keep the original diagnostic
        // and the draft if refreshing the workspace fails independently.
        await s.load().catch(() => {})
        return
      }
      if (action === 'test' && revision === checkedRevision) {
        feedback.value = { ok: true, message: '连接测试通过。验证并启用后生效。' }
      }
      await s.load()
      if (action !== 'test') {
        if (revision === checkedRevision) cfg.value = model()
        s.notify('模型配置已更新')
      }
    },
    updating ? '正在验证配置…' : '正在更新配置…',
  )
}
</script>
<template>
  <article>
    <h1>模型配置</h1>
    <div class="tabs">
      <button v-for="[id, name] in kinds" :key="id" :class="{ active: kind === id }" @click="kind = id">
        {{ name }}
      </button>
    </div>
    <p v-if="kind === 'embedding'">
      新资料解析分块后，会将文本发送给所选服务商生成向量，可能产生费用。更改配置不会重建已有资料的索引。
    </p>
    <p v-else>只向你选择的服务发送任务所需的内容。请先核对服务商的隐私政策及价格。</p>
    <form ref="form" @submit.prevent="configure('enable')">
      <ModelCatalogPicker
        :key="kind"
        :providers="providers"
        :loading="loading"
        :model-value="cfg.Provider"
        @update:model-value="chooseProvider"
      />
      <div class="error" v-if="!loading && !providers.length" role="alert">
        服务商列表加载失败。<button type="button" class="link" @click="catalog.ensureLoaded(kind, true)">
          重新加载
        </button>
      </div>
      <small v-else-if="!loading && !selected && saved?.Catalog" role="alert">
        原服务商已不可用，请重新选择服务商并验证配置。
      </small>
      <small v-else-if="saved && !saved.Catalog && saved.Provider && cfg.Provider === 'generic'"
        >原服务商名称为「{{ saved.Provider }}」，继续使用原有兼容接口。</small
      >
      <label
        >服务地址<input
          type="url"
          placeholder="https://api.openai.com/v1"
          required
          v-model.trim="cfg.URL"
          :readonly="selected?.fixedEndpoint"
      /></label>
      <small v-if="cfg.URL.includes('{resource}')">请将地址中的 {resource} 替换为你的资源名称。</small>
      <div class="model-row" :class="{ grid: kind !== 'chat' }">
        <ModelCatalogPicker
          :key="kind + cfg.Provider"
          v-model.trim="cfg.Name"
          :models="selected?.models || []"
        />
        <label v-if="kind !== 'chat'">
          输入单价（元 / 百万 Token）
          <input
            type="number"
            min="0"
            max="100000"
            step="any"
            placeholder="未设置"
            @input="cfg.price = undefined"
            v-model.number="cfg.InputPrice"
          />
        </label>
      </div>
      <ModelPriceLookup
        v-if="selected && cfg.Provider !== 'generic'"
        :target="target"
        :page="selected.pricePage"
        :price="cfg.price"
        :can-save="!!saved && !dirty"
        @apply="applyPrice"
        @save="savePrice"
      />
      <fieldset v-if="kind === 'chat'" class="prices" @input="cfg.price = undefined">
        <legend>模型单价<span>元 / 百万 Token</span></legend>
        <div class="price-fields">
          <label
            >输入（缓存未命中）<input
              type="number"
              min="0"
              max="100000"
              step="any"
              placeholder="未设置"
              v-model.number="cfg.InputPrice"
          /></label>
          <label
            >输入（缓存命中）<input
              type="number"
              min="0"
              max="100000"
              step="any"
              placeholder="同未命中单价"
              v-model.number="cfg.CachedInputPrice"
          /></label>
          <label
            >输出<input
              type="number"
              min="0"
              max="100000"
              step="any"
              placeholder="未设置"
              v-model.number="cfg.OutputPrice"
          /></label>
        </div>
        <small v-if="cfg.price?.Quote.Peak">上方为空闲单价。高峰时段自动切换，手动修改将改为固定单价。</small>
        <small v-else-if="cfg.price?.Quote.Tiers?.length"
          >上方为基础价。按输入长度自动切换阶梯，手动修改将改为固定单价。</small
        >
        <small v-else>缓存命中单价留空时沿用未命中单价。填 0 表示免费。</small>
      </fieldset>
      <label
        >{{ signed ? 'App ID' : pickLocalized(credential?.labels, 'zh-CN', credential?.label || 'API 密钥') }}
        <input
          type="password"
          autocomplete="new-password"
          :placeholder="keyHint"
          v-model.trim="cfg.Key"
          :required="!!selected?.requiresAuth && !retainKey"
      /></label>
      <label v-if="signed || secondary"
        >{{ secondary ? extraFieldLabel(secondary, 'zh-CN') : 'App Secret' }}
        <input
          type="password"
          autocomplete="new-password"
          :placeholder="
            retainSecondary
              ? '••••••••  留空保留已保存的凭据'
              : secondary
                ? extraFieldPlaceholder(secondary, 'zh-CN')
                : '请输入 App Secret'
          "
          :required="!retainSecondary"
          v-model.trim="cfg.SecondaryKey"
      /></label>
      <label v-for="field of publicFields" :key="field.key"
        >{{ extraFieldLabel(field, 'zh-CN') }}
        <AppSelect
          v-if="field.type === 'select'"
          :label="extraFieldLabel(field, 'zh-CN')"
          :required="field.required"
          v-model="cfg.Extra[field.key]"
          :options="[
            ...(field.required ? [] : [{ value: '', label: '使用默认值' }]),
            ...(field.options || []).map((option) => ({
              value: option.value,
              label: extraFieldOptionLabel(option, 'zh-CN'),
            })),
          ]"
        />
        <input
          v-else
          v-model="cfg.Extra[field.key]"
          :required="field.required"
          :type="field.type === 'number' ? 'number' : 'text'"
          min="1"
          :placeholder="extraFieldPlaceholder(field, 'zh-CN')"
        />
      </label>
      <div
        v-if="feedback"
        class="connection-result"
        :class="{ failed: !feedback.ok }"
        :role="feedback.ok ? 'status' : 'alert'"
      >
        <component :is="feedback.ok ? CheckCircleIcon : ErrorCircleIcon" aria-hidden="true" />
        <span>{{ feedback.message }}</span>
      </div>
      <div class="spread wrap">
        <span class="badge">{{ saved && dirty ? '修改未保存' : saved?.Enabled ? '已启用' : '未启用' }}</span>
        <div class="row wrap">
          <button v-if="saved && dirty" type="button" @click="cfg = model()">撤销修改</button>
          <button type="button" v-if="saved && !dirty" class="danger" @click="configure('delete')">
            删除
          </button>
          <button type="button" v-if="saved?.Enabled && !dirty" @click="configure('disable')">停用</button>
          <button type="button" :disabled="!selected" @click="configure('test')">测试连接</button>
          <button class="primary" :disabled="!selected">验证并启用</button>
        </div>
      </div>
    </form>
  </article>
</template>
<style scoped>
h1 {
  margin-bottom: 24px;
  font-size: 26px;
}
.tabs {
  width: 100%;
  overflow: auto;
}
.prices {
  min-width: 0;
  border: 0;
  margin: 18px 0;
  padding: 0;
}
.prices legend {
  font-size: 14px;
  font-weight: 560;
  padding: 0;
  margin: 0 0 7px;
}
.prices legend span {
  font-size: 13px;
  font-weight: 400;
  margin-left: 9px;
  color: var(--muted);
}
.price-fields {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  padding: 13px 15px 15px;
  background: #f7f8fc;
  border: 1px solid var(--line);
  border-radius: 12px;
}
.price-fields label {
  margin: 0;
  font-size: 13px;
  font-weight: 500;
  color: #46506a;
}
.price-fields input {
  color: var(--ink);
  font-size: 14px;
}
.prices small {
  margin-top: 6px;
}
@media (max-width: 640px) {
  .price-fields {
    grid-template-columns: 1fr;
    gap: 10px;
  }
}
.model-row {
  margin: 16px 0;
}
.model-row > label,
.model-row > .catalog-field {
  margin: 0;
}
.connection-result {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  color: #136641;
  background: #eef9f2;
  font-size: 14px;
  line-height: 1.55;
  padding: 11px 14px;
  margin: 16px 0;
  border-radius: 9px;
  overflow-wrap: anywhere;
}
.connection-result.failed {
  background: #fff1f1;
  color: #9f2439;
}
.connection-result :deep(svg) {
  flex: none;
  font-size: 18px;
  margin-top: 2px;
}
.error {
  font-size: 14px;
  color: #b72e45;
}
</style>
