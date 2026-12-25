<template>
  <BaseDialog
    :show="show"
    :title="t('admin.dubias.batchModalTitle')"
    width="wide"
    @close="handleClose"
  >
    <div class="space-y-4">
      <!-- 1. 多选检测账号区域 -->
      <div class="rounded-xl border border-gray-200 p-3.5 dark:border-dark-700">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <span class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('admin.dubias.selectAccountsLabel', { count: targetIds.length }) }}
            </span>
            <span
              v-if="extraCrossPageCount > 0"
              class="rounded-md bg-violet-50 px-2 py-0.5 text-xs font-medium text-violet-700 dark:bg-violet-500/15 dark:text-violet-300"
            >
              {{ t('admin.dubias.crossPageSelectedHint', { count: targetIds.length }) }}
            </span>
          </div>
          <div class="flex items-center gap-2 text-xs">
            <button
              v-if="filteredAccounts.length > 0"
              type="button"
              class="font-medium text-primary-600 hover:text-primary-700 disabled:opacity-50 dark:text-primary-400"
              :disabled="running || saving"
              @click="selectAllFiltered"
            >
              {{ t('admin.dubias.selectAllList', { count: filteredAccounts.length }) }}
            </button>
            <span v-if="filteredAccounts.length > 0 && targetIds.length > 0" class="text-gray-300 dark:text-dark-600">·</span>
            <button
              v-if="targetIds.length > 0"
              type="button"
              class="font-medium text-gray-500 hover:text-gray-700 disabled:opacity-50 dark:text-gray-400 dark:hover:text-gray-200"
              :disabled="running || saving"
              @click="clearSelectedAccounts"
            >
              {{ t('admin.dubias.clearSelection') }}
            </button>
          </div>
        </div>

        <!-- 平台快捷过滤胶囊（存在多平台时展示） -->
        <div v-if="availablePlatforms.length > 1" class="mt-2.5 flex flex-wrap gap-1.5">
          <button
            type="button"
            class="rounded-md px-2 py-0.5 text-xs font-medium transition-colors"
            :class="platformFilter === '' ? 'bg-primary-100 text-primary-700 dark:bg-primary-500/20 dark:text-primary-300' : 'bg-gray-100 text-gray-600 hover:bg-gray-200 dark:bg-dark-700 dark:text-gray-300'"
            :disabled="running || saving"
            @click="platformFilter = ''"
          >
            {{ t('admin.accounts.allPlatforms') }}
          </button>
          <button
            v-for="plat in availablePlatforms"
            :key="plat"
            type="button"
            class="inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-xs font-medium transition-colors"
            :class="platformFilter === plat ? 'bg-primary-100 text-primary-700 dark:bg-primary-500/20 dark:text-primary-300' : 'bg-gray-100 text-gray-600 hover:bg-gray-200 dark:bg-dark-700 dark:text-gray-300'"
            :disabled="running || saving"
            @click="platformFilter = plat"
          >
            <PlatformIcon :platform="plat" size="xs" />
            <span>{{ sharedPlatformLabel(plat) }}</span>
          </button>
        </div>

        <!-- 可多选账号列表 -->
        <div
          v-if="filteredAccounts.length > 0"
          class="mt-2.5 grid max-h-40 grid-cols-1 gap-1.5 overflow-y-auto pr-1 sm:grid-cols-2"
        >
          <label
            v-for="acc in filteredAccounts"
            :key="acc.id"
            class="flex cursor-pointer items-center gap-2 rounded-lg border px-2.5 py-1.5 text-xs transition-colors"
            :class="
              targetIdSet.has(acc.id)
                ? 'border-primary-300 bg-primary-50/60 dark:border-primary-500/40 dark:bg-primary-500/10'
                : 'border-gray-200 hover:bg-gray-50 dark:border-dark-700 dark:hover:bg-dark-700/50'
            "
          >
            <input
              type="checkbox"
              class="h-3.5 w-3.5 shrink-0 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              :checked="targetIdSet.has(acc.id)"
              :disabled="running || saving"
              @change="toggleAccount(acc.id)"
            />
            <PlatformIcon :platform="acc.platform" size="xs" class="shrink-0" />
            <span class="min-w-0 flex-1 truncate font-medium text-gray-800 dark:text-gray-200">
              {{ acc.name }}
            </span>
            <span class="shrink-0 font-mono text-[11px] text-gray-400 dark:text-gray-500">
              #{{ acc.id }}
            </span>
          </label>
        </div>
        <div
          v-else-if="targetIds.length === 0"
          class="mt-2.5 rounded-lg border border-amber-200 bg-amber-50 p-2.5 text-xs text-amber-800 dark:border-amber-700/40 dark:bg-amber-900/20 dark:text-amber-200"
        >
          {{ t('admin.dubias.batchNoSelectionHint') }}
        </div>
      </div>

      <!-- 2. 获取并下拉选择检测模型 -->
      <div>
        <label class="input-label">{{ t('admin.dubias.modelOptional') }}</label>
        <div class="flex gap-2">
          <Select
            :model-value="model"
            class="min-w-0 flex-1"
            :options="selectModelOptions"
            :searchable="true"
            :creatable="true"
            :clearable="true"
            :placeholder="loadingModels ? t('common.loading') + '...' : t('admin.dubias.modelOptionalPlaceholder')"
            :disabled="saving || running || loadingModels"
            @update:model-value="val => (model = String(val ?? ''))"
          />
          <button
            type="button"
            class="btn btn-secondary shrink-0 whitespace-nowrap"
            :disabled="targetIds.length === 0 || saving || running || loadingModels"
            @click="fetchModelsForSelected(true)"
          >
            <Icon name="refresh" size="sm" class="mr-1" :class="{ 'animate-spin': loadingModels }" />
            {{ t('admin.dubias.getModels') }}
          </button>
        </div>
        <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.dubias.modelOptionalHint') }}</p>
      </div>

      <!-- 3. 批量检测实时进度与逐账号结果 -->
      <div
        v-if="batchItems.length > 0"
        class="overflow-hidden rounded-xl border border-gray-200 dark:border-dark-700"
      >
        <div class="flex items-center justify-between border-b border-gray-100 bg-gray-50/80 px-3.5 py-2 text-xs dark:border-dark-700 dark:bg-dark-900/40">
          <span class="font-semibold text-gray-800 dark:text-gray-200">
            {{ t('admin.dubias.batchProgressTitle', { done: completedCount, total: batchItems.length }) }}
          </span>
          <span class="font-mono text-gray-500 dark:text-gray-400">
            {{ Math.round((completedCount / Math.max(1, batchItems.length)) * 100) }}%
          </span>
        </div>
        <div class="h-1 w-full bg-gray-100 dark:bg-dark-700">
          <div
            class="h-1 bg-primary-500 transition-all duration-300"
            :style="{ width: `${(completedCount / Math.max(1, batchItems.length)) * 100}%` }"
          />
        </div>
        <div class="max-h-52 divide-y divide-gray-100 overflow-y-auto px-3.5 py-1 dark:divide-dark-700">
          <div
            v-for="item in batchItems"
            :key="item.accountId"
            class="flex flex-wrap items-center justify-between gap-2 py-2 text-xs"
          >
            <div class="flex min-w-0 items-center gap-1.5">
              <PlatformIcon v-if="item.platform" :platform="item.platform" size="xs" class="shrink-0" />
              <span class="max-w-[180px] truncate font-medium text-gray-800 dark:text-gray-200">
                {{ item.name }}
              </span>
              <span class="shrink-0 font-mono text-[11px] text-gray-400 dark:text-gray-500">
                #{{ item.accountId }}
              </span>
            </div>
            <div class="flex min-w-0 items-center gap-2">
              <template v-if="item.state === 'pending'">
                <span class="text-gray-400 dark:text-gray-500">{{ t('admin.dubias.pendingTest') }}</span>
              </template>
              <template v-else-if="item.state === 'running'">
                <span class="inline-flex items-center gap-1 text-primary-600 dark:text-primary-400">
                  <Icon name="refresh" size="xs" class="animate-spin" />
                  {{ t('admin.dubias.testingNow') }}
                </span>
              </template>
              <template v-else>
                <span :class="['inline-flex items-center gap-1.5 font-medium', outcomeMeta(item).className]">
                  <span :class="['h-1.5 w-1.5 shrink-0 rounded-full', outcomeMeta(item).dotClass]" />
                  <span>{{ outcomeMeta(item).label }}</span>
                </span>
                <span
                  v-if="outcomeDetail(item)"
                  class="max-w-[230px] truncate font-mono text-[11px] text-gray-500 dark:text-gray-400"
                  :title="outcomeDetail(item)"
                >
                  {{ outcomeDetail(item) }}
                </span>
                <button
                  type="button"
                  class="shrink-0 rounded border border-gray-200 px-1.5 py-0.5 text-[11px] text-gray-600 transition-colors hover:bg-gray-100 dark:border-dark-600 dark:text-gray-300 dark:hover:bg-dark-700"
                  :disabled="running"
                  @click="emit('inspect-account', item.accountId)"
                >
                  {{ t('admin.dubias.details') }}
                </button>
              </template>
            </div>
          </div>
        </div>
      </div>

      <!-- 4. 可折叠的定时巡检与高级选项 -->
      <div class="rounded-xl border border-gray-200 dark:border-dark-700">
        <button
          type="button"
          class="flex w-full items-center justify-between px-3.5 py-2.5 text-left text-sm font-medium text-gray-800 dark:text-gray-200"
          @click="showScheduleOptions = !showScheduleOptions"
        >
          <span>{{ t('admin.dubias.scheduleSectionTitle') }}</span>
          <Icon :name="showScheduleOptions ? 'chevronUp' : 'chevronDown'" size="xs" class="text-gray-400" />
        </button>
        <div v-if="showScheduleOptions" class="space-y-3 border-t border-gray-100 px-3.5 py-3 dark:border-dark-700">
          <div class="flex items-center justify-between">
            <span class="text-sm text-gray-700 dark:text-gray-200">{{ t('admin.dubias.enableScheduled') }}</span>
            <Toggle v-model="enabled" />
          </div>
          <div>
            <label class="input-label">{{ t('admin.dubias.interval') }}</label>
            <Select v-model="intervalValue" :options="intervalOptions" />
          </div>
          <label class="flex items-start gap-2 text-xs text-gray-700 dark:text-gray-200">
            <input v-model="relaxed" type="checkbox" class="mt-0.5" :disabled="saving || running" />
            <span>
              <strong class="font-medium">{{ t('admin.dubias.options.relaxed') }}</strong>
              <span class="ml-1 text-gray-500">{{ t('admin.dubias.options.relaxedHint') }}</span>
            </span>
          </label>
          <label class="flex items-start gap-2 text-xs text-gray-700 dark:text-gray-200">
            <input v-model="shareStats" type="checkbox" class="mt-0.5" :disabled="saving || running" />
            <span>
              <strong class="font-medium">{{ t('admin.dubias.options.shareStats') }}</strong>
              <span class="ml-1 text-gray-500">{{ t('admin.dubias.options.shareHint') }}</span>
            </span>
          </label>
        </div>
      </div>
    </div>

    <template #footer>
      <div class="flex flex-wrap items-center justify-between gap-2">
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          :disabled="saving || running"
          @click="emit('open-custom')"
        >
          <Icon name="shield" size="sm" class="mr-1" />
          {{ t('admin.dubias.custom') }}
        </button>
        <div class="flex flex-wrap justify-end gap-2">
          <button type="button" class="btn btn-secondary" :disabled="saving || running" @click="handleClose">
            {{ t('common.cancel') }}
          </button>
          <button
            v-if="showScheduleOptions"
            type="button"
            class="btn btn-secondary"
            :disabled="targetIds.length === 0 || saving || running"
            @click="handleBatchSave"
          >
            {{ saving ? t('common.submitting') : t('admin.dubias.saveSchedule') }}
          </button>
          <button
            v-if="running"
            type="button"
            class="btn btn-danger"
            @click="stopBatchRun"
          >
            <Icon name="x" size="sm" class="mr-1" />
            {{ t('admin.dubias.stopBatchTest', { done: completedCount, total: batchItems.length }) }}
          </button>
          <button
            v-else
            type="button"
            class="btn btn-primary"
            :disabled="targetIds.length === 0 || saving"
            @click="handleBatchRun"
          >
            <Icon name="play" size="sm" class="mr-1" />
            {{ t('admin.dubias.startBatchTest', { count: targetIds.length }) }}
          </button>
        </div>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Toggle from '@/components/common/Toggle.vue'
