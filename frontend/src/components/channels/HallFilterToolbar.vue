<template>
  <div class="space-y-3">
    <!-- Row 1: Group Category Pills + Platform + Time Dimension (1h / 6h / 24h / 7d) + Extra Slot -->
    <div class="flex flex-wrap items-center justify-between gap-2.5">
      <div class="flex flex-wrap items-center gap-1.5">
        <button
          v-for="cat in categoryOptions"
          :key="cat.value"
          type="button"
          class="rounded-md border px-2.5 py-1 text-xs font-medium transition-colors"
          :class="
            state.category === cat.value
              ? 'border-sky-600 bg-[#dff0fa] font-semibold text-sky-900 dark:border-sky-500 dark:bg-sky-900/40 dark:text-sky-200'
              : 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'
          "
          @click="updateField('category', cat.value)"
        >
          {{ cat.label }}
        </button>

        <select
          v-if="platforms.length > 1"
          :value="state.platform"
          class="rounded-md border border-slate-200 bg-white px-2.5 py-1 text-xs text-slate-700 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300"
          @change="updateField('platform', ($event.target as HTMLSelectElement).value)"
        >
          <option value="">{{ t('hallDetection.allPlatforms') }}</option>
          <option v-for="p in platforms" :key="p" :value="p">{{ p.toUpperCase() }}</option>
        </select>
      </div>

      <div class="flex flex-wrap items-center gap-2.5">
        <div v-if="showTimeRange" class="flex items-center gap-1.5">
          <span class="text-xs text-slate-500 dark:text-gray-400">
            {{ t('hallDetection.timeDimension') }}
          </span>
          <button
            v-for="rng in timeRanges"
            :key="rng"
            type="button"
            class="rounded-md border px-2.5 py-1 text-xs font-medium transition-colors"
            :class="
              timeRange === rng
                ? 'border-sky-600 bg-[#dff0fa] font-semibold text-sky-900 dark:border-sky-500 dark:bg-sky-900/40 dark:text-sky-200'
                : 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'
            "
            @click="emit('update:timeRange', rng)"
          >
            {{ rng }}
          </button>
        </div>

        <slot name="extra-controls"></slot>
      </div>
    </div>

    <!-- Row 2: Multi-Dimensional Sort Pills + Min Star Rating + Custom Weights -->
    <div class="flex flex-wrap items-center gap-1.5">
      <span class="mr-1 text-xs text-slate-500 dark:text-gray-400">
        {{ t('hallDetection.sortLabel') }}
      </span>
      <button
        v-for="opt in sortOptions"
        :key="opt.key"
        type="button"
        class="rounded-md border px-2.5 py-1 text-xs font-medium transition-colors"
        :class="
          state.sortKey === opt.key
            ? 'border-sky-600 bg-[#dff0fa] font-semibold text-sky-900 dark:border-sky-500 dark:bg-sky-900/40 dark:text-sky-200'
            : 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'
        "
        @click="handleSortClick(opt.key)"
      >
        {{ opt.label }}
        <span v-if="state.sortKey === opt.key" class="ml-0.5 font-bold">
          {{ state.sortDir === 'asc' ? '↑' : '↓' }}
        </span>
      </button>

      <div class="ml-1 inline-flex items-center gap-1.5">
        <span class="text-xs text-slate-500 dark:text-gray-400">
          {{ t('hallDetection.minStarsLabel') }}
        </span>
        <select
          :value="state.minStars"
          class="rounded-md border border-slate-200 bg-white px-2.5 py-1 text-xs text-slate-700 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300"
          @change="updateField('minStars', Number(($event.target as HTMLSelectElement).value))"
        >
          <option :value="0">{{ t('hallDetection.unlimited') }}</option>
          <option :value="4.5">≥ 4.5 ★</option>
          <option :value="4">≥ 4.0 ★</option>
          <option :value="3.5">≥ 3.5 ★</option>
          <option :value="3">≥ 3.0 ★</option>
          <option :value="2">≥ 2.0 ★</option>
        </select>
      </div>
    </div>

    <!-- Custom Weight Sliders (Expanded when sortKey === 'custom') -->
    <div
      v-if="state.sortKey === 'custom'"
      class="grid grid-cols-2 gap-3 rounded-xl border border-sky-200 bg-sky-50/50 p-3 text-xs sm:grid-cols-5 dark:border-sky-800/50 dark:bg-sky-950/20"
    >
      <div v-for="w in weightFields" :key="w.key">
        <div class="mb-1 flex justify-between text-slate-600 dark:text-gray-300">
          <span>{{ w.label }}</span>
          <span class="font-mono font-semibold">{{ state.customWeights[w.key] }}</span>
        </div>
        <input
          type="range"
          min="0"
          max="100"
          step="5"
          :value="state.customWeights[w.key]"
          class="w-full accent-sky-600"
          @input="updateWeight(w.key, Number(($event.target as HTMLInputElement).value))"
        />
      </div>
    </div>

    <!-- Row 3: Hall Top Pagination + Page Size + Tool Capability Multi-Select -->
    <nav
      class="flex flex-wrap items-center justify-between gap-2.5 pt-0.5 text-xs text-slate-600 dark:text-gray-400"
      :aria-label="t('hallDetection.paginationAria')"
    >
      <div class="flex flex-wrap items-center gap-2.5">
        <span class="font-mono">
          {{ rangeDisplay }}
        </span>

        <label class="inline-flex items-center gap-1.5">
          <span>{{ t('hallDetection.perPage') }}</span>
          <select
            :value="pageSize"
            class="rounded-md border border-slate-200 bg-white px-2 py-1 text-xs text-slate-700 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200"
            @change="emit('update:pageSize', Number(($event.target as HTMLSelectElement).value))"
          >
            <option v-for="sz in [10, 20, 50, 100]" :key="sz" :value="sz">{{ sz }}</option>
          </select>
        </label>

        <!-- Tool Capability Dropdown -->
        <div v-if="availableTools.length > 0" class="relative">
          <button
            type="button"
            class="inline-flex items-center gap-1 rounded-md border px-2.5 py-1 text-xs font-medium transition-colors"
            :class="
              state.selectedTools.length > 0
                ? 'border-sky-600 bg-[#dff0fa] text-sky-900 dark:border-sky-500 dark:bg-sky-900/40 dark:text-sky-200'
                : 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200'
            "
            @click="showToolsMenu = !showToolsMenu"
          >
            <span>
              {{ t('hallDetection.toolsFilter') }}
              <template v-if="state.selectedTools.length > 0">
                ({{ state.selectedTools.length }})
              </template>
            </span>
            <span>▾</span>
          </button>

          <div
            v-if="showToolsMenu"
            class="absolute left-0 z-30 mt-1.5 w-60 rounded-xl border border-slate-200 bg-white p-2.5 shadow-lg dark:border-dark-600 dark:bg-dark-800"
          >
            <div class="mb-1.5 flex items-center justify-between px-1 text-[11px] text-slate-500">
              <span>{{ t('hallDetection.toolsRequirePassed') }}</span>
              <button
                v-if="state.selectedTools.length > 0"
                type="button"
                class="text-sky-600 hover:underline dark:text-sky-400"
                @click="updateField('selectedTools', [])"
              >
                {{ t('hallDetection.clearBtn') }}
              </button>
            </div>
            <div class="max-h-52 space-y-1 overflow-y-auto">
              <label
                v-for="tool in availableTools"
                :key="tool"
                class="flex cursor-pointer items-center gap-2 rounded px-1.5 py-1 text-xs text-slate-700 hover:bg-slate-50 dark:text-gray-200 dark:hover:bg-dark-700"
              >
                <input
                  type="checkbox"
                  :checked="state.selectedTools.includes(tool)"
                  class="rounded border-slate-300 text-sky-600"
                  @change="toggleTool(tool)"
                />
                <span class="font-mono">{{ tool }}</span>
              </label>
            </div>
          </div>
        </div>
      </div>

      <div class="flex items-center gap-2">
        <button
          type="button"
          class="rounded-md border border-slate-200 bg-white px-2.5 py-1 text-xs text-slate-700 hover:bg-slate-50 disabled:opacity-45 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200"
          :disabled="page <= 1"
          @click="emit('update:page', page - 1)"
        >
          {{ t('hallDetection.prevPage') }}
        </button>

        <label class="inline-flex items-center gap-1.5">
          <span>{{ t('hallDetection.pageLabel') }}</span>
          <select
            :value="page"
            class="rounded-md border border-slate-200 bg-white px-2 py-1 text-xs text-slate-700 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200"
            @change="emit('update:page', Number(($event.target as HTMLSelectElement).value))"
          >
            <option v-for="p in totalPages" :key="p" :value="p">
              {{ p }} / {{ totalPages }}
            </option>
          </select>
        </label>

        <button
          type="button"
          class="rounded-md border border-slate-200 bg-white px-2.5 py-1 text-xs text-slate-700 hover:bg-slate-50 disabled:opacity-45 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200"
          :disabled="page >= totalPages"
          @click="emit('update:page', page + 1)"
        >
          {{ t('hallDetection.nextPage') }}
        </button>
      </div>
    </nav>

    <!-- Row 4: Search Input + Model Selector -->
    <div class="flex flex-col gap-2.5 sm:flex-row">
      <div class="relative flex-1">
        <Icon
          name="search"
          size="sm"
          class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400"
        />
        <input
          :value="state.search"
          type="text"
          class="input w-full pl-9 text-sm"
          :placeholder="t('hallDetection.searchNameOrDesc')"
          @input="updateField('search', ($event.target as HTMLInputElement).value)"
        />
      </div>

      <select
        :value="state.selectedModel"
        class="input w-full text-sm sm:w-64"
        @change="updateField('selectedModel', ($event.target as HTMLSelectElement).value)"
      >
        <option value="">{{ t('hallDetection.modelSelectPlaceholder') }}</option>
        <option v-for="m in availableModels" :key="m" :value="m">{{ m }}</option>
      </select>
    </div>

    <!-- Row 5: Grid Pass Rate Slider + Verified Passed Switch + Hide 2x Switch -->
    <div class="grid grid-cols-1 gap-2.5 lg:grid-cols-12">
      <div
        class="flex items-center gap-3 rounded-lg border border-slate-200 bg-white px-3.5 py-2 text-xs lg:col-span-7 dark:border-dark-600 dark:bg-dark-800"
      >
        <span class="shrink-0 text-slate-600 dark:text-gray-300">
          {{ t('hallDetection.gridPassRate') }}
        </span>
        <input
          type="range"
          min="0"
          max="100"
          step="5"
          :value="state.minGridPassPct"
          class="h-1.5 flex-1 cursor-pointer accent-sky-600"
          @input="updateField('minGridPassPct', Number(($event.target as HTMLInputElement).value))"
        />
        <span class="w-10 text-right font-mono font-semibold text-slate-700 dark:text-gray-200">
          {{ state.minGridPassPct }}%
        </span>
      </div>

      <button
        type="button"
        class="flex items-center justify-center gap-2.5 rounded-lg border px-3.5 py-2 text-xs font-medium transition-colors lg:col-span-2"
        :class="
          state.onlyVerifiedPassed
            ? 'border-sky-600 bg-[#dff0fa] text-sky-900 dark:border-sky-500 dark:bg-sky-900/40 dark:text-sky-200'
            : 'border-slate-200 bg-white text-slate-700 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'
        "
        @click="updateField('onlyVerifiedPassed', !state.onlyVerifiedPassed)"
      >
        <span
          class="relative inline-flex h-4 w-7 shrink-0 items-center rounded-full transition-colors"
          :class="state.onlyVerifiedPassed ? 'bg-sky-600' : 'bg-slate-300 dark:bg-dark-600'"
        >
          <span
            class="inline-block h-3 w-3 transform rounded-full bg-white transition-transform"
            :class="state.onlyVerifiedPassed ? 'translate-x-3.5' : 'translate-x-0.5'"
          ></span>
        </span>
        <span>{{ t('hallDetection.shortVerifyPass') }}</span>
      </button>

      <button
        type="button"
        class="flex items-center justify-center gap-2.5 rounded-lg border px-3.5 py-2 text-xs font-medium transition-colors lg:col-span-3"
        :class="
          state.hideHighRate2x
            ? 'border-sky-600 bg-[#dff0fa] text-sky-900 dark:border-sky-500 dark:bg-sky-900/40 dark:text-sky-200'
            : 'border-slate-200 bg-white text-slate-700 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'
        "
        @click="updateField('hideHighRate2x', !state.hideHighRate2x)"
      >
        <span
          class="relative inline-flex h-4 w-7 shrink-0 items-center rounded-full transition-colors"
          :class="state.hideHighRate2x ? 'bg-sky-600' : 'bg-slate-300 dark:bg-dark-600'"
        >
          <span
            class="inline-block h-3 w-3 transform rounded-full bg-white transition-transform"
            :class="state.hideHighRate2x ? 'translate-x-3.5' : 'translate-x-0.5'"
          ></span>
        </span>
        <span>{{ t('hallDetection.hide2x') }}</span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { HallTimeRange } from '@/api/admin/upstreamHall'
