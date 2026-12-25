<template>
  <BaseDialog
    :show="show"
    :title="t('admin.dubias.batchTitle')"
    width="normal"
    @close="handleClose"
  >
    <div v-if="accountIds.length === 0" class="space-y-4 py-2">
      <div class="rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-800 dark:border-amber-700/40 dark:bg-amber-900/20 dark:text-amber-200">
        {{ t('admin.dubias.batchNoSelectionHint') }}
      </div>
      <div class="flex justify-end">
        <button type="button" class="btn btn-secondary" @click="emit('open-custom')">
          <Icon name="shield" size="sm" class="mr-1.5" />
          {{ t('admin.dubias.custom') }}
        </button>
      </div>
    </div>

    <div v-else class="space-y-4">
      <div class="rounded-lg border border-violet-200 bg-violet-50/60 p-3 text-xs text-violet-900 dark:border-violet-500/30 dark:bg-violet-500/10 dark:text-violet-200">
        {{ t('admin.dubias.batchSelectedHint', { count: accountIds.length }) }}
      </div>

      <div class="flex items-center justify-between rounded-lg border border-gray-200 p-3 dark:border-dark-700">
        <span class="text-sm font-medium text-gray-900 dark:text-white">{{ t('admin.dubias.enableScheduled') }}</span>
        <Toggle v-model="enabled" />
      </div>

      <div>
        <label class="input-label">{{ t('admin.dubias.interval') }}</label>
        <Select v-model="intervalValue" :options="intervalOptions" />
      </div>

      <div>
        <label class="input-label">{{ t('admin.dubias.modelOptional') }}</label>
        <input
          v-model="model"
          type="text"
          class="input"
          :placeholder="t('admin.dubias.modelOptionalPlaceholder')"
          :disabled="saving || running"
        />
        <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.dubias.modelOptionalHint') }}</p>
      </div>

      <div class="space-y-2 rounded-lg border border-gray-200 p-3 dark:border-dark-700">
        <label class="flex items-start gap-2 text-sm text-gray-700 dark:text-gray-200">
          <input v-model="relaxed" type="checkbox" class="mt-1" :disabled="saving || running" />
          <span>
            <strong class="block font-medium">{{ t('admin.dubias.options.relaxed') }}</strong>
            <small class="text-xs text-gray-500">{{ t('admin.dubias.options.relaxedHint') }}</small>
          </span>
        </label>
        <label class="flex items-start gap-2 text-sm text-gray-700 dark:text-gray-200">
          <input v-model="shareStats" type="checkbox" class="mt-1" :disabled="saving || running" />
          <span>
            <strong class="block font-medium">{{ t('admin.dubias.options.shareStats') }}</strong>
            <small class="text-xs text-gray-500">{{ t('admin.dubias.options.shareHint') }}</small>
          </span>
        </label>
      </div>

      <p v-if="accountIds.length > 50" class="text-xs text-amber-600 dark:text-amber-400">
        {{ t('admin.dubias.batchRunLimitHint') }}
      </p>
    </div>

    <template #footer>
      <div class="flex flex-wrap justify-end gap-2">
        <button type="button" class="btn btn-secondary" :disabled="saving || running" @click="handleClose">
          {{ t('common.cancel') }}
        </button>
        <button
          v-if="accountIds.length > 0"
          type="button"
          class="btn btn-secondary"
          :disabled="saving || running || accountIds.length > 50"
          @click="handleBatchRun"
        >
          <Icon name="play" size="sm" class="mr-1" />
          {{ running ? t('admin.dubias.runningBackground') : t('admin.dubias.runBackground') }}
        </button>
        <button
          v-if="accountIds.length > 0"
          type="button"
          class="btn btn-primary"
          :disabled="saving || running"
          @click="handleBatchSave"
        >
          {{ saving ? t('common.submitting') : t('admin.dubias.saveSchedule') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Toggle from '@/components/common/Toggle.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import { adminAPI } from '@/api/admin'
import { defaultOptions } from '@/api/admin/dubias'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const props = defineProps<{
  show: boolean
  accountIds: number[]
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'updated'): void
  (e: 'open-custom'): void
}>()

const { t } = useI18n()
const appStore = useAppStore()

const enabled = ref(true)
const intervalValue = ref('43200')
const model = ref('')
const relaxed = ref(true)
const shareStats = ref(false)
const saving = ref(false)
const running = ref(false)

const intervalOptions = computed(() => [
  { value: '21600', label: t('admin.dubias.intervals.h6') },
  { value: '43200', label: t('admin.dubias.intervals.h12') },
  { value: '86400', label: t('admin.dubias.intervals.h24') },
  { value: '259200', label: t('admin.dubias.intervals.h72') },
])

watch(
  () => props.show,
  show => {
    if (!show) return
    enabled.value = true
    intervalValue.value = '43200'
    model.value = ''
    relaxed.value = true
    shareStats.value = false
  },
)

function handleClose() {
  if (saving.value || running.value) return
  emit('close')
}

async function handleBatchSave() {
  if (!props.accountIds.length || saving.value || running.value) return
  saving.value = true
  try {
    const { format: _ignoredFormat, ...baseOpts } = defaultOptions()
    await adminAPI.dubias.batchUpdateAccountConfig({
      account_ids: props.accountIds,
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
    emit('close')
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    saving.value = false
  }
}

async function handleBatchRun() {
  if (!props.accountIds.length || props.accountIds.length > 50 || saving.value || running.value) return
  running.value = true
  try {
    const results = await adminAPI.dubias.batchRunAccounts({
      account_ids: props.accountIds,
      model: model.value.trim() || undefined,
    })
    const ok = results.filter(item => !item.error && item.summary && item.summary.outcome !== 'error').length
    const failed = results.length - ok
    if (failed > 0) {
      appStore.showWarning?.(t('admin.dubias.batchRunSummary', { ok, failed }))
    } else {
      appStore.showSuccess(t('admin.dubias.batchRunSummary', { ok, failed }))
    }
    emit('updated')
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    running.value = false
  }
}
</script>
