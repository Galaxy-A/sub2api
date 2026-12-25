<template>
  <BaseDialog :show="show" :title="t('admin.dubias.title')" width="extra-wide" @close="close">
    <div class="space-y-5">
      <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
        <div>
          <div class="flex items-center gap-2 font-semibold text-gray-900 dark:text-white">
            <Icon name="shield" size="sm" class="text-primary-500" /> {{ targetTitle }}
            <button v-if="managed" type="button" class="text-xs font-normal text-primary-600 underline" :disabled="running" @click="customMode = !customMode">{{ customMode ? t('admin.dubias.target') : t('admin.dubias.custom') }}</button>
          </div>
          <p class="mt-1 text-xs text-gray-500">{{ t('admin.dubias.bankInfo', { builtAt: bank?.built_at || '—', count: bank?.model_count || 0 }) }}</p>
        </div>
        <button class="btn btn-secondary" type="button" @click="loadBank"><Icon name="refresh" size="sm" class="mr-1" />{{ t('admin.dubias.refresh') }}</button>
      </div>

      <fieldset class="grid gap-3 md:grid-cols-2" :disabled="running">
        <div v-if="effectiveManaged" class="rounded-lg border border-gray-200 p-3 dark:border-dark-700">
          <div class="text-xs text-gray-500">{{ t('admin.dubias.target') }}</div>
          <div class="mt-1 font-medium">{{ target?.name }}</div>
          <div class="mt-1 text-xs text-gray-500">{{ target?.platform }} · {{ target?.type }}</div>
        </div>
        <div v-else class="space-y-2 rounded-lg border border-gray-200 p-3 dark:border-dark-700">
          <label class="input-label">{{ t('admin.dubias.endpoint') }}</label>
          <input v-model="baseUrl" class="input" type="url" required />
          <label class="input-label">{{ t('admin.dubias.model') }}</label>
          <div class="flex gap-2">
            <Select
              :model-value="model"
              class="min-w-0 flex-1"
              :options="selectModelOptions"
              :searchable="true"
              :creatable="true"
              :clearable="true"
              :placeholder="loadingModels ? t('common.loading') + '...' : t('admin.dubias.selectOrInputModel')"
              :disabled="running || loadingModels"
              @update:model-value="val => (model = String(val ?? ''))"
            />
            <button type="button" class="btn btn-secondary shrink-0 whitespace-nowrap" :disabled="running || loadingModels" @click="getModels">
              <Icon name="refresh" size="sm" class="mr-1" :class="{ 'animate-spin': loadingModels }" />
              {{ t('admin.dubias.getModels') }}
            </button>
          </div>
          <label class="input-label">{{ t('admin.dubias.apiKey') }}</label>
          <div class="flex gap-2"><input v-model="apiKey" class="input flex-1" :type="showKey ? 'text' : 'password'" /><button type="button" class="btn btn-secondary" @click="showKey = !showKey"><Icon :name="showKey ? 'eyeOff' : 'eye'" size="sm" /></button></div>
        </div>
        <div v-if="effectiveManaged" class="rounded-lg border border-gray-200 p-3 dark:border-dark-700">
          <div class="text-xs text-gray-500">{{ t('admin.dubias.model') }}</div>
          <div class="mt-1 flex gap-2">
            <Select
              :model-value="model"
              class="min-w-0 flex-1"
              :options="selectModelOptions"
              :searchable="true"
              :creatable="true"
              :clearable="true"
              :placeholder="loadingModels ? t('common.loading') + '...' : t('admin.dubias.selectOrInputModel')"
              :disabled="running || loadingModels"
              @update:model-value="val => (model = String(val ?? ''))"
            />
            <button
              type="button"
              class="btn btn-secondary shrink-0 whitespace-nowrap"
              :disabled="running || loadingModels"
              @click="loadAccountModels(true)"
            >
              <Icon name="refresh" size="sm" class="mr-1" :class="{ 'animate-spin': loadingModels }" />
              {{ t('admin.dubias.getModels') }}
            </button>
          </div>
        </div>
      </fieldset>

      <div
        v-if="effectiveManaged && target"
        class="rounded-xl border border-violet-200 bg-violet-50/50 p-4 dark:border-violet-500/25 dark:bg-violet-500/10"
      >
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <div class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.dubias.monitorConfig') }}</div>
            <div v-if="savedSummary?.last_checked_at" class="mt-0.5 flex flex-wrap items-center gap-2 text-xs text-gray-500 dark:text-gray-400">
              <span>{{ t('admin.dubias.lastCheckedAt', { time: new Date(savedSummary.last_checked_at).toLocaleString() }) }}</span>
              <span v-if="savedSummary.outcome" class="rounded-full px-2 py-0.5 font-medium" :class="savedOutcomeClass">
                {{ t(`admin.dubias.outcomes.${savedSummary.outcome}`) }}
                <template v-if="savedSummary.tested_model && savedSummary.outcome === 'unlisted'">
                  ({{ savedSummary.tested_model }} · {{ t('admin.dubias.nearestNeighbor', { model: savedSummary.top_display_name || savedSummary.top_model || '—' }) }})
                </template>
                <template v-else-if="savedSummary.tested_model && savedSummary.outcome !== 'error'">
                  ({{ savedSummary.tested_model }} → {{ savedSummary.top_display_name || savedSummary.top_model || '—' }})
                </template>
                <template v-else-if="savedSummary.tested_model">
                  ({{ savedSummary.tested_model }})
                </template>
              </span>
            </div>
            <div
              v-if="savedSummary?.outcome === 'error' && savedSummary?.error_message"
              class="mt-1 text-xs text-red-600 dark:text-red-400"
            >
              {{ savedSummary.error_message }}
            </div>
          </div>
          <label class="flex items-center gap-2 text-sm font-medium text-gray-700 dark:text-gray-200">
            <span>{{ t('admin.dubias.enableScheduled') }}</span>
            <Toggle v-model="scheduledEnabled" />
          </label>
        </div>

        <div class="mt-3 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          <div>
            <label class="input-label">{{ t('admin.dubias.interval') }}</label>
            <Select v-model="scheduledInterval" :options="scheduledIntervalOptions" />
          </div>
          <label class="flex items-center gap-2 pt-5 text-sm text-gray-700 dark:text-gray-200">
            <input v-model="options.relaxed" type="checkbox" />
            <span>{{ t('admin.dubias.options.relaxed') }}</span>
          </label>
          <label class="flex items-center gap-2 pt-5 text-sm text-gray-700 dark:text-gray-200">
            <input v-model="scheduledShareStats" type="checkbox" />
            <span>{{ t('admin.dubias.options.shareStats') }}</span>
          </label>
        </div>

        <div class="mt-3 flex flex-wrap justify-end gap-2">
          <button
            type="button"
            class="btn btn-secondary btn-sm"
            :disabled="running || savingSchedule || runningBackground"
            @click="runAccountBackground"
          >
            <Icon name="play" size="sm" class="mr-1" />
            {{ runningBackground ? t('admin.dubias.runningBackground') : t('admin.dubias.runBackground') }}
          </button>
          <button
            type="button"
            class="btn btn-primary btn-sm"
            :disabled="running || savingSchedule || runningBackground"
            @click="saveAccountSchedule"
          >
            {{ savingSchedule ? t('common.submitting') : t('admin.dubias.saveSchedule') }}
          </button>
        </div>
      </div>

      <fieldset class="grid gap-3 md:grid-cols-3" :disabled="running">
        <div><label class="input-label">{{ t('admin.dubias.effort') }}</label><input v-model="options.effort" class="input" :placeholder="t('admin.dubias.effortHint')" /></div>
        <div><label class="input-label">{{ t('admin.dubias.format') }}</label><select v-model="options.format" class="input"><option v-for="format in formats" :key="format" :value="format">{{ t(`admin.dubias.formats.${format}`) }}</option></select></div>
        <div><label class="input-label">{{ t('admin.dubias.serviceTier') }}</label><select v-model="options.service_tier" class="input"><option v-for="tier in visibleServiceTiers" :key="tier" :value="tier">{{ t(`admin.dubias.serviceTiers.${tier}`) }}</option></select><p v-if="options.service_tier === 'default'" class="mt-1 text-xs text-gray-500">{{ t('admin.dubias.noServiceTier') }}</p></div>
      </fieldset>

      <fieldset class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3" :disabled="running">
        <label v-for="item in optionItems" :key="item.key" class="flex gap-3 rounded-lg border border-gray-200 p-3 dark:border-dark-700">
          <input v-model="options[item.key]" type="checkbox" class="mt-1" />
          <span><strong class="block text-sm">{{ t(`admin.dubias.options.${item.label}`) }}</strong><small v-if="item.key !== 'auto_verify'" class="text-xs text-gray-500">{{ t(`admin.dubias.options.${item.hint}`) }}</small></span>
        </label>
      </fieldset>

      <div class="rounded-lg border border-gray-200 p-3 dark:border-dark-700">
        <div class="flex flex-wrap items-center gap-2">
          <span class="input-label mb-0">{{ t('admin.dubias.connection') }}</span>
          <button v-for="item in connectionModes" :key="item" type="button" class="rounded-lg border px-3 py-1.5 text-sm" :class="connectionMode === item ? 'border-primary-500 bg-primary-50 text-primary-700' : 'border-gray-200'" :disabled="running || (effectiveManaged && item !== 'proxy')" @click="connectionMode = item">{{ t(`admin.dubias.connections.${item}`) }}</button>
        </div>
        <p v-if="connectionMode === 'direct'" class="mt-2 text-xs text-amber-600">{{ t('admin.dubias.directHint') }}</p>
        <div v-if="connectionMode === 'worker'" class="mt-3 flex gap-2"><input v-model="workerUrl" class="input flex-1" :placeholder="t('admin.dubias.workerUrl')" /><button type="button" class="btn btn-secondary" @click="verifyWorker">{{ t('admin.dubias.checkWorker') }}</button></div>
        <label class="mt-3 flex items-start gap-2 text-sm"><input v-model="shareStats" type="checkbox" :disabled="!telemetry.eligible.value" class="mt-1" /><span><strong>{{ t('admin.dubias.options.shareStats') }}</strong><small class="block text-xs text-gray-500">{{ telemetry.eligible.value ? t('admin.dubias.options.shareHint') : t('admin.dubias.options.shareDisabled') }}</small></span></label>
        <a class="ml-5 text-xs text-primary-600 underline" href="https://github.com/Ikaleio/dubias" target="_blank" rel="noopener noreferrer">GitHub · Ikaleio/dubias</a>
      </div>

      <div class="grid gap-3 md:grid-cols-3">
        <div v-for="(sample, index) in samples" :key="sample.id" class="rounded-lg border border-gray-200 p-3 dark:border-dark-700">
          <div class="flex items-center justify-between text-sm font-medium"><span>#{{ index + 1 }}</span><span :class="sample.error ? 'text-red-500' : sample.snapshot ? 'text-emerald-600' : 'text-gray-500'">{{ sample.status }}</span></div>
          <div class="mt-2 min-h-20 whitespace-pre-wrap break-all rounded bg-gray-50 p-2 font-mono text-xs dark:bg-dark-900">{{ sample.text || '—' }}</div>
          <details v-if="sample.error" class="mt-2 text-xs text-red-600">
            <summary class="cursor-pointer">{{ t('admin.dubias.details') }}</summary>
            <p class="whitespace-pre-wrap break-all">{{ sample.error }}</p>
          </details>
          <div v-if="sample.snapshot" class="mt-2 text-xs text-gray-500">{{ t('admin.dubias.ttft') }} {{ sample.snapshot.ttftMs || '—' }}ms · {{ t('admin.dubias.throughput') }} {{ sample.snapshot.tokensPerSecond?.toFixed(1) || '—' }} tok/s</div>
          <div class="mt-2 flex gap-2"><button type="button" class="text-xs text-primary-600" :disabled="running || !model.trim()" @click="start(index)">{{ t('admin.dubias.resample') }}</button><button type="button" class="text-xs text-gray-500" :disabled="running" @click="clearSample(index)">{{ t('admin.dubias.clear') }}</button></div>
        </div>
      </div>

      <div class="flex flex-wrap gap-2">
        <button type="button" class="btn btn-primary" :disabled="!model.trim() && !running" @click="running ? stop() : start()"><Icon :name="running ? 'x' : 'play'" size="sm" class="mr-1" />{{ running ? t('admin.dubias.actions.stop') : t('admin.dubias.actions.start') }}</button>
        <button type="button" class="btn btn-secondary" :disabled="!samples.some(s => s.text)" @click="verify()">{{ t('admin.dubias.actions.manualVerify') }}</button>
        <button type="button" class="btn btn-secondary" :disabled="!analysis" @click="exportReport">{{ t('admin.dubias.actions.export') }}</button>
      </div>

      <div v-if="analysis" class="rounded-xl border border-gray-200 p-4 dark:border-dark-700">
        <div class="flex flex-wrap items-center justify-between gap-3"><h3 class="font-semibold">{{ t('admin.dubias.result') }}</h3><span class="rounded-full px-3 py-1 text-sm font-semibold" :class="outcomeClass">{{ t(`admin.dubias.outcomes.${outcome}`) }}</span></div>
        <div class="mt-3 grid gap-3 sm:grid-cols-3 text-sm"><div><span class="text-gray-500">{{ outcome === 'unlisted' ? t('admin.dubias.nearestReference') : t('admin.dubias.prediction') }}</span><strong class="ml-2">{{ analysis.prediction_name || analysis.prediction }}</strong></div><div><span class="text-gray-500">{{ t('admin.dubias.confidence') }}</span><strong class="ml-2">{{ confidence }}</strong></div><div><span class="text-gray-500">{{ t('admin.dubias.sequence') }}</span><strong class="ml-2">{{ analysis.sequence?.autocorrelation?.toFixed(3) || '—' }}</strong></div></div>
        <div class="mt-4 space-y-2"><div v-for="candidate in analysis.results?.slice(0, 8)" :key="candidate.model" class="flex items-center gap-2 text-xs"><span class="w-44 truncate">{{ candidate.display_name || candidate.model }}</span><span class="h-2 flex-1 rounded bg-gray-100 dark:bg-dark-700"><span class="block h-2 rounded bg-primary-500" :style="{ width: `${Math.min(100, Math.max(0, candidate.score * 100))}%` }" /></span></div></div>
      </div>

      <div v-if="tokenizerReport" class="rounded-xl border border-gray-200 p-4 dark:border-dark-700"><h3 class="font-semibold">{{ t('admin.dubias.tokenizer') }}</h3><p class="mt-1 text-xs text-gray-500">{{ t('admin.dubias.tokenizerProgress', { count: tokenizerReport.steps.length }) }} · {{ tokenizerReport.verdict?.kind === 'exact' ? t('admin.dubias.tokenizerExact') : tokenizerReport.verdict?.kind === 'related' ? t('admin.dubias.tokenizerRelated') : t('admin.dubias.tokenizerUnknown') }}</p><p v-if="tokenizerReport.baseline_drift" class="mt-1 text-xs text-amber-600">{{ t('admin.dubias.baselineDrift') }}</p></div>
      <div class="rounded-lg bg-blue-50 p-3 text-xs text-blue-800 dark:bg-blue-900/20 dark:text-blue-200">{{ t('admin.dubias.usageNotice') }} <a class="underline" href="https://lm.ikale.io/docs/" target="_blank" rel="noopener noreferrer">Docs</a> · <a class="underline" href="https://lm.ikale.io/docs/disclaimer" target="_blank" rel="noopener noreferrer">Disclaimer</a></div>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Toggle from '@/components/common/Toggle.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import { adminAPI } from '@/api/admin'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { Account } from '@/types'