import Select from '@/components/common/Select.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import { adminAPI } from '@/api/admin'
import { defaultOptions, type DubiasBankInfo, type DubiasFingerprintSummary } from '@/api/admin/dubias'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { platformLabel as sharedPlatformLabel } from '@/utils/platformColors'
import type { AccountListItem, AccountPlatform } from '@/types'

interface BatchTestRow {
  accountId: number
  name: string
  platform?: AccountPlatform
  state: 'pending' | 'running' | 'done'
  summary?: DubiasFingerprintSummary | null
  error?: string
}

const props = defineProps<{
  show: boolean
  accountIds: number[]
  accounts?: AccountListItem[]
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'updated'): void
  (e: 'open-custom'): void
  (e: 'inspect-account', accountId: number): void
}>()

const { t } = useI18n()
const appStore = useAppStore()

const targetIds = ref<number[]>([])
const platformFilter = ref<AccountPlatform | ''>('')
const enabled = ref(false)
const showScheduleOptions = ref(false)
const intervalValue = ref('43200')
const model = ref('')
const relaxed = ref(true)
const shareStats = ref(false)
const saving = ref(false)
const running = ref(false)
const loadingModels = ref(false)
const stopRequested = ref(false)
const bank = ref<DubiasBankInfo | null>(null)
const fetchedModels = ref<Array<{ id: string; display_name?: string }>>([])
const batchItems = reactive<BatchTestRow[]>([])

