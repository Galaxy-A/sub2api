import type { HallCardMetrics, HallDetectionDetail } from '@/api/hallDetections'

export type HallGroupCategory = 'all' | 'a_group' | 's_group' | 'image_group'

export type HallSortKey =
  | 'default'
  | 'rate'
  | 'unit_1k'
  | 'real_price'
  | 'latency'
  | 'cache'
  | 'success'
  | 'tps'
  | 'popularity'
  | 'stars'
  | 'custom'

export type HallSortDir = 'asc' | 'desc'

export interface HallCustomWeights {
  rate: number
  realPrice: number
  speed: number
  cache: number
  success: number
}

export interface HallFilterState {
  category: HallGroupCategory
  platform: string
  sortKey: HallSortKey
  sortDir: HallSortDir
  minStars: number
  search: string
  selectedModel: string
  selectedTools: string[]
  minGridPassPct: number
  onlyVerifiedPassed: boolean
  hideHighRate2x: boolean
  customWeights: HallCustomWeights
}

export function createDefaultHallFilterState(): HallFilterState {
  return {
    category: 'all',
    platform: '',
    sortKey: 'default',
    sortDir: 'desc',
    minStars: 0,
    search: '',
    selectedModel: '',
    selectedTools: [],
    minGridPassPct: 0,
    onlyVerifiedPassed: false,
    hideHighRate2x: false,
    customWeights: {
      rate: 25,
      realPrice: 25,
      speed: 20,
      cache: 15,
      success: 15
    }
  }
}

export function defaultDirectionForSortKey(key: HallSortKey): HallSortDir {
  switch (key) {
    case 'rate':
    case 'unit_1k':
    case 'real_price':
    case 'latency':
      return 'asc'
    default:
      return 'desc'
  }
}

export interface HallSortableEntry {
  id: number
  name: string
  description: string
  platform: string
  rateMultiplier: number
  available: boolean
  models: string[]
  detection?: HallDetectionDetail | null
  metrics?: HallCardMetrics | null
}

export function computeCombinedGridPassPct(grid?: string): number {
  if (!grid) return 0
  const s = grid.trim().toLowerCase()
  let active = 0
  let green = 0
  for (let i = 0; i < s.length; i++) {
    const ch = s[i]
    if (ch === 'g' || ch === 'y' || ch === 'r') {
      active++
      if (ch === 'g') green++
    }
  }
  if (active === 0) return 0
  return (green / active) * 100
}

function defaultCompositeScore(e: HallSortableEntry, originalIdx: number, total: number): number {
  const m = e.metrics
  if (m) {
    const sum =
      (m.score_multiplier || 0) +
      (m.score_effective_price || 0) +
      (m.speed_score || 0) +
      (m.score_cache_hit || 0) +
      (m.score_success || 0)
    if (sum > 0) return sum / 5
  }
  return Math.max(0, total - originalIdx)
}

function customWeightedScore(e: HallSortableEntry, w: HallCustomWeights): number {
  const m = e.metrics
  if (!m) return 0
  const totalW = w.rate + w.realPrice + w.speed + w.cache + w.success || 1
  return (
    ((m.score_multiplier || 0) * w.rate +
      (m.score_effective_price || 0) * w.realPrice +
      (m.speed_score || 0) * w.speed +
      (m.score_cache_hit || 0) * w.cache +
      (m.score_success || 0) * w.success) /
    totalW
  )
}