import { createTransport, defaultOptions, resolveRoute, checkWorker, type Connection, type DubiasAnalysis, type DubiasBankInfo, type DubiasOutcome, type ConnectionMode, type DubiasOptionsConfig, type DubiasFingerprintSummary, type SaveDubiasRecordPayload } from '@/api/admin/dubias'
import { useDubiasTelemetry } from '../dubiasTelemetry'
import { completionBody, parseNumbers, readCompletion, requestEndpoint, throughputMeter, tokenizerReport as makeTokenizerReport, probeTokenizer, type DubiasRequestConfig } from '../upstream/dubiasShared.js'

interface Sample { id: number; status: string; pending: boolean; text: string; error?: string; snapshot?: { ttftMs?: number; tokensPerSecond?: number }; expectedCount: number }
const props = defineProps<{ show: boolean; account?: Account | null }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'completed', summary: DubiasFingerprintSummary | null): void }>()
const { t } = useI18n()
const appStore = useAppStore()
const target = computed(() => props.account)
const managed = computed(() => !!props.account)
const customMode = ref(false)
const effectiveManaged = computed(() => managed.value && !customMode.value)
const targetTitle = computed(() => (effectiveManaged.value && props.account ? props.account.name : t('admin.dubias.custom')))
const baseUrl = ref('')
const apiKey = ref('')
const model = ref('')
const showKey = ref(false)
const workerUrl = ref('')
const connectionMode = ref<ConnectionMode>('proxy')
const options = reactive<DubiasOptionsConfig>(defaultOptions())
const formats = ['openai', 'responses', 'anthropic', 'gemini'] as const
const serviceTiers = ['flex', 'default', 'fast', 'ultrafast'] as const
const visibleServiceTiers = computed(() => options.format === 'gemini' ? serviceTiers.filter(tier => tier !== 'ultrafast') : serviceTiers)
const connectionModes = ['auto', 'direct', 'proxy', 'worker'] as const
const optionItems = [
  { key: 'stream', label: 'stream', hint: 'streamHint' },
  { key: 'parallel', label: 'parallel', hint: 'parallelHint' },
  { key: 'relaxed', label: 'relaxed', hint: 'relaxedHint' },
  { key: 'auto_verify', label: 'autoVerify' },
  { key: 'tokenizer_probe', label: 'tokenizerProbe', hint: 'tokenizerHint' },
  { key: 'image_mode', label: 'imageMode', hint: 'imageHint' },
] satisfies ReadonlyArray<{ key: keyof DubiasOptionsConfig; label: string; hint?: string }>
const running = ref(false)
const loadingModels = ref(false)
const controller = ref<AbortController | null>(null)
const bank = ref<DubiasBankInfo | null>(null)
const challenges = ref<Array<{ id: string; expected_count: number; prompt: string }>>([])
const modelOptions = ref<Array<{ id: string; display_name?: string }>>([])
const samples = ref<Sample[]>([])
const analysis = ref<DubiasAnalysis | null>(null)
const outcome = ref<DubiasOutcome>('unscorable')
const tokenizerReport = ref<ReturnType<typeof makeTokenizerReport> | null>(null)
const actualCustom = computed(() => !effectiveManaged.value)
const telemetry = useDubiasTelemetry(actualCustom, baseUrl, connectionMode)
const shareStats = computed({ get: () => telemetry.shareStats.value, set: (value: boolean) => { telemetry.shareStats.value = value } })
const confidence = computed(() => analysis.value?.probability == null ? '—' : `${(analysis.value.probability * 100).toFixed(1)}%`)
const outcomeClass = computed(() => ({
  'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300': outcome.value === 'match',
  'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300': outcome.value === 'mismatch' || outcome.value === 'not_model',
  'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300': outcome.value === 'low',
  'bg-slate-100 text-slate-700 dark:bg-dark-700 dark:text-slate-300': outcome.value === 'unlisted',
  'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300': outcome.value === 'unscorable',
}))

