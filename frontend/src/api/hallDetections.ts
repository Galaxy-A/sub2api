import { apiClient, buildApiUrl } from './client'

export interface HallStageStatus {
  state: string
  model?: string
  reasoning_effort?: string
  finished_at?: string
  reason_code?: string
}

export interface HallDetectionImage {
  status?: string
  title_zh?: string
  title_en?: string
  token?: string
  url?: string
  preview_url?: string
}

export interface HallDetectionText {
  question?: string
  answer?: string
  result?: boolean | null
}

export interface HallDetectionDetail {
  status: string
  model?: string
  user_reason?: string
  detected_at?: string
  detection_stage?: HallStageStatus
  image_stage?: HallStageStatus
  text_stage?: HallStageStatus
  image?: HallDetectionImage
  text?: HallDetectionText
}

export interface HallImageRecord {
  id: string
  published_at: string
  verification?: string
  combined_state?: string
  detection_state?: string
  image_state?: string
  text_state?: string
  image: HallDetectionImage
}

export interface HallModelChip {
  model: string
  alias?: string
  health?: string
}

export interface HallCardMetrics {
  effective_multiplier?: number
  effective_price_per_million?: number
  unit_price_1k?: number
  stars?: number
  votes?: number
  popularity_share?: number
  is_popular?: boolean
  is_image_group?: boolean
  tool_status?: string
  passed_tools?: string[]
  avg_latency_ms?: number
  speed_score?: number
  score_multiplier?: number
  score_effective_price?: number
  score_cache_hit?: number
  score_success?: number
  cache_hit_rate_1h?: number
  success_rate_1h?: number
  tps_1h?: number
  combined_grid?: string
  model_chips?: HallModelChip[]
  latency_points?: number[]
}

export interface HallPublicGroupDetection {
  group_id: number
  group_name: string
  group_description?: string
  platform: string
  rate_multiplier: number
  available: boolean
  models?: string[]
  detection?: HallDetectionDetail
  metrics?: HallCardMetrics
}

export function resolveHallArtifactUrl(rawPath?: string): string {
  if (!rawPath) return ''
  const trimmed = rawPath.trim()
  if (!trimmed) return ''
  if (trimmed.startsWith('/api/v1/')) {
    return buildApiUrl(trimmed.slice('/api/v1'.length))
  }
  return trimmed
}

export async function getPublicGroupDetections(): Promise<
  Record<number, HallPublicGroupDetection>
> {
  const { data } = await apiClient.get<Record<number, HallPublicGroupDetection>>(
    '/hall-detections/groups'
  )
  return data || {}
}

export async function getPublicGroupImages(localGroupId: number): Promise<HallImageRecord[]> {
  const { data } = await apiClient.get<HallImageRecord[]>(
    `/hall-detections/groups/${localGroupId}/images`
  )
  return data || []
}