const accountMap = computed(() => {
  const m = new Map<number, AccountListItem>()
  for (const acc of props.accounts || []) {
    m.set(acc.id, acc)
  }
  return m
})

const targetIdSet = computed(() => new Set(targetIds.value))

const availablePlatforms = computed(() => {
  const set = new Set<AccountPlatform>()
  for (const acc of props.accounts || []) {
    if (acc.platform) set.add(acc.platform)
  }
  return Array.from(set)
})

const filteredAccounts = computed(() => {
  const list = props.accounts || []
  if (!platformFilter.value) return list
  return list.filter(acc => acc.platform === platformFilter.value)
})

const extraCrossPageCount = computed(() => {
  let extra = 0
  for (const id of targetIds.value) {
    if (!accountMap.value.has(id)) extra++
  }
  return extra
})

const completedCount = computed(() => batchItems.filter(item => item.state === 'done').length)

const intervalOptions = computed(() => [
  { value: '21600', label: t('admin.dubias.intervals.h6') },
  { value: '43200', label: t('admin.dubias.intervals.h12') },
  { value: '86400', label: t('admin.dubias.intervals.h24') },
  { value: '259200', label: t('admin.dubias.intervals.h72') },
])

function normalizeDubiasSlug(value: string): string {
  const tail = value.toLowerCase().trim().split('/').pop() || ''
  return tail.replace(/[_\s]+/g, '-')
}