const scheduledEnabled = ref(false)
const scheduledInterval = ref('43200')
const scheduledShareStats = ref(false)
const savingSchedule = ref(false)
const runningBackground = ref(false)
const savedSummary = ref<DubiasFingerprintSummary | null>(null)
const scheduledIntervalOptions = computed(() => [
  { value: '21600', label: t('admin.dubias.intervals.h6') },
  { value: '43200', label: t('admin.dubias.intervals.h12') },
  { value: '86400', label: t('admin.dubias.intervals.h24') },
  { value: '259200', label: t('admin.dubias.intervals.h72') },
])
const savedOutcomeClass = computed(() => {
  const o = savedSummary.value?.outcome
  if (o === 'match') return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
  if (o === 'mismatch' || o === 'not_model' || o === 'error') return 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300'
  if (o === 'low') return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
  if (o === 'unlisted') return 'bg-slate-100 text-slate-700 dark:bg-dark-700 dark:text-slate-300'
  return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
})

function resolveDefaultFormat() {
  if (props.account) {
    if (props.account.platform === 'anthropic') return 'anthropic'
    if (props.account.platform === 'gemini') return 'gemini'
    if (props.account.platform === 'openai' && (props.account.type === 'oauth' || props.account.type === 'setup-token')) return 'responses'
    return 'openai'
  }
  return 'openai'
}

