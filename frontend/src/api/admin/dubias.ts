import { apiClient, buildApiUrl } from '@/api/client'
import { ADMIN_UI_REQUEST_HEADER } from '@/api/adminUIRequest'
import {
  completionHeaders, fetchModelList, requestEndpoint,
  type DubiasFormat, type DubiasRequestConfig, type DubiasServiceTier, type TokenizerReport,
} from '@/features/dubias/upstream/dubiasShared.js'

export type DubiasTarget = 'account' | 'channel_monitor'
export type DubiasOutcome = 'match' | 'mismatch' | 'low' | 'not_model' | 'unscorable' | 'unlisted' | 'error'
export type FingerprintFilter = 'alert' | 'enabled' | 'match' | 'mismatch' | 'low' | 'unlisted' | 'unchecked'
export type ConnectionMode = 'auto' | 'direct' | 'proxy' | 'worker'
export type Route = Exclude<ConnectionMode, 'auto'>

export interface DubiasOptionsConfig {
  model?: string
  format: DubiasFormat
  effort: string
  service_tier: DubiasServiceTier
  stream: boolean
  parallel: boolean
  relaxed: boolean
  auto_verify: boolean
  tokenizer_probe: boolean
  image_mode: boolean
  share_stats: boolean
}

export function defaultOptions(provider?: string, responses = false): DubiasOptionsConfig {
  return {
    format: provider === 'anthropic' ? 'anthropic' : provider === 'gemini' ? 'gemini' : responses ? 'responses' : 'openai',
    effort: '', service_tier: 'default', stream: true, parallel: true, relaxed: true,
    auto_verify: true, tokenizer_probe: false, image_mode: false, share_stats: false,
  }
}

export interface DubiasAccountConfig {
  enabled: boolean
  interval_seconds: number
  model?: string
  options: DubiasOptionsConfig
}

export interface DubiasAccountConfigPayload {
  enabled: boolean
  interval_seconds: number
  model?: string
  options?: Omit<DubiasOptionsConfig, 'format'> & { format?: DubiasFormat }
}

export type DubiasMonitorConfig = DubiasAccountConfig

export interface DubiasFingerprintSummary extends DubiasAccountConfig {
  target_type: DubiasTarget
  target_id: number
  tested_model: string
  top_model: string
  top_display_name: string
  outcome: DubiasOutcome | ''
  probability: number | null
  ranking_score: number | null
  used_outputs: number
  detector_version: string
  error_message: string
  alert_active: boolean
  alert_acknowledged: boolean
  last_checked_at: string | null
}

export interface DubiasAccountAlertItem extends DubiasFingerprintSummary {
  account_id: number
  account_name: string
  platform: string
  account_type: string
}

export interface DubiasBatchRunAccountItem {
  account_id: number
  summary?: DubiasFingerprintSummary | null
  error?: string
}

export interface DubiasBankInfo {
  built_at: string
  reference_sha256?: string
  model_count: number
  models: Array<{
    id: string; display_name: string; family: string; family_name: string
    response_count: number; added_at?: string
  }>
}

export interface Challenge { id: string; expected_count: number; prompt: string }
export interface DubiasAnalysis {
  prediction: string
  prediction_name: string
  probability: number | null
  ranking_score: number | null
  used_outputs: number
  results: Array<{ model: string; display_name: string; score: number; probability: number | null }>
  sequence: { autocorrelation: number; small_step_share: number; model_like: boolean } | null
}
export interface AnalysisResult {
  analysis: DubiasAnalysis
  outcome: Exclude<DubiasOutcome, 'error'>
  detector_version?: string
}

export interface SaveDubiasRecordPayload {
  target_type?: DubiasTarget
  target_id?: number
  tested_model: string
  options: DubiasOptionsConfig
  analysis?: DubiasAnalysis | null
  outcome: DubiasOutcome
  tokenizer_report?: TokenizerReport | null
  error_message?: string
  api_host_hash?: string
  share_stats?: boolean
}