import {
  defaultDirectionForSortKey,
  type HallCustomWeights,
  type HallFilterState,
  type HallGroupCategory,
  type HallSortKey
} from '@/utils/hallFilterSort'

const props = withDefaults(
  defineProps<{
    state: HallFilterState
    totalFiltered: number
    page: number
    pageSize: number
    platforms?: string[]
    availableModels?: string[]
    availableTools?: string[]
    showTimeRange?: boolean
    timeRange?: HallTimeRange
  }>(),
  {
    platforms: () => [],
    availableModels: () => [],
    availableTools: () => [],
    showTimeRange: false,
    timeRange: '1h'
  }
)

const emit = defineEmits<{
  (e: 'update:state', next: HallFilterState): void
  (e: 'update:page', page: number): void
  (e: 'update:pageSize', size: number): void
  (e: 'update:timeRange', rng: HallTimeRange): void
}>()

const { t } = useI18n()
const showToolsMenu = ref(false)

const timeRanges: HallTimeRange[] = ['1h', '6h', '24h', '7d']

const categoryOptions = computed<Array<{ value: HallGroupCategory; label: string }>>(() => [
  { value: 'all', label: t('hallDetection.catAll') },
  { value: 'a_group', label: t('hallDetection.catAGroup') },
  { value: 's_group', label: t('hallDetection.catSGroup') },
  { value: 'image_group', label: t('hallDetection.catImageGroup') }
])