function reset() {
  Object.assign(options, defaultOptions(props.account?.platform, props.account?.platform === 'openai' && (props.account?.type === 'oauth' || props.account?.type === 'setup-token')))
  options.format = resolveDefaultFormat()
  customMode.value = false
  connectionMode.value = managed.value ? 'proxy' : 'auto'
  model.value = ''
  modelOptions.value = []
  baseUrl.value = ''
  scheduledEnabled.value = false
  scheduledInterval.value = '43200'
  scheduledShareStats.value = false
  savedSummary.value = null
  telemetry.resetRoute()
  samples.value = []
  analysis.value = null
  outcome.value = 'unscorable'
  tokenizerReport.value = null
}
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
  if (modelOptions.value.length > 0) {
    for (const item of modelOptions.value) {
      pushOption(item.id, item.display_name)
    }
  } else {
    const platform = props.account?.platform?.toLowerCase() || ''
    for (const m of bank.value?.models || []) {
      const fam = (m.family || '').toLowerCase()
      const slug = normalizeDubiasSlug(m.id || '')
      if (effectiveManaged.value && platform) {
        if (platform === 'openai' && !fam.includes('openai') && !slug.startsWith('gpt-') && !slug.startsWith('o')) continue
        if (platform === 'anthropic' && !fam.includes('anthropic') && !slug.includes('claude')) continue
        if (platform === 'gemini' && !fam.includes('google') && !fam.includes('gemini') && !slug.includes('gemini')) continue
        if (platform === 'grok' && !fam.includes('xai') && !slug.includes('grok')) continue
      }
      pushOption(slug || m.id, m.display_name)
    }
  }
  if (model.value.trim() && !seen.has(model.value.trim())) {
    pushOption(model.value.trim())
  }
  return list
})

