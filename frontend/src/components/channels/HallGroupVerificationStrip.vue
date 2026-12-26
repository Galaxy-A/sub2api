<template>
  <section v-if="allItems.length > 0" class="space-y-3">
    <div class="flex items-center justify-between gap-2 px-1">
      <div>
        <h2 class="text-base font-bold text-gray-900 dark:text-white">
          {{ t('hallDetection.userStripTitle') }}
        </h2>
        <p class="text-xs text-gray-500 dark:text-gray-400">
          {{ t('hallDetection.userStripSubtitle') }}
        </p>
      </div>
    </div>

    <div class="card p-4">
      <HallFilterToolbar
        v-model:state="filterState"
        v-model:page="currentPage"
        v-model:page-size="pageSize"
        :total-filtered="filteredItems.length"
        :platforms="platforms"
        :available-models="availableModels"
        :available-tools="availableTools"
      />
    </div>

    <div
      v-if="pagedItems.length === 0"
      class="card px-6 py-10 text-center text-sm text-gray-500 dark:text-gray-400"
    >
      {{ t('hallDetection.statusNotTested') }}
    </div>

    <div v-else class="grid grid-cols-1 gap-4 xl:grid-cols-2">
      <HallProviderCard
        v-for="g in pagedItems"
        :key="g.group_id"
        :title="g.group_name"
        :platform="g.platform"
        :description="g.group_description"
        :available="g.available"
        :rate-multiplier="g.rate_multiplier"
        :models="g.models"
        :detection="g.detection"
        :metrics="g.metrics"
        :primary-action-label="t('hallDetection.useThisGroup')"
        @primary-click="goUseGroup"
        @test-click="openModal(g)"
      />
    </div>

    <HallDetectionModal
      :show="activeGroup !== null"
      :title="activeGroup?.group_name || ''"
      :detection="activeGroup?.detection || null"
      :local-group-id="activeGroup?.group_id"
      @close="activeGroup = null"
    />
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import HallDetectionModal from './HallDetectionModal.vue'
import HallFilterToolbar from './HallFilterToolbar.vue'
import HallProviderCard from './HallProviderCard.vue'
import {
  getPublicGroupDetections,
  type HallPublicGroupDetection
} from '@/api/hallDetections'
import {
  createDefaultHallFilterState,
  filterAndSortHallItems,
  type HallFilterState
} from '@/utils/hallFilterSort'

const { t } = useI18n()
const mapData = ref<Record<number, HallPublicGroupDetection>>({})
const activeGroup = ref<HallPublicGroupDetection | null>(null)
const filterState = ref<HallFilterState>(createDefaultHallFilterState())
const currentPage = ref(1)
const pageSize = ref(20)

watch(pageSize, () => {
  currentPage.value = 1
})

const allItems = computed(() => Object.values(mapData.value))

const platforms = computed(() => {
  const set = new Set<string>()
  for (const item of allItems.value) {
    if (item.platform) set.add(item.platform)
  }
  return Array.from(set).sort()
})

const availableModels = computed(() => {
  const set = new Set<string>()
  for (const item of allItems.value) {
    for (const m of item.models || []) {
      if (m) set.add(m)
    }
    for (const c of item.metrics?.model_chips || []) {
      if (c.model) set.add(c.model)
    }
  }
  return Array.from(set).sort()
})

const availableTools = computed(() => {
  const set = new Set<string>()
  for (const item of allItems.value) {
    for (const tool of item.metrics?.passed_tools || []) {
      if (tool) set.add(tool)
    }
  }
  return Array.from(set).sort()
})

const filteredItems = computed(() =>
  filterAndSortHallItems(allItems.value, filterState.value, (g) => ({
    id: g.group_id,
    name: g.group_name,
    description: g.group_description || '',
    platform: g.platform,
    rateMultiplier: g.rate_multiplier,
    available: g.available,
    models: g.models || [],
    detection: g.detection,
    metrics: g.metrics
  }))
)

const pagedItems = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return filteredItems.value.slice(start, start + pageSize.value)
})

function openModal(g: HallPublicGroupDetection) {
  activeGroup.value = g
}

function goUseGroup() {
  void import('@/router').then((m) => m.default.push('/keys'))
}

onMounted(async () => {
  try {
    mapData.value = await getPublicGroupDetections()
  } catch {
    mapData.value = {}
  }
})
</script>
