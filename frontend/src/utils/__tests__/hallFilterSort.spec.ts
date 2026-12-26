import { describe, expect, it } from 'vitest'
import {
  computeCombinedGridPassPct,
  createDefaultHallFilterState,
  filterAndSortHallItems,
  type HallSortableEntry
} from '../hallFilterSort'

describe('hallFilterSort', () => {
  const sample: HallSortableEntry[] = [
    {
      id: 1,
      name: 'S042-Plus',
      description: '自营号池、缓存90%以上',
      platform: 'openai',
      rateMultiplier: 0.1,
      available: true,
      models: ['gpt-6.3-astra'],
      detection: { status: 'passed' },
      metrics: {
        stars: 4.5,
        effective_price_per_million: 0.08,
        unit_price_1k: 0.00025,
        avg_latency_ms: 8600,
        cache_hit_rate_1h: 0.93,
        success_rate_1h: 0.98,
        tps_1h: 50,
        popularity_share: 0.12,
        combined_grid: 'gggggggggy',
        passed_tools: ['function', 'web_search']
      }
    },
    {
      id: 2,
      name: 'A101-Max',
      description: 'Claude 满血分组',
      platform: 'anthropic',
      rateMultiplier: 2.0,
      available: true,
      models: ['claude-opus-4-6'],
      detection: { status: 'failed' },
      metrics: {
        stars: 3.2,
        effective_price_per_million: 1.5,
        unit_price_1k: 0.015,
        avg_latency_ms: 4200,
        cache_hit_rate_1h: 0.4,
        success_rate_1h: 0.85,
        tps_1h: 35,
        popularity_share: 0.02,
        combined_grid: 'ggrrrrrrrr',
        passed_tools: ['function']
      }
    },
    {
      id: 3,
      name: 'I009-Image',
      description: '真机生图分组',
      platform: 'openai',
      rateMultiplier: 0.25,
      available: true,
      models: ['gpt-image-1'],
      detection: { status: 'passed' },
      metrics: {
        is_image_group: true,
        stars: 4.8,
        effective_price_per_million: 0.2,
        avg_latency_ms: 12000,
        combined_grid: 'gggggggggg',
        passed_tools: ['web_search']
      }
    }
  ]

  it('computes combined grid pass percentage ignoring empty cells', () => {
    expect(computeCombinedGridPassPct('gggggggggy--')).toBeCloseTo(90)
    expect(computeCombinedGridPassPct('----')).toBe(0)
  })

  it('filters by category, hide 2x, verified pass, grid pass rate, tools, and sorts', () => {
    const base = createDefaultHallFilterState()

    expect(
      filterAndSortHallItems(sample, { ...base, category: 's_group' }, (x) => x).map((x) => x.id)
    ).toEqual([1])
    expect(
      filterAndSortHallItems(sample, { ...base, category: 'a_group' }, (x) => x).map((x) => x.id)
    ).toEqual([2])
    expect(
      filterAndSortHallItems(sample, { ...base, category: 'image_group' }, (x) => x).map((x) => x.id)
    ).toEqual([3])

    expect(
      filterAndSortHallItems(sample, { ...base, hideHighRate2x: true }, (x) => x).map((x) => x.id)
    ).toEqual([1, 3])

    expect(
      filterAndSortHallItems(
        sample,
        { ...base, onlyVerifiedPassed: true, minGridPassPct: 85, selectedTools: ['web_search'] },
        (x) => x
      ).map((x) => x.id)
    ).toEqual([1, 3])

    expect(
      filterAndSortHallItems(sample, { ...base, sortKey: 'latency', sortDir: 'asc' }, (x) => x).map(
        (x) => x.id
      )
    ).toEqual([2, 1, 3])
  })
})