function buildBankSlugSet(): Set<string> {
  const slugs = new Set<string>()
  for (const item of bank.value?.models || []) {
    const idSlug = normalizeDubiasSlug(item.id || '')
    if (idSlug) slugs.add(idSlug)
    const rawDisp = (item.display_name || '').toLowerCase().trim()
    if (!rawDisp) continue
    const familyPrefix = ['gpt-', 'claude-', 'gemini-', 'kimi-', 'deepseek-', 'grok-', 'qwen-', 'glm-'].find(p => rawDisp.startsWith(p)) || ''
    for (const part of rawDisp.split('/')) {
      const seg = normalizeDubiasSlug(part)
      if (!seg) continue
      slugs.add(seg)
      if (familyPrefix && !seg.startsWith(familyPrefix)) slugs.add(familyPrefix + seg)
    }
  }
  return slugs
}

const selectModelOptions = computed(() => {
  const bankSlugs = buildBankSlugSet()
  const seen = new Set<string>()
  const list: Array<{ value: string; label: string }> = []
  const pushOption = (id: string, displayName?: string) => {
    const trimmed = id.trim()
    if (!trimmed || seen.has(trimmed)) return
    seen.add(trimmed)
    const base = displayName && displayName !== trimmed ? `${displayName} (${trimmed})` : trimmed
    const inBank = bankSlugs.has(normalizeDubiasSlug(trimmed))
    list.push({
      value: trimmed,
      label: inBank ? `${base} · ★ ${t('admin.dubias.inBankTag')}` : base,
    })
  }
  for (const item of fetchedModels.value) {
    pushOption(item.id, item.display_name)
  }
  if (list.length === 0) {
    const selectedPlatforms = new Set<string>()
    for (const id of targetIds.value) {
      const plat = accountMap.value.get(id)?.platform?.toLowerCase()
      if (plat) selectedPlatforms.add(plat)
    }
    for (const m of bank.value?.models || []) {
      const fam = (m.family || '').toLowerCase()
      const slug = normalizeDubiasSlug(m.id || '')
      if (selectedPlatforms.size === 1) {
        if (selectedPlatforms.has('openai') && !fam.includes('openai') && !slug.startsWith('gpt-') && !slug.startsWith('o')) continue
        if (selectedPlatforms.has('anthropic') && !fam.includes('anthropic') && !slug.includes('claude')) continue
        if (selectedPlatforms.has('gemini') && !fam.includes('google') && !fam.includes('gemini') && !slug.includes('gemini')) continue
        if (selectedPlatforms.has('grok') && !fam.includes('xai') && !slug.includes('grok')) continue
      }
      pushOption(slug || m.id, m.display_name)
    }
  }
  if (model.value.trim() && !seen.has(model.value.trim())) {
    pushOption(model.value.trim())
  }
  return list
})