export function filterAndSortHallItems<T>(
  items: T[],
  state: HallFilterState,
  toEntry: (item: T) => HallSortableEntry
): T[] {
  const q = state.search.trim().toLowerCase()
  const modelFilter = state.selectedModel.trim().toLowerCase()
  const reqTools = state.selectedTools

  const matched: Array<{ raw: T; entry: HallSortableEntry; origIdx: number }> = []
  for (let i = 0; i < items.length; i++) {
    const raw = items[i]
    const e = toEntry(raw)
    const upperName = e.name.trim().toUpperCase()
    const isImg = Boolean(e.metrics?.is_image_group) || upperName.startsWith('I')

    if (state.category === 'image_group' && !isImg) continue
    if (state.category === 'a_group' && (isImg || (!upperName.startsWith('A') && e.platform !== 'anthropic'))) {
      continue
    }
    if (state.category === 's_group' && (isImg || !upperName.startsWith('S'))) continue
    if (state.platform && e.platform !== state.platform) continue

    if (state.minStars > 0 && (e.metrics?.stars || 0) < state.minStars) continue
    if (state.onlyVerifiedPassed) {
      const st = e.detection?.status || ''
      if (!['passed', 'verified', 'match'].includes(st)) continue
    }
    if (state.hideHighRate2x && e.rateMultiplier >= 2) continue
    if (state.minGridPassPct > 0) {
      if (computeCombinedGridPassPct(e.metrics?.combined_grid) < state.minGridPassPct) continue
    }
    if (modelFilter) {
      const hasModel =
        e.models.some((m) => m.toLowerCase() === modelFilter) ||
        (e.metrics?.model_chips || []).some(
          (c) =>
            c.model.toLowerCase() === modelFilter ||
            (c.alias || '').toLowerCase() === modelFilter
        )
      if (!hasModel) continue
    }
    if (reqTools.length > 0) {
      const passedSet = new Set((e.metrics?.passed_tools || []).map((t) => t.toLowerCase()))
      if (!reqTools.every((rt) => passedSet.has(rt.toLowerCase()))) continue
    }
    if (q) {
      const hitName = e.name.toLowerCase().includes(q)
      const hitDesc = (e.description || '').toLowerCase().includes(q)
      const hitId = String(e.id).includes(q)
      const hitModel = e.models.some((m) => m.toLowerCase().includes(q))
      if (!hitName && !hitDesc && !hitId && !hitModel) continue
    }
    matched.push({ raw, entry: e, origIdx: i })
  }

  const dirFactor = state.sortDir === 'asc' ? 1 : -1
  const total = items.length

  matched.sort((a, b) => {
    const ea = a.entry
    const eb = b.entry
    const ma = ea.metrics
    const mb = eb.metrics

    let va = 0
    let vb = 0
    let missingLast = false

    switch (state.sortKey) {
      case 'rate':
        va = ea.rateMultiplier
        vb = eb.rateMultiplier
        break
      case 'unit_1k':
        va = ma?.unit_price_1k || 0
        vb = mb?.unit_price_1k || 0
        missingLast = true
        break
      case 'real_price':
        va = ma?.effective_price_per_million || ma?.effective_multiplier || ea.rateMultiplier
        vb = mb?.effective_price_per_million || mb?.effective_multiplier || eb.rateMultiplier
        break
      case 'latency':
        va = ma?.avg_latency_ms || 0
        vb = mb?.avg_latency_ms || 0
        missingLast = true
        break
      case 'cache':
        va = ma?.cache_hit_rate_1h || 0
        vb = mb?.cache_hit_rate_1h || 0
        break
      case 'success':
        va = ma?.success_rate_1h || 0
        vb = mb?.success_rate_1h || 0
        break
      case 'tps':
        va = ma?.tps_1h || 0
        vb = mb?.tps_1h || 0
        break
      case 'popularity':
        va = ma?.popularity_share || 0
        vb = mb?.popularity_share || 0
        break
      case 'stars':
        va = ma?.stars || 0
        vb = mb?.stars || 0
        break
      case 'custom':
        va = customWeightedScore(ea, state.customWeights)
        vb = customWeightedScore(eb, state.customWeights)
        break
      case 'default':
      default:
        va = defaultCompositeScore(ea, a.origIdx, total)
        vb = defaultCompositeScore(eb, b.origIdx, total)
        break
    }

    if (missingLast) {
      if (va <= 0 && vb > 0) return 1
      if (vb <= 0 && va > 0) return -1
    }
    if (va !== vb) {
      return (va - vb) * dirFactor
    }
    return a.origIdx - b.origIdx
  })

  return matched.map((m) => m.raw)
}
