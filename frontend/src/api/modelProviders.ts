// Adapted from the upstream project frontend/src/api/initialization/index.ts (MIT). See licenses/ThirdPartyNotices.txt.
import { request } from './client'

// 厂商额外配置字段（Azure api_version、LKEAP secret_key 等）。
// Mirrors internal/models/providers.ExtraField.
export interface ModelProviderExtraFieldOption {
  label: string
  labels?: Record<string, string>
  value: string
}

/**
 * Renames the primary credential input for vendors whose API does not take a
 * plain API key. LKEAP and Volcengine sign their rerank requests with a
 * CAM / IAM key pair, so the first field is a SecretId / Access Key ID.
 * The vendor declares the wording so the editor needs no vendor table.
 */
export interface ModelProviderCredentialLabel {
  label: string
  labels?: Record<string, string>
  placeholder?: string
  placeholders?: Record<string, string>
  hint?: string
  hints?: Record<string, string>
  // Backend model types ("KnowledgeQA", "Rerank", ...); empty = all.
  model_types?: string[]
  required?: boolean
}

export interface ModelProviderExtraField {
  key: string
  label: string
  labels?: Record<string, string>
  type: 'string' | 'number' | 'boolean' | 'select' | 'password' | string
  required?: boolean
  default?: string
  placeholder?: string
  placeholders?: Record<string, string>
  options?: ModelProviderExtraFieldOption[]
  // Backend model types ("KnowledgeQA", "Embedding", "Rerank", "VLLM", "ASR"); empty = all.
  model_types?: string[]
  // Secret values are never echoed back; they are stored as the app_secret credential.
  secret?: boolean
}

// 厂商内置模型目录条目。Mirrors handler.ModelCatalogEntryDTO.
export interface ModelCatalogEntry {
  id: string
  name: string
  type: string
  api?: string
  reasoning?: boolean
  input?: string[]
  context_window?: number
  max_output_tokens?: number
  dimension?: number
  thinking_levels?: string[]
  cost?: Record<string, unknown>
  // Vendor page these facts came from, for the "read the docs" link.
  source?: string
}

export interface ModelProviderThinking {
  format: string
  levels: string[]
}

// 模型厂商信息类型。Mirrors handler.ModelProviderDTO — the frontend keeps no
// vendor table of its own; everything rendered for a vendor comes from here.
export interface ModelProviderOption {
  value: string // provider 标识符
  label: string // 显示名称（英文 / 默认）
  labels?: Record<string, string> // 按 locale 的显示名称
  description: string // 描述
  descriptions?: Record<string, string>
  website?: string
  pricePage?: string
  icon?: string // data:image/svg+xml;base64,... 可直接用于 <img src>
  api?: string
  auth?: string
  requiresAuth?: boolean
  fixedEndpoint?: boolean
  defaultUrls: Record<string, string> // 按模型类型区分的默认 URL
  modelTypes: string[] // 支持的模型类型
  extraFields?: ModelProviderExtraField[]
  credentialLabels?: ModelProviderCredentialLabel[]
  models?: ModelCatalogEntry[]
  thinking?: ModelProviderThinking
  order?: number
}

export async function listModelProviders(modelType?: string): Promise<ModelProviderOption[]> {
  const query = modelType ? '?model_type=' + encodeURIComponent(modelType) : ''
  const response = await request('models/providers' + query, undefined, undefined, 'GET')
  const { data } = await response.json()
  if (!Array.isArray(data)) throw new Error('服务商列表格式无效')
  return data
}