watch(
  () => props.show,
  async show => {
    if (!show) return
    targetIds.value = [...props.accountIds]
    platformFilter.value = ''
    enabled.value = false
    showScheduleOptions.value = false
    intervalValue.value = '43200'
    model.value = ''
    relaxed.value = true
    shareStats.value = false
    fetchedModels.value = []
    batchItems.splice(0, batchItems.length)
    void loadBank()
    if (targetIds.value.length > 0) {
      void fetchModelsForSelected(false)
    }
  },
)

async function loadBank() {
  try {
    bank.value = await adminAPI.dubias.bankInfo()
  } catch {
    bank.value = null
  }
}

function toggleAccount(id: number) {
  const idx = targetIds.value.indexOf(id)
  if (idx >= 0) {
    targetIds.value.splice(idx, 1)
  } else {
    targetIds.value.push(id)
    if (fetchedModels.value.length === 0 && !loadingModels.value) {
      void fetchModelsForSelected(false)
    }
  }
}

function selectAllFiltered() {
  const set = new Set(targetIds.value)
  for (const acc of filteredAccounts.value) {
    set.add(acc.id)
  }
  targetIds.value = Array.from(set)
  if (fetchedModels.value.length === 0 && targetIds.value.length > 0 && !loadingModels.value) {
    void fetchModelsForSelected(false)
  }
}

function clearSelectedAccounts() {
  targetIds.value = []
}

function pickRepresentativeAccountIds(): number[] {
  const picked: number[] = []
  const seenKeys = new Set<string>()
  for (const id of targetIds.value) {
    const acc = accountMap.value.get(id)
    if (acc) {
      const key = `${acc.platform}:${acc.type}`
      if (seenKeys.has(key)) continue
      seenKeys.add(key)
    }
    picked.push(id)
    if (picked.length >= 5) break
  }
  return picked
}

async function fetchModelsForSelected(notify = false) {
  if (targetIds.value.length === 0 || loadingModels.value) return
  loadingModels.value = true
  try {
    const sampleIds = pickRepresentativeAccountIds()
    const [bankRes, ...settled] = await Promise.allSettled([
      bank.value ? Promise.resolve(bank.value) : adminAPI.dubias.bankInfo(),
      ...sampleIds.map(id => adminAPI.accounts.getAvailableModels(id)),
    ])
    if (bankRes.status === 'fulfilled' && bankRes.value) {
      bank.value = bankRes.value
    }
    const merged: Array<{ id: string; display_name?: string }> = []
    const seen = new Set<string>()
    for (const res of settled) {
      if (res.status !== 'fulfilled' || !Array.isArray(res.value)) continue
      for (const item of res.value as Array<{ id: string; display_name?: string }>) {
        if (!item?.id || seen.has(item.id)) continue
        seen.add(item.id)
        merged.push(item)
      }
    }
    fetchedModels.value = merged
    if (notify) {
      if (merged.length > 0) {
        appStore.showSuccess(t('admin.dubias.modelsFetched', { count: merged.length }))
      } else {
        appStore.showWarning?.(t('admin.dubias.noModelsFetched'))
      }
    }
  } catch (err) {
    if (notify) {
      appStore.showError(extractApiErrorMessage(err, t('admin.dubias.noModelsFetched')))
    }
  } finally {
    loadingModels.value = false
  }
}

function handleClose() {
  if (saving.value || running.value) return
  emit('close')
}