function pickDefaultAccountModel(): string {
  const available = modelOptions.value.map(item => item.id).filter(Boolean)
  if (available.length === 0) return ''
  const bankSlugs = buildBankSlugSet()
  const isInBank = (id: string) => bankSlugs.has(normalizeDubiasSlug(id))
  if (props.account?.platform === 'openai') {
    const candidates = available.filter(id => !/astra|-pro\b|^gpt-image-|^codex-auto-/i.test(id))
    const pool = candidates.length > 0 ? candidates : available
    const inBank = pool.find(isInBank)
    if (inBank) return inBank
    for (const preferred of ['gpt-5.4', 'gpt-5.5', 'gpt-5.4-mini', 'gpt-5.2']) {
      if (pool.includes(preferred)) return preferred
    }
    return pool[0] || ''
  }
  if (props.account?.platform === 'anthropic' || props.account?.platform === 'antigravity') {
    const sonnetInBank = available.find(id => id.includes('sonnet') && isInBank(id))
    if (sonnetInBank) return sonnetInBank
    const sonnet = available.find(id => id.includes('sonnet'))
    if (sonnet) return sonnet
  }
  return available.find(isInBank) || available[0] || ''
}

watch([() => props.show, () => props.account?.id], async ([show]) => {
  if (show) {
    reset()
    await Promise.all([loadBank(), loadExistingAccountRecord(), loadAccountModels()])
    if (!model.value && modelOptions.value.length > 0) {
      model.value = pickDefaultAccountModel()
    }
  } else {
    stop()
  }
})
watch(effectiveManaged, isManaged => { if (isManaged) connectionMode.value = 'proxy' })
watch(() => options.format, format => { if (format === 'gemini' && options.service_tier === 'ultrafast') options.service_tier = 'default' })
async function loadBank() { try { bank.value = await adminAPI.dubias.bankInfo() } catch { bank.value = null } }
async function loadExistingAccountRecord() {
  if (!props.account) return
  try {
    const rec = await adminAPI.dubias.getRecord('account', props.account.id)
    if (!rec) return
    savedSummary.value = rec
    scheduledEnabled.value = !!rec.enabled
    scheduledInterval.value = String(rec.interval_seconds || 43200)
    if (rec.options) {
      if (rec.options.effort !== undefined) options.effort = rec.options.effort
      if (rec.options.service_tier) options.service_tier = rec.options.service_tier
      if (rec.options.stream !== undefined) options.stream = rec.options.stream
      if (rec.options.parallel !== undefined) options.parallel = rec.options.parallel
      if (rec.options.tokenizer_probe !== undefined) options.tokenizer_probe = rec.options.tokenizer_probe
      if (rec.options.image_mode !== undefined) options.image_mode = rec.options.image_mode
      if (rec.options.auto_verify !== undefined) options.auto_verify = rec.options.auto_verify
      options.relaxed = rec.options.relaxed ?? true
      scheduledShareStats.value = !!rec.options.share_stats
      if (rec.options.model) model.value = rec.options.model
      const isOAuthLocked = props.account.type === 'oauth' || props.account.type === 'setup-token'
      if (!isOAuthLocked && rec.options.format && formats.includes(rec.options.format)) {
        options.format = rec.options.format
      }
    }
    if (!model.value && rec.tested_model && rec.outcome !== 'error') {
      model.value = rec.tested_model
    }
  } catch {
    savedSummary.value = null
  }
}
async function saveAccountSchedule() {
  if (!props.account || savingSchedule.value || runningBackground.value) return
  savingSchedule.value = true
  try {
    const trimmedModel = model.value.trim()
    const saved = await adminAPI.dubias.updateAccountConfig(props.account.id, {
      enabled: scheduledEnabled.value,
      interval_seconds: Number(scheduledInterval.value) || 43200,
      model: trimmedModel,
      options: {
        ...options,
        model: trimmedModel || undefined,
        share_stats: scheduledShareStats.value,
      },
    })
    savedSummary.value = saved
    appStore.showSuccess(t('admin.dubias.scheduleSaved'))
    emit('completed', saved)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    savingSchedule.value = false
  }
}
async function runAccountBackground() {
  if (!props.account || savingSchedule.value || runningBackground.value) return
  runningBackground.value = true
  try {
    const saved = await adminAPI.dubias.runAccount(props.account.id, model.value.trim() || undefined)
    savedSummary.value = saved
    if (saved?.tested_model && !model.value.trim()) {
      model.value = saved.tested_model
    }
    if (saved?.outcome === 'error') {
      appStore.showError(saved.error_message || t('admin.dubias.error'))
    } else {
      appStore.showSuccess(t('admin.dubias.backgroundCheckDone'))
    }
    emit('completed', saved)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    runningBackground.value = false
  }
}
async function loadChallenges(signal: AbortSignal) {
  const fresh = await adminAPI.dubias.challenges(signal)
  if (!signal.aborted) challenges.value = fresh
}
async function loadAccountModels(notify = false) {
  if (!props.account || loadingModels.value) return
  loadingModels.value = true
  try {
    modelOptions.value = await adminAPI.accounts.getAvailableModels(props.account.id) as Array<{ id: string; display_name?: string }>
    if (!model.value.trim() && modelOptions.value.length > 0) {
      model.value = pickDefaultAccountModel()
    }
    if (notify) {
      if (modelOptions.value.length > 0) {
        appStore.showSuccess(t('admin.dubias.modelsFetched', { count: modelOptions.value.length }))
      } else {
        appStore.showWarning?.(t('admin.dubias.noModelsFetched'))
      }
    }
  } catch (err) {
    modelOptions.value = []
    if (notify) {
      appStore.showError(extractApiErrorMessage(err, t('admin.dubias.noModelsFetched')))
    }
  } finally {
    loadingModels.value = false
  }
}
function close() { stop(); emit('close') }
function stop() {
  controller.value?.abort()
  controller.value = null
  running.value = false
  for (const sample of samples.value) {
    if (!sample.pending) continue
    sample.pending = false
    sample.status = t('admin.dubias.stopped')
  }
}
function clearSample(index: number) {
  samples.value[index] = { id: index, status: t('admin.dubias.empty'), pending: false, text: '', expectedCount: challenges.value[index].expected_count }
}
async function getModels() {
  if (loadingModels.value) return
  loadingModels.value = true
  try {
    const { listModels } = await import('@/api/admin/dubias')
    modelOptions.value = await listModels({ mode: connectionMode.value, workerUrl: workerUrl.value }, { baseUrl: baseUrl.value, apiKey: apiKey.value, model: model.value, format: options.format, effort: options.effort }, new AbortController().signal)
    if (!model.value.trim() && modelOptions.value.length > 0) {
      model.value = modelOptions.value[0]?.id || ''
    }
    if (modelOptions.value.length > 0) {
      appStore.showSuccess(t('admin.dubias.modelsFetched', { count: modelOptions.value.length }))
    } else {
      appStore.showWarning?.(t('admin.dubias.noModelsFetched'))
    }
  } catch (err) {
    modelOptions.value = []
    appStore.showError(extractApiErrorMessage(err, t('admin.dubias.noModelsFetched')))
  } finally {
    loadingModels.value = false
  }
}
async function verifyWorker() { try { const ok = await checkWorker(workerUrl.value, new AbortController().signal); window.alert(ok ? 'OK' : 'Invalid worker') } catch { window.alert('Invalid worker') } }
function targetConfig(): DubiasRequestConfig {
  return {
    // Managed requests use the server's endpoint; the client only needs a valid URL to build the path.
    baseUrl: effectiveManaged.value && !baseUrl.value.trim() ? 'https://managed.sub2api.internal' : baseUrl.value,
    apiKey: apiKey.value, model: model.value, format: options.format,
    effort: options.effort, serviceTier: options.service_tier, stream: options.stream,
  }
}

