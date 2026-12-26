import { apiClient } from '../client'
import type { HallCardMetrics, HallDetectionDetail, HallImageRecord } from '../hallDetections'

export interface UpstreamHallSettings {
  base_url: string
  hall_api_key_configured: boolean
  hall_api_key_masked: string
  proxy_id?: number | null
  auto_sync_enabled: boolean
  interval_minutes: number
  default_profit_margin: number
  auto_pause_unavailable: boolean
  last_sync_at?: string
  last_sync_error?: string
}

export interface UpdateUpstreamHallSettingsPayload {
  base_url: string
  hall_api_key?: string
  clear_hall_api_key?: boolean
  proxy_id?: number | null
  auto_sync_enabled: boolean
  interval_minutes: number
  default_profit_margin: number
  auto_pause_unavailable: boolean
}

export interface UpstreamHallBindingView {
  account_id: number
  account_name: string
  account_platform: string
  account_status: string
  schedulable: boolean
  account_rate_multiplier: number
  local_group_id: number
  local_group_name: string
  local_group_rate_multiplier: number
  local_group_status: string
  upstream_base_url: string
  upstream_group_id: number
  upstream_code: string
  upstream_platform: string
  profit_margin: number
  sync_models: boolean
  auto_sync_price: boolean
  auto_pause_unavailable: boolean
  paused_by_hall?: boolean
  last_upstream_rate: number
  last_sale_rate: number
  last_available: boolean
  last_availability_unknown?: boolean
  last_synced_at?: string
  last_sync_error?: string
  detection?: HallDetectionDetail
  metrics?: HallCardMetrics
}

export interface UpstreamHallCatalogItem {
  group_id: number
  code: string
  public_detail: string
  platform: string
  subscription_type: string
  rate_multiplier: number
  available: boolean
  availability_unknown?: boolean
  visible_in_hall: boolean
  models: string[]
  avg_ttft_ms: number
  output_tps: number
  probe_success_rate_6h: number
  cache_hit_rate: number
  model_detection_status?: string
  model_detection_model?: string
  detection?: HallDetectionDetail
  metrics?: HallCardMetrics
  warnings?: string[]
  local_bindings?: UpstreamHallBindingView[]
}

export type HallTimeRange = '1h' | '6h' | '24h' | '7d'

export interface UpstreamHallCatalogResponse {
  base_url: string
  range?: HallTimeRange
  generated_at: string
  fetched_at: string
  total: number
  items: UpstreamHallCatalogItem[]
}

export interface UpsertUpstreamHallBindingPayload {
  upstream_group_id: number
  account_id: number
  account_name?: string
  api_key?: string
  concurrency?: number
  priority?: number
  proxy_id?: number | null
  replace_groups?: boolean
  local_group_id: number
  group_name?: string
  group_description?: string
  is_exclusive?: boolean
  profit_margin: number
  sync_models: boolean
  auto_sync_price: boolean
  auto_pause_unavailable: boolean
}

export interface UpstreamHallSyncResult {
  total_bound: number
  updated_accounts: number
  updated_groups: number
  paused_accounts: number
  resumed_accounts: number
  failed_count: number
  synced_at: string
}

export async function getSettings(): Promise<UpstreamHallSettings> {
  const { data } = await apiClient.get<UpstreamHallSettings>('/admin/upstream-hall/settings')
  return data
}

export async function updateSettings(
  payload: UpdateUpstreamHallSettingsPayload
): Promise<UpstreamHallSettings> {
  const { data } = await apiClient.put<UpstreamHallSettings>(
    '/admin/upstream-hall/settings',
    payload
  )
  return data
}

export async function getCatalog(
  refresh: boolean = false,
  range: HallTimeRange = '1h'
): Promise<UpstreamHallCatalogResponse> {
  const params: Record<string, string> = { range }
  if (refresh) params.refresh = 'true'
  const { data } = await apiClient.get<UpstreamHallCatalogResponse>(
    '/admin/upstream-hall/catalog',
    { params }
  )
  return data
}

export async function listBindings(): Promise<UpstreamHallBindingView[]> {
  const { data } = await apiClient.get<UpstreamHallBindingView[]>('/admin/upstream-hall/bindings')
  return data
}

export async function upsertBinding(
  payload: UpsertUpstreamHallBindingPayload
): Promise<UpstreamHallBindingView> {
  const { data } = await apiClient.post<UpstreamHallBindingView>(
    '/admin/upstream-hall/bindings',
    payload
  )
  return data
}

export async function removeBinding(accountId: number): Promise<void> {
  await apiClient.delete(`/admin/upstream-hall/bindings/${accountId}`)
}

export async function getProviderImages(upstreamGroupId: number): Promise<HallImageRecord[]> {
  const { data } = await apiClient.get<HallImageRecord[]>(
    `/admin/upstream-hall/providers/${upstreamGroupId}/images`
  )
  return data || []
}

export async function syncNow(): Promise<UpstreamHallSyncResult> {
  const { data } = await apiClient.post<UpstreamHallSyncResult>('/admin/upstream-hall/sync')
  return data
}

export default {
  getSettings,
  updateSettings,
  getCatalog,
  getProviderImages,
  listBindings,
  upsertBinding,
  removeBinding,
  syncNow
}