const sortOptions = computed<Array<{ key: HallSortKey; label: string }>>(() => [
  { key: 'default', label: t('hallDetection.sortDefault') },
  { key: 'rate', label: t('hallDetection.rateLabel') },
  { key: 'unit_1k', label: t('hallDetection.sortUnit1k') },
  { key: 'real_price', label: t('hallDetection.sortRealPrice') },
  { key: 'latency', label: t('hallDetection.avgAllSamples') },
  { key: 'cache', label: t('hallDetection.sortCacheHit') },
  { key: 'success', label: t('hallDetection.sortSuccess') },
  { key: 'tps', label: 'TPS' },
  { key: 'popularity', label: t('hallDetection.sortPopularity') },
  { key: 'stars', label: t('hallDetection.sortStars') },
  { key: 'custom', label: t('hallDetection.sortCustom') }
])

const weightFields = computed<Array<{ key: keyof HallCustomWeights; label: string }>>(() => [
  { key: 'rate', label: t('hallDetection.rateLabel') },
  { key: 'realPrice', label: t('hallDetection.sortRealPrice') },
  { key: 'speed', label: t('hallDetection.weightSpeed') },
  { key: 'cache', label: t('hallDetection.sortCacheHit') },
  { key: 'success', label: t('hallDetection.sortSuccess') }
])