type Transport = ReturnType<typeof createTransport>

async function targetTransport(config: DubiasRequestConfig, signal: AbortSignal): Promise<Transport> {
  const connection: Connection = {
    mode: connectionMode.value, workerUrl: workerUrl.value,
    account_id: effectiveManaged.value ? props.account?.id : undefined,
    onHostHash: hash => { if (!signal.aborted) telemetry.managedHash.value = hash },
  }
  const route = await resolveRoute(connection, config, signal)
  signal.throwIfAborted()
  const transport = createTransport(connection, route)
  if (!effectiveManaged.value) {
    telemetry.actualRoute.value = route
    return transport
  }
  // Wait for the proxy headers before deciding whether a managed target can share statistics.
  return async (...args) => {
    const response = await transport(...args)
    if (!signal.aborted) telemetry.actualRoute.value = route
    return response
  }
}

async function runSample(index: number, config: DubiasRequestConfig, transport: Transport, signal: AbortSignal) {
  const sample = samples.value[index]
  const challenge = challenges.value[index]
  try {
    let prompt: string | { png: string; text: string } = challenge.prompt
    if (options.image_mode) {
      const { promptRenderer } = await import('../upstream/promptImage.js')
      const font = await fetch('/dubias/prompt-font.otf', { signal }).then(response => response.arrayBuffer())
      prompt = await promptRenderer(font)(challenge.prompt)
    }
    const meter = throughputMeter()
    const response = await transport(requestEndpoint(config), config, completionBody(config, prompt), signal)
    const snapshot = await readCompletion(response, config.format, text => {
      if (signal.aborted) return
      sample.text = text
      sample.status = t('admin.dubias.sampled', { count: parseNumbers(text).length, target: sample.expectedCount })
    }, state => { sample.snapshot = meter.result(state.usage) }, options.relaxed ? sample.expectedCount : undefined, meter)
    if (signal.aborted) return
    sample.snapshot = meter.result(snapshot.usage)
    sample.status = snapshot.capped ? t('admin.dubias.capped') : t('admin.dubias.complete')
  } catch (error) {
    if (signal.aborted) return
    sample.error = error instanceof Error ? error.message : String(error)
    sample.status = t('admin.dubias.error')
  } finally {
    sample.pending = false
  }
}
async function start(resampleIndex?: number) {
  controller.value?.abort()
  controller.value = new AbortController()
  const { signal } = controller.value
  running.value = true
  analysis.value = null
  telemetry.resetRoute()
  try {
    if (resampleIndex === undefined) {
      samples.value = []
      tokenizerReport.value = null
      await loadChallenges(signal)
      if (signal.aborted) return
    }
    const indexes = resampleIndex === undefined ? [0, 1, 2] : [resampleIndex]
    for (const index of indexes) {
      samples.value[index] = {
        id: index, status: t('admin.dubias.requesting'), pending: true,
        text: '', expectedCount: challenges.value[index].expected_count,
      }
    }
    const config = targetConfig()
    const transport = await targetTransport(config, signal)
    const tokPromise = options.tokenizer_probe && resampleIndex === undefined
      ? runTokenizer(config, transport, signal) : undefined
    const sample = (index: number) => runSample(index, config, transport, signal)
    if (options.parallel) await Promise.all(indexes.map(sample))
    else {
      for (const index of indexes) {
        if (signal.aborted) break
        await sample(index)
      }
    }
    if (signal.aborted || resampleIndex !== undefined) return
    const record = options.auto_verify ? await verify(signal) : undefined
    if (tokPromise && record?.target_id) {
      void tokPromise.then(async () => {
        if (signal.aborted || !tokenizerReport.value || record.tokenizer_report === tokenizerReport.value) return
        // Update the managed record without counting the same detection twice.
        await adminAPI.dubias.saveRecord({
          ...record, tokenizer_report: tokenizerReport.value, share_stats: false, api_host_hash: undefined,
        }, signal)
      }).catch(() => { /* The main result is already saved. */ })
    }
  } catch (error) {
    if (signal.aborted) return
    const message = extractApiErrorMessage(error, t('admin.dubias.error'))
    for (const sample of samples.value) {
      if (!sample.pending) continue
      sample.pending = false
      sample.status = t('admin.dubias.error')
      sample.error = message
    }
    appStore.showError(message)
  } finally {
    if (!signal.aborted) running.value = false
  }
}