const root = '/admin/dubias'
export const dubiasAPI = {
  async bankInfo(refresh = false) {
    return (await apiClient.get<DubiasBankInfo>(`${root}/bank-info`, { params: { refresh: refresh || undefined } })).data
  },
  async challenges(signal: AbortSignal) {
    return (await apiClient.get<{ challenges: Challenge[] }>(`${root}/challenges`, { params: { count: 3 }, signal })).data.challenges
  },
  async tokenizerBank(signal: AbortSignal) {
    return (await apiClient.get<unknown>(`${root}/tokenizer-bank`, { signal })).data
  },
  async analyze(payload: {
    outputs: Array<{ text: string; expected_count: number }>; strict: boolean; requested_model: string
  }, signal: AbortSignal) {
    return (await apiClient.post<AnalysisResult>(`${root}/analyze`, payload, { signal })).data
  },
  async saveRecord(payload: SaveDubiasRecordPayload, signal?: AbortSignal) {
    return (await apiClient.post<DubiasFingerprintSummary | null>(`${root}/records`, payload, { signal })).data
  },
  async getRecord(type: DubiasTarget, id: number) {
    return (await apiClient.get<DubiasFingerprintSummary | null>(`${root}/records/${type}/${id}`)).data
  },
  async batchGetRecords(target_type: DubiasTarget, target_ids: number[]) {
    const { data } = await apiClient.post<{ items: Record<string, DubiasFingerprintSummary> }>(
      `${root}/records/batch`, { target_type, target_ids },
    )
    return data.items
  },
  async listAlerts() {
    return (await apiClient.get<{ items: DubiasAccountAlertItem[] }>(`${root}/alerts`)).data.items
  },
  async ackAlert(accountId: number) {
    await apiClient.post(`${root}/alerts/${accountId}/ack`)
  },
  async updateAccountConfig(accountId: number, config: DubiasAccountConfigPayload) {
    return (await apiClient.put<DubiasFingerprintSummary>(`${root}/accounts/${accountId}/config`, config)).data
  },
  async batchUpdateAccountConfig(payload: { account_ids: number[] } & DubiasAccountConfigPayload) {
    return (await apiClient.post<{ items: Record<string, DubiasFingerprintSummary> }>(`${root}/accounts/batch-config`, payload)).data.items
  },
  async runAccount(accountId: number, model?: string) {
    return (await apiClient.post<DubiasFingerprintSummary>(`${root}/accounts/${accountId}/run`, { model: model || '' }, { timeout: 300000 })).data
  },
  async batchRunAccounts(payload: { account_ids: number[]; model?: string }) {
    return (await apiClient.post<{ results: DubiasBatchRunAccountItem[] }>(`${root}/accounts/batch-run`, payload, { timeout: 300000 })).data.results
  },
}

export default dubiasAPI

export interface Connection {
  mode: ConnectionMode
  workerUrl: string
  account_id?: number
  monitor_id?: number
  onHostHash?: (hash: string) => void
}

const externalRequest: RequestInit = {
  credentials: 'omit', mode: 'cors', referrerPolicy: 'no-referrer', cache: 'no-store', redirect: 'error',
}

export async function checkWorker(workerUrl: string, signal: AbortSignal) {
  const response = await fetch(new URL(workerUrl), {
    ...externalRequest, signal: AbortSignal.any([signal, AbortSignal.timeout(8000)]),
  })
  if (!response.ok) return false
  const { service } = await response.json()
  return service === 'dubias-api-proxy' || service === 'fingerpoint-api-proxy'
}

export function createTransport(connection: Connection, route: Route) {
  return async (url: string, config: DubiasRequestConfig, body?: Record<string, unknown>, signal?: AbortSignal) => {
    const method = body ? 'POST' : 'GET'
    const { account_id, monitor_id } = connection
    const managed = !!(account_id || monitor_id)
    if (managed || route === 'proxy') {
      const headers: Record<string, string> = {
        'Content-Type': 'application/json', [ADMIN_UI_REQUEST_HEADER]: '1',
        Authorization: `Bearer ${localStorage.getItem('auth_token') || ''}`,
      }
      if (!managed && config.apiKey) headers['X-Dubias-Upstream-Key'] = config.apiKey
      const response = await fetch(buildApiUrl('/admin/dubias/proxy'), {
        method: 'POST', headers, signal, redirect: 'error', cache: 'no-store',
        body: JSON.stringify({ url, format: config.format, method, body, account_id, monitor_id }),
      })
      const hash = response.headers.get('X-Dubias-Api-Host-Hash')
      if (managed && hash && /^[a-f0-9]{64}$/.test(hash)) connection.onHostHash?.(hash)
      return response
    }
    if (route === 'worker') {
      return fetch(new URL(connection.workerUrl), {
        ...externalRequest, method: 'POST', signal,
        headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${config.apiKey}` },
        body: JSON.stringify({ url, format: config.format, body, method: body ? undefined : 'GET' }),
      })
    }
    const headers = completionHeaders(config, config.apiKey, !!body && !!config.stream)
    if (config.format === 'anthropic') headers['anthropic-dangerous-direct-browser-access'] = 'true'
    return fetch(url, { ...externalRequest, method, headers, body: JSON.stringify(body), signal })
  }
}

// A readable HTTP error (e.g. 400 for the empty body) also proves CORS works.
export async function resolveRoute(connection: Connection, config: DubiasRequestConfig, signal: AbortSignal): Promise<Route> {
  if (connection.account_id || connection.monitor_id) return 'proxy'
  if (connection.mode !== 'auto') return connection.mode
  const url = requestEndpoint(config)
  try {
    const probe = await createTransport(connection, 'direct')(
      url, config, {}, AbortSignal.any([signal, AbortSignal.timeout(8000)]),
    )
    void probe.body?.cancel()
    return 'direct'
  } catch (error) {
    if (signal.aborted) throw error
    return 'proxy'
  }
}

export function listModels(connection: Connection, config: DubiasRequestConfig, signal: AbortSignal) {
  return fetchModelList(config, async (url, request, requestSignal, page) => {
    const endpoint = new URL(url)
    if (page) endpoint.searchParams.set(page.param ?? 'after_id', page.afterId)
    const route = connection.mode === 'auto' ? 'direct' : connection.mode
    try {
      return await createTransport(connection, route)(endpoint.href, request, undefined, requestSignal)
    } catch (error) {
      if (connection.mode !== 'auto' || requestSignal?.aborted) throw error
      return createTransport(connection, 'proxy')(endpoint.href, request, undefined, requestSignal)
    }
  }, signal)
}