const totalPages = computed(() => Math.max(1, Math.ceil(props.totalFiltered / props.pageSize)))

const rangeDisplay = computed(() => {
  if (props.totalFiltered <= 0) return '0 / 0'
  const start = (props.page - 1) * props.pageSize + 1
  const end = Math.min(props.totalFiltered, props.page * props.pageSize)
  return `${start}–${end} / ${props.totalFiltered}`
})

function updateField<K extends keyof HallFilterState>(key: K, value: HallFilterState[K]) {
  emit('update:state', {
    ...props.state,
    [key]: value
  })
  emit('update:page', 1)
}

function handleSortClick(key: HallSortKey) {
  if (props.state.sortKey === key) {
    emit('update:state', {
      ...props.state,
      sortDir: props.state.sortDir === 'asc' ? 'desc' : 'asc'
    })
  } else {
    emit('update:state', {
      ...props.state,
      sortKey: key,
      sortDir: defaultDirectionForSortKey(key)
    })
  }
  emit('update:page', 1)
}

function updateWeight(key: keyof HallCustomWeights, val: number) {
  emit('update:state', {
    ...props.state,
    customWeights: {
      ...props.state.customWeights,
      [key]: val
    }
  })
  emit('update:page', 1)
}

function toggleTool(tool: string) {
  const cur = new Set(props.state.selectedTools)
  if (cur.has(tool)) cur.delete(tool)
  else cur.add(tool)
  updateField('selectedTools', Array.from(cur))
}
</script>