async function runTokenizer(config: DubiasRequestConfig, transport: Transport, signal: AbortSignal) {
  const meta = { createdAt: Date.now(), model: config.model }
  try {
    const bankValue = await adminAPI.dubias.tokenizerBank(signal)
    const run = await probeTokenizer(config, bankValue, {
      url: requestEndpoint(config), transport, signal, concurrency: options.parallel ? 4 : 1,
      onUpdate: progress => {
        if (!signal.aborted) tokenizerReport.value = makeTokenizerReport(progress, bankValue, meta)
      },
    })
    if (!signal.aborted) tokenizerReport.value = makeTokenizerReport(run, bankValue, meta)
  } catch {
    if (!signal.aborted) tokenizerReport.value = null
  }
}

async function verify(signal = controller.value?.signal ?? new AbortController().signal) {
  const outputs = samples.value.filter(sample => sample.text).map(sample => ({ text: sample.text, expected_count: sample.expectedCount }))
  if (!outputs.length) return
  const result = await adminAPI.dubias.analyze({ outputs, strict: !options.relaxed, requested_model: model.value }, signal)
  if (signal.aborted) return
  analysis.value = result.analysis
  outcome.value = result.outcome
  const hash = await telemetry.statsHash()
  const record: SaveDubiasRecordPayload = {
    target_type: effectiveManaged.value && props.account ? 'account' : undefined,
    target_id: effectiveManaged.value ? props.account?.id : undefined,
    tested_model: model.value, options: { ...options, model: model.value.trim() || undefined, share_stats: !!hash },
    analysis: result.analysis, outcome: result.outcome, tokenizer_report: tokenizerReport.value,
    api_host_hash: hash, share_stats: !!hash,
  }
  const saved = await adminAPI.dubias.saveRecord(record, signal)
  emit('completed', saved)
  return record
}
function exportReport() { const blob = new Blob([JSON.stringify({ model: model.value, options, samples: samples.value, analysis: analysis.value, outcome: outcome.value, tokenizer: tokenizerReport.value }, null, 2)], { type: 'application/json' }); const link = document.createElement('a'); link.href = URL.createObjectURL(blob); link.download = `dubias-${Date.now()}.json`; link.click(); URL.revokeObjectURL(link.href) }
</script>
