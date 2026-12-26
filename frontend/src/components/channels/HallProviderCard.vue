<template>
  <article
    class="flex flex-col justify-between rounded-2xl border border-slate-200/90 bg-[#f1f7fb] p-4 text-slate-900 shadow-sm transition-shadow hover:shadow-md dark:border-dark-700 dark:bg-dark-800/90 dark:text-gray-100"
  >
    <!-- Top Section: Title, Icons, Stars, Description -->
    <div>
      <div class="flex items-start justify-between gap-2">
        <div class="flex flex-wrap items-center gap-1.5">
          <h3 class="text-base font-bold tracking-tight text-slate-900 dark:text-white">
            {{ title }}
          </h3>
          <span v-if="subtitleId" class="text-xs text-slate-400 dark:text-gray-500">
            #{{ subtitleId }}
          </span>
          <span
            class="rounded bg-white/90 px-1.5 py-0.5 text-[10px] font-semibold uppercase text-slate-600 ring-1 ring-slate-200/80 dark:bg-dark-700 dark:text-gray-300 dark:ring-dark-600"
          >
            {{ platform }}
          </span>
          <span
            v-if="boundLabel"
            class="rounded-full bg-emerald-100 px-2 py-0.5 text-[11px] font-semibold text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-300"
          >
            {{ boundLabel }}
          </span>
          <span
            v-for="w in warnings || []"
            :key="w"
            class="rounded bg-red-100 px-1.5 py-0.5 text-[10px] font-medium text-red-700 dark:bg-red-900/40 dark:text-red-300"
          >
            {{ w }}
          </span>
        </div>

        <!-- Right Status Icons: Flame (Popular) + Wrench (Tool Checks) -->
        <div class="flex shrink-0 items-center gap-1.5">
          <span
            v-if="metrics?.is_popular"
            class="inline-flex h-5 w-5 items-center justify-center text-orange-500"
            title="Hot"
          >
            <svg viewBox="0 0 20 20" fill="currentColor" class="h-4 w-4">
              <path
                fill-rule="evenodd"
                d="M12.395 2.553a1 1 0 00-1.45-.385c-.345.23-.614.558-.822.88-.214.33-.403.713-.57 1.116-.334.804-.614 1.768-.84 2.734a31.365 31.365 0 00-.613 3.58 2.64 2.64 0 01-.945-1.067c-.328-.68-.398-1.534-.398-2.654A1 1 0 005.05 6.05 6.981 6.981 0 003 11a7 7 0 1011.95-4.95c-.592-.591-.98-.985-1.348-1.467-.363-.476-.724-1.063-1.207-2.03zM12.12 15.12A3 3 0 017 13s.879.5 2.5.5c0-1 .5-4 1.25-4.5.5 1 .786 1.293 1.371 1.879A2.99 2.99 0 0113 13a2.99 2.99 0 01-.879 2.121z"
                clip-rule="evenodd"
              />
            </svg>
          </span>
          <span
            v-if="metrics?.tool_status"
            class="inline-flex h-5 w-5 items-center justify-center"
            :class="
              metrics.tool_status === 'passed'
                ? 'text-teal-600 dark:text-teal-400'
                : metrics.tool_status === 'partial'
                  ? 'text-amber-500'
                  : 'text-red-500'
            "
            :title="`Tools: ${metrics.tool_status}`"
          >
            <svg viewBox="0 0 20 20" fill="currentColor" class="h-4 w-4">
              <path
                fill-rule="evenodd"
                d="M19 5.5a4.5 4.5 0 01-4.791 4.49c-.873-.055-1.808.128-2.368.8l-6.024 7.23a2.724 2.724 0 11-3.837-3.837L9.21 8.16c.672-.56.855-1.495.8-2.368a4.5 4.5 0 015.873-4.575c.324.105.39.51.15.752L13.34 4.66a.455.455 0 00-.11.494 3.01 3.01 0 001.617 1.617c.17.07.363.02.493-.111l2.692-2.692c.241-.241.647-.174.752.15.14.435.216.9.216 1.382z"
                clip-rule="evenodd"
              />
            </svg>
          </span>
        </div>
      </div>

      <!-- Rating Row -->
      <div
        v-if="metrics?.stars && metrics.stars > 0"
        class="mt-1 flex flex-wrap items-center gap-2 text-xs"
      >
        <span class="font-medium text-sky-700 dark:text-sky-400">
          {{ t('hallDetection.reviewsCount', { count: metrics.votes || 0 }) }}
        </span>
        <span class="inline-flex items-center gap-0.5 text-amber-400" aria-hidden="true">
          <svg
            v-for="idx in 5"
            :key="idx"
            viewBox="0 0 20 20"
            class="h-3.5 w-3.5"
            :class="
              idx <= Math.round(metrics.stars)
                ? 'fill-amber-400 text-amber-400'
                : 'fill-slate-300 text-slate-300 dark:fill-dark-600 dark:text-dark-600'
            "
          >
            <path
              d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"
            />
          </svg>
        </span>
        <span class="font-medium text-slate-600 dark:text-gray-300">
          {{ metrics.stars.toFixed(2) }} / 5
        </span>
      </div>

      <!-- Public Description -->
      <p
        v-if="description"
        class="mt-1.5 line-clamp-1 text-xs text-slate-600 dark:text-gray-300"
        :title="description"
      >
        {{ description }}
      </p>

      <!-- Soft Inner Verification & Model Chips Box -->
      <div
        class="mt-2.5 flex flex-wrap items-center justify-between gap-2.5 rounded-xl bg-[#e6f0f8]/90 px-3 py-2.5 dark:bg-dark-900/60"
      >
        <div class="flex items-center gap-2.5">
          <!-- Availability Pill -->
          <span
            class="inline-flex shrink-0 items-center gap-1.5 rounded-md px-2 py-1 text-xs font-semibold"
            :class="availabilityPillClass"
          >
            <span
              class="h-2 w-2 rounded-full"
              :class="availabilityDotClass"
            ></span>
            {{ availabilityText }}
          </span>

          <!-- Stacked 3 Verification Pills -->
          <div class="flex flex-col items-start gap-1">
            <button
              type="button"
              class="rounded-full px-2 py-0.5 text-[11px] font-semibold transition-opacity hover:opacity-80"
              :class="verificationPillClass"
              @click="emit('test-click')"
            >
              {{ verificationShortLabel }}
            </button>

            <button
              v-if="imagePromptTitle"
              type="button"
              class="inline-flex items-center gap-1 text-left text-xs font-medium text-sky-700 hover:underline dark:text-sky-400"
              @click="emit('test-click')"
            >
              <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" class="h-3.5 w-3.5 shrink-0">
                <path d="M1.5 10s3.1-5.5 8.5-5.5S18.5 10 18.5 10s-3.1 5.5-8.5 5.5S1.5 10 1.5 10z" />
                <circle cx="10" cy="10" r="2.5" />
              </svg>
              <span class="max-w-[170px] truncate" :title="imagePromptTitle">
                {{ imagePromptTitle }}
              </span>
            </button>

            <button
              v-if="detection?.text?.answer"
              type="button"
              class="rounded-full px-2 py-0.5 font-mono text-[11px] font-bold transition-opacity hover:opacity-80"
              :class="
                detection.text.result === false
                  ? 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
                  : 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-300'
              "
              :title="t('hallDetection.stageText')"
              @click="emit('test-click')"
            >
              {{ detection.text.answer }}
            </button>
          </div>
        </div>

        <!-- Model Health Chips -->
        <div v-if="displayChips.length > 0" class="flex max-w-[330px] flex-wrap items-center justify-end gap-1">
          <span
            v-for="chip in visibleChips"
            :key="chip.model || chip.alias"
            class="inline-flex items-center gap-1 rounded border border-emerald-200/80 bg-white/90 px-1.5 py-0.5 text-[11px] font-medium text-emerald-800 dark:border-dark-600 dark:bg-dark-800 dark:text-emerald-300"
            :title="chip.model"
          >
            <span>{{ chip.alias || chip.model }}</span>
            <span
              class="h-1.5 w-1.5 rounded-full"
              :class="chipDotClass(chip.health)"
            ></span>
          </span>
          <button
            v-if="displayChips.length > 4"
            type="button"
            class="rounded border border-sky-200 bg-white/90 px-1.5 py-0.5 text-[11px] font-semibold text-sky-700 hover:bg-sky-50 dark:border-dark-600 dark:bg-dark-800 dark:text-sky-300"
            @click="expandChips = !expandChips"
          >
            {{ expandChips ? '收起' : `+${displayChips.length - 4} ▾` }}
          </button>
        </div>
      </div>

      <!-- Middle Row: Multiplier | Effective Price/Rate | Avg Latency Progress -->
      <div class="mt-3 flex flex-wrap items-center gap-4">
        <div class="min-w-[72px]">
          <div class="text-[11px] text-slate-500 dark:text-gray-400">
            {{ rateTitle || t('hallDetection.rateLabel') }}
          </div>
          <div class="mt-0.5 font-mono text-xl font-extrabold text-slate-900 dark:text-white">
            {{ formatRate(rateMultiplier) }}x
          </div>
          <div
            v-if="secondaryRateText"
            class="mt-0.5 text-[11px] font-medium text-emerald-700 dark:text-emerald-400"
          >
            {{ secondaryRateText }}
          </div>
        </div>

        <div
          v-if="(metrics?.effective_price_per_million || 0) > 0 || (metrics?.effective_multiplier || 0) > 0"
          class="border-l border-slate-200/90 pl-4 dark:border-dark-700"
        >
          <div
            v-if="(metrics?.effective_price_per_million || 0) > 0"
            class="font-mono text-sm font-bold text-slate-900 dark:text-white"
          >
            <span class="text-xs font-normal text-slate-500">¥</span>
            {{ Number(metrics!.effective_price_per_million).toFixed(2) }}
            <span class="text-[11px] font-normal text-slate-400">/M</span>
          </div>
          <div
            v-if="(metrics?.effective_multiplier || 0) > 0"
            class="mt-0.5 border-t border-slate-200/80 pt-0.5 font-mono text-sm font-bold text-slate-800 dark:border-dark-700 dark:text-gray-200"
          >
            {{ Number(metrics!.effective_multiplier).toFixed(2) }}
            <span class="text-[11px] font-normal text-slate-400">x</span>
          </div>
        </div>

        <div class="min-w-[160px] flex-1">
          <div class="text-[11px] text-slate-500 dark:text-gray-400">
            {{ t('hallDetection.avgAllSamples') }}
          </div>
          <div class="mt-0.5 flex items-center gap-1.5">
            <span class="font-mono text-lg font-extrabold text-slate-900 dark:text-white">
              {{ formattedLatency }}
            </span>
            <span
              v-if="avgLatencyMs > 0"
              class="rounded bg-emerald-100 px-1 py-0.5 text-[10px] font-bold text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300"
            >
              ⚡
            </span>
          </div>
          <div class="mt-1.5 h-1.5 w-full overflow-hidden rounded-full bg-slate-200 dark:bg-dark-700">
            <div
              class="h-full rounded-full transition-all"
              :class="latencyBarColorClass"
              :style="{ width: `${latencyBarPercent}%` }"
            ></div>
          </div>
        </div>
      </div>

      <!-- Visual Evidence Row: Image Preview + 6x6 Combined Grid + Action Buttons -->
      <div class="mt-3.5 flex flex-wrap items-center justify-between gap-4">
        <div class="flex items-start gap-5">
          <!-- Image Thumbnail Card -->
          <div class="flex flex-col items-center">
            <span class="mb-1 text-[11px] text-slate-500 dark:text-gray-400">
              {{ t('hallDetection.imageLabel') }}
            </span>
            <button
              type="button"
              class="group relative flex h-[70px] w-[112px] items-center justify-center overflow-hidden rounded-lg border border-slate-200 bg-white shadow-xs dark:border-dark-600 dark:bg-dark-900"
              @click="emit('test-click')"
            >
              <img
                v-if="previewUrl"
                :src="previewUrl"
                :alt="imagePromptTitle || title"
                loading="lazy"
                class="h-full w-full object-cover transition-transform duration-200 group-hover:scale-105"
              />
              <span v-else class="text-[11px] text-slate-400">
                {{ t('hallDetection.statusNotTested') }}
              </span>
            </button>
          </div>

          <!-- 6x6 Combined Grid (36 dots) -->
          <div class="flex flex-col items-center">
            <span class="mb-1 text-[11px] text-slate-500 dark:text-gray-400">
              {{ t('hallDetection.combinedGrid') }}
            </span>
            <button
              type="button"
              class="grid grid-cols-6 gap-1 rounded-lg p-1 hover:bg-white/60 dark:hover:bg-dark-700/50"
              :title="t('hallDetection.combinedGrid')"
              @click="emit('test-click')"
            >
              <span
                v-for="(cell, idx) in gridCells"
                :key="idx"
                class="h-2.5 w-2.5 rounded-full"
                :class="gridDotClass(cell)"
              ></span>
            </button>
          </div>
        </div>

        <!-- Right Action Stack -->
        <div class="ml-auto flex flex-col gap-2">
          <button
            type="button"
            class="min-w-[96px] rounded-lg border px-3.5 py-1.5 text-xs font-semibold transition-colors"
            :class="
              primaryActionSecondaryStyle
                ? 'border-slate-300 bg-white text-slate-800 hover:bg-slate-50 dark:border-dark-600 dark:bg-dark-700 dark:text-gray-100'
                : 'border-sky-600 bg-sky-50/90 text-sky-800 hover:bg-sky-100 dark:border-sky-500 dark:bg-sky-900/40 dark:text-sky-200'
            "
            @click="emit('primary-click')"
          >
            {{ primaryActionLabel }}
          </button>
          <button
            type="button"
            class="min-w-[96px] rounded-lg border border-slate-300 bg-white px-3.5 py-1.5 text-xs font-semibold text-slate-700 transition-colors hover:bg-slate-50 dark:border-dark-600 dark:bg-dark-700 dark:text-gray-200 dark:hover:bg-dark-600"
            @click="emit('test-click')"
          >
            {{ t('hallDetection.testBtn') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Bottom Row: 3 SVG Ring Gauges + Latency Sparkline -->
    <div class="mt-3.5 flex flex-wrap items-end justify-between gap-3 border-t border-slate-200/70 pt-3 dark:border-dark-700">
      <!-- 3 Donut Gauges -->
      <div class="flex items-center gap-3.5">
        <div
          v-for="ring in rings"
          :key="ring.label"
          class="flex flex-col items-center"
        >
          <div class="relative flex h-12 w-12 items-center justify-center">
            <svg viewBox="0 0 44 44" class="h-12 w-12 -rotate-90">
              <circle
                cx="22"
                cy="22"
                r="18"
                fill="none"
                stroke-width="3.6"
                class="stroke-slate-200 dark:stroke-dark-700"
              />
              <circle
                cx="22"
                cy="22"
                r="18"
                fill="none"
                stroke-width="3.6"
                stroke-linecap="round"
                :class="ring.strokeClass"
                :stroke-dasharray="ringCircumference"
                :stroke-dashoffset="ringCircumference * (1 - ring.progress)"
              />
            </svg>
            <span class="absolute font-mono text-[10px] font-bold text-slate-800 dark:text-gray-100">
              {{ ring.valueText }}
            </span>
          </div>
          <span class="mt-1 text-[10px] text-slate-500 dark:text-gray-400">
            {{ ring.label }}
          </span>
        </div>
      </div>

      <!-- Right SVG Sparkline -->
      <div class="min-w-[180px] flex-1">
        <svg
          v-if="sparklinePath"
          viewBox="0 0 260 40"
          preserveAspectRatio="none"
          class="h-10 w-full overflow-visible"
        >
          <line
            x1="0"
            :y1="sparklineMeanY"
            x2="260"
            :y2="sparklineMeanY"
            stroke-width="1"
            stroke-dasharray="3 3"
            class="stroke-sky-300 dark:stroke-sky-700"
          />
          <polyline
            fill="none"
            stroke-width="1.8"
            stroke-linejoin="round"
            stroke-linecap="round"
            class="stroke-emerald-500"
            :points="sparklinePath"
          />
        </svg>
        <div
          v-else
          class="flex h-10 items-center justify-center text-[11px] text-slate-400"
        >
          —
        </div>
        <div class="mt-1 flex items-center gap-3 text-[10px] text-slate-500 dark:text-gray-400">
          <span class="inline-flex items-center gap-1">
            <i class="inline-block h-0.5 w-3 bg-sky-400"></i>
            {{ t('hallDetection.probeLegend') }}
          </span>
          <span class="inline-flex items-center gap-1">
            <i class="inline-block h-0.5 w-3 bg-emerald-500"></i>
            {{ t('hallDetection.avgAllSamples') }}
          </span>
        </div>
      </div>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  resolveHallArtifactUrl,
  type HallCardMetrics,
  type HallDetectionDetail,
  type HallModelChip
} from '@/api/hallDetections'

const props = defineProps<{
  title: string
  subtitleId?: number
  platform: string
  description?: string
  available: boolean
  availabilityUnknown?: boolean
  visibleInHall?: boolean
  rateMultiplier: number
  rateTitle?: string
  secondaryRateText?: string
  boundLabel?: string
  warnings?: string[]
  models?: string[]
  detection?: HallDetectionDetail | null
  metrics?: HallCardMetrics | null
  timeRangeLabel?: string
  primaryActionLabel: string
  primaryActionSecondaryStyle?: boolean
}>()

const emit = defineEmits<{
  (e: 'primary-click'): void
  (e: 'test-click'): void
}>()

const { t, locale } = useI18n()
const expandChips = ref(false)
const ringCircumference = 2 * Math.PI * 18

const isListedUnprobed = computed(
  () => !props.available && Boolean(props.availabilityUnknown) && props.visibleInHall !== false
)

const availabilityPillClass = computed(() => {
  if (props.available) {
    return 'bg-emerald-100/90 text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-300'
  }
  if (isListedUnprobed.value) {
    return 'bg-amber-100/90 text-amber-800 dark:bg-amber-900/40 dark:text-amber-300'
  }
  return 'bg-red-100/90 text-red-700 dark:bg-red-900/40 dark:text-red-300'
})

const availabilityDotClass = computed(() => {
  if (props.available) return 'bg-emerald-500'
  if (isListedUnprobed.value) return 'bg-amber-500'
  return 'bg-red-500'
})

const availabilityText = computed(() => {
  if (props.available) return t('hallDetection.availableTag')
  if (isListedUnprobed.value) return t('hallDetection.probeUnknownTag')
  return t('hallDetection.offlineTag')
})

const previewUrl = computed(() =>
  resolveHallArtifactUrl(props.detection?.image?.preview_url || props.detection?.image?.url)
)

const imagePromptTitle = computed(() => {
  const img = props.detection?.image
  if (!img) return ''
  const isZh = String(locale.value || 'zh').toLowerCase().startsWith('zh')
  return isZh ? img.title_zh || img.title_en || '' : img.title_en || img.title_zh || ''
})

const verificationPillClass = computed(() => {
  const st = props.detection?.status || ''
  if (['passed', 'verified', 'match'].includes(st)) {
    return 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/50 dark:text-emerald-300'
  }
  if (['detection_failed', 'failed', 'mismatch'].includes(st)) {
    return 'bg-red-100 text-red-700 dark:bg-red-900/50 dark:text-red-300'
  }
  if (['suspected', 'insufficient_evidence'].includes(st)) {
    return 'bg-amber-100 text-amber-800 dark:bg-amber-900/50 dark:text-amber-300'
  }
  return 'bg-slate-200/80 text-slate-600 dark:bg-dark-700 dark:text-gray-400'
})

const verificationShortLabel = computed(() => {
  const st = props.detection?.status || ''
  if (['passed', 'verified', 'match'].includes(st)) return t('hallDetection.shortVerifyPass')
  if (st === 'suspected') return t('hallDetection.statusSuspected')
  if (['detection_failed', 'failed', 'mismatch'].includes(st)) return t('hallDetection.statusFailed')
  if (st === 'insufficient_evidence') return t('hallDetection.statusInsufficient')
  return t('hallDetection.statusNotTested')
})

const displayChips = computed<HallModelChip[]>(() => {
  const base = props.metrics?.model_chips ? [...props.metrics.model_chips] : []
  const seen = new Set(base.map((c) => (c.model || c.alias || '').toLowerCase()))
  for (const m of props.models || []) {
    const key = m.toLowerCase()
    if (key && !seen.has(key)) {
      seen.add(key)
      base.push({ model: m, alias: m, health: 'healthy' })
    }
  }
  return base
})

const visibleChips = computed(() =>
  expandChips.value ? displayChips.value : displayChips.value.slice(0, 4)
)

function chipDotClass(health?: string): string {
  if (!health || health === 'healthy' || health === 'operational') return 'bg-emerald-500'
  if (health === 'degraded' || health === 'warning') return 'bg-amber-400'
  if (health === 'unhealthy' || health === 'failed') return 'bg-red-500'
  return 'bg-emerald-500'
}

function formatRate(val: number): string {
  if (!Number.isFinite(val)) return '0'
  return Number(val.toFixed(4)).toString()
}

const avgLatencyMs = computed(() => Number(props.metrics?.avg_latency_ms || 0))

const formattedLatency = computed(() => {
  if (avgLatencyMs.value <= 0) return '—'
  return `${Math.round(avgLatencyMs.value).toLocaleString()} ms`
})

const latencyBarPercent = computed(() => {
  if (props.metrics?.speed_score && props.metrics.speed_score > 0) {
    return Math.min(100, Math.max(12, Math.round(props.metrics.speed_score)))
  }
  if (avgLatencyMs.value <= 0) return 0
  return avgLatencyMs.value < 15000 ? 100 : 65
})

const latencyBarColorClass = computed(() => {
  if (avgLatencyMs.value <= 0) return 'bg-slate-300'
  if (avgLatencyMs.value <= 12000) return 'bg-emerald-500'
  if (avgLatencyMs.value <= 25000) return 'bg-amber-400'
  return 'bg-red-500'
})

const gridCells = computed<string[]>(() => {
  const raw = (props.metrics?.combined_grid || '').trim().toLowerCase()
  const out: string[] = []
  for (let i = 0; i < 36; i++) {
    out.push(raw[i] || '-')
  }
  return out
})

function gridDotClass(ch: string): string {
  if (ch === 'g') return 'bg-emerald-500'
  if (ch === 'y') return 'bg-amber-400'
  if (ch === 'r') return 'bg-red-500'
  return 'bg-slate-300 dark:bg-dark-600'
}

const rings = computed(() => {
  const cache = Math.max(0, Math.min(1, Number(props.metrics?.cache_hit_rate_1h || 0)))
  const succ = Math.max(0, Math.min(1, Number(props.metrics?.success_rate_1h || 0)))
  const tps = Math.max(0, Number(props.metrics?.tps_1h || 0))
  const tpsProgress = Math.min(1, tps / 100)
  const rng = props.timeRangeLabel || '1h'

  return [
    {
      label: `${rng} ${t('hallDetection.sortCacheHit')}`,
      valueText: cache > 0 ? `${(cache * 100).toFixed(1)}%` : '—',
      progress: cache,
      strokeClass: cache >= 0.5 ? 'stroke-emerald-500' : 'stroke-amber-400'
    },
    {
      label: `${rng} ${t('hallDetection.sortSuccess')}`,
      valueText: succ > 0 ? `${(succ * 100).toFixed(1)}%` : '—',
      progress: succ,
      strokeClass: succ >= 0.9 ? 'stroke-emerald-500' : succ >= 0.7 ? 'stroke-amber-400' : 'stroke-red-500'
    },
    {
      label: `${rng} TPS`,
      valueText: tps > 0 ? tps.toFixed(1) : '—',
      progress: tps > 0 ? Math.max(0.15, tpsProgress) : 0,
      strokeClass: 'stroke-emerald-500'
    }
  ]
})

const sparklineCoords = computed(() => {
  const pts = props.metrics?.latency_points || []
  if (pts.length < 2) return null
  const min = Math.min(...pts)
  const max = Math.max(...pts)
  const span = Math.max(1, max - min)
  const mean = pts.reduce((acc, v) => acc + v, 0) / pts.length
  const toY = (v: number) => 35 - ((v - min) / span) * 28
  const coords = pts.map((v, idx) => {
    const x = (idx / (pts.length - 1)) * 260
    const y = toY(v)
    return `${x.toFixed(1)},${y.toFixed(1)}`
  })
  return {
    points: coords.join(' '),
    meanY: Number(toY(mean).toFixed(1))
  }
})

const sparklinePath = computed(() => sparklineCoords.value?.points || '')
const sparklineMeanY = computed(() => sparklineCoords.value?.meanY ?? 28)
</script>