async function handleBatchSave() {
  if (!targetIds.value.length || saving.value || running.value) return
  saving.value = true
  try {
    const { format: _ignoredFormat, ...baseOpts } = defaultOptions()
    await adminAPI.dubias.batchUpdateAccountConfig({
      account_ids: targetIds.value,
      enabled: enabled.value,
      interval_seconds: Number(intervalValue.value) || 43200,
      model: model.value.trim(),
      options: {
        ...baseOpts,
        relaxed: relaxed.value,
        share_stats: shareStats.value,
        model: model.value.trim() || undefined,
      },
    })
    appStore.showSuccess(t('admin.dubias.scheduleSaved'))
    emit('updated')
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    saving.value = false
  }
}

function stopBatchRun() {
  stopRequested.value = true
}

async function handleBatchRun() {
  if (!targetIds.value.length || saving.value || running.value) return
  running.value = true
  stopRequested.value = false
  const selectedModel = model.value.trim() || undefined
  const rows: BatchTestRow[] = targetIds.value.map(id => {
    const acc = accountMap.value.get(id)
    return {
      accountId: id,
      name: acc?.name || `#${id}`,
      platform: acc?.platform,
      state: 'pending',
    }
  })
  batchItems.splice(0, batchItems.length, ...rows)

  let cursor = 0
  const workerCount = Math.min(3, batchItems.length)
  const worker = async () => {
    while (!stopRequested.value) {
      const idx = cursor++
      if (idx >= batchItems.length) return
      const row = batchItems[idx]
      row.state = 'running'
      try {
        row.summary = await adminAPI.dubias.runAccount(row.accountId, selectedModel)
      } catch (err) {
        row.error = extractApiErrorMessage(err, t('admin.dubias.error'))
      } finally {
        row.state = 'done'
      }
    }
  }

  try {
    await Promise.all(Array.from({ length: workerCount }, () => worker()))
    for (const row of batchItems) {
      if (row.state !== 'done') {
        row.state = 'done'
        row.error = t('admin.dubias.stopped')
      }
    }
    const ok = batchItems.filter(item => !item.error && item.summary && item.summary.outcome !== 'error').length
    const failed = batchItems.length - ok
    if (failed > 0) {
      appStore.showWarning?.(t('admin.dubias.batchRunSummary', { ok, failed }))
    } else {
      appStore.showSuccess(t('admin.dubias.batchRunSummary', { ok, failed }))
    }
    emit('updated')
  } finally {
    running.value = false
    stopRequested.value = false
  }
}

function outcomeMeta(item: BatchTestRow): { label: string; className: string; dotClass: string } {
  if (item.error) {
    return {
      label: t('admin.dubias.rowLabels.error'),
      className: 'text-rose-600 dark:text-rose-400',
      dotClass: 'bg-rose-500',
    }
  }
  switch (item.summary?.outcome) {
    case 'match':
      return {
        label: t('admin.dubias.rowLabels.match'),
        className: 'text-emerald-600 dark:text-emerald-300',
        dotClass: 'bg-emerald-500',
      }
    case 'mismatch':
    case 'not_model':
      return {
        label: t('admin.dubias.rowLabels.mismatch'),
        className: 'text-rose-600 dark:text-rose-300',
        dotClass: 'bg-rose-500',
      }
    case 'low':
      return {
        label: t('admin.dubias.rowLabels.low'),
        className: 'text-amber-600 dark:text-amber-300',
        dotClass: 'bg-amber-500',
      }
    case 'unlisted':
      return {
        label: t('admin.dubias.rowLabels.unlisted'),
        className: 'text-slate-600 dark:text-slate-300',
        dotClass: 'bg-slate-400',
      }
    case 'unscorable':
      return {
        label: t('admin.dubias.rowLabels.unscorable'),
        className: 'text-slate-500 dark:text-slate-400',
        dotClass: 'bg-slate-300',
      }
    default:
      return {
        label: t('admin.dubias.rowLabels.error'),
        className: 'text-rose-600 dark:text-rose-400',
        dotClass: 'bg-rose-500',
      }
  }
}

function outcomeDetail(item: BatchTestRow): string {
  if (item.error) return item.error
  const s = item.summary
  if (!s) return ''
  if (s.outcome === 'error') {
    return s.error_message || ''
  }
  const top = s.top_display_name || s.top_model || '—'
  if (s.outcome === 'unlisted' && s.tested_model) {
    return `${s.tested_model} · ${t('admin.dubias.nearestNeighbor', { model: top })}`
  }
  if (s.tested_model) {
    return `${s.tested_model} → ${top}`
  }
  return ''
}
</script>
