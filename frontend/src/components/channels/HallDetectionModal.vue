<template>
  <BaseDialog :show="show" :title="modalTitle" width="extra-wide" @close="emit('close')">
    <div class="space-y-5">
      <!-- Overall Detection Summary Banner -->
      <div
        class="flex flex-wrap items-center justify-between gap-3 rounded-xl border px-4 py-3"
        :class="overallBannerClass"
      >
        <div class="flex flex-wrap items-center gap-2.5">
          <span
            class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-semibold"
            :class="statusBadgeClass(detection?.status)"
          >
            <span class="h-1.5 w-1.5 rounded-full" :class="statusDotClass(detection?.status)"></span>
            {{ statusLabel(detection?.status) }}
          </span>
          <span
            v-if="detection?.model"
            class="rounded bg-white/80 px-2 py-0.5 font-mono text-xs font-medium text-gray-800 dark:bg-dark-800 dark:text-gray-200"
          >
            {{ detection.model }}
          </span>
          <span v-if="detection?.user_reason" class="text-xs text-gray-600 dark:text-gray-300">
            {{ detection.user_reason }}
          </span>
        </div>
        <span v-if="detection?.detected_at" class="text-xs text-gray-500 dark:text-gray-400">
          {{ t('hallDetection.detectedAt', { time: formatTime(detection.detected_at) }) }}
        </span>
      </div>

      <!-- 3-Stage Verification Cards -->
      <div class="grid grid-cols-1 gap-4 lg:grid-cols-3">
        <!-- Stage 1: Model Fingerprint Detection -->
        <div class="rounded-xl border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-800/60">
          <div class="flex items-center justify-between gap-2">
            <span class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('hallDetection.stageFingerprint') }}
            </span>
            <span
              class="rounded-full px-2 py-0.5 text-[11px] font-medium"
              :class="stageBadgeClass(detection?.detection_stage?.state)"
            >
              {{ stageStateLabel(detection?.detection_stage?.state) }}
            </span>
          </div>
          <div class="mt-3 space-y-1.5 text-xs text-gray-600 dark:text-gray-300">
            <div class="flex items-center justify-between">
              <span class="text-gray-400">{{ t('hallDetection.testedModel') }}</span>
              <span class="font-mono font-medium">
                {{ detection?.detection_stage?.model || detection?.model || '—' }}
              </span>
            </div>
            <div v-if="detection?.detection_stage?.finished_at" class="flex items-center justify-between">
              <span class="text-gray-400">{{ t('hallDetection.finishedAt') }}</span>
              <span>{{ formatTime(detection.detection_stage.finished_at) }}</span>
            </div>
            <div
              v-if="detection?.detection_stage?.reason_code"
              class="rounded bg-amber-50 px-2 py-1 text-[11px] text-amber-700 dark:bg-amber-900/30 dark:text-amber-300"
            >
              {{ detection.detection_stage.reason_code }}
            </div>
          </div>
        </div>

        <!-- Stage 2: Logic Reasoning Q&A Test -->
        <div class="rounded-xl border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-800/60">
          <div class="flex items-center justify-between gap-2">
            <span class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('hallDetection.stageText') }}
            </span>
            <span
              class="rounded-full px-2 py-0.5 text-[11px] font-medium"
              :class="textStageBadgeClass"
            >
              {{ textStageLabel }}
            </span>
          </div>
          <div class="mt-3 space-y-1.5 text-xs text-gray-600 dark:text-gray-300">
            <div class="flex items-center justify-between">
              <span class="text-gray-400">{{ t('hallDetection.testedModel') }}</span>
              <span class="font-mono font-medium">
                {{ detection?.text_stage?.model || '—' }}
                <template v-if="detection?.text_stage?.reasoning_effort">
                  ({{ detection.text_stage.reasoning_effort }})
                </template>
              </span>
            </div>
            <div v-if="detection?.text?.answer" class="flex items-center justify-between">
              <span class="text-gray-400">{{ t('hallDetection.modelAnswer') }}</span>
              <span
                class="rounded px-2 py-0.5 font-mono font-bold"
                :class="
                  detection.text.result === true
                    ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
                    : detection.text.result === false
                      ? 'bg-red-50 text-red-600 dark:bg-red-900/30 dark:text-red-300'
                      : 'bg-gray-100 text-gray-800 dark:bg-dark-700 dark:text-gray-200'
                "
              >
                {{ detection.text.answer }}
              </span>
            </div>
            <div v-if="detection?.text?.question" class="pt-1">
              <button
                type="button"
                class="text-[11px] font-medium text-primary-600 hover:underline dark:text-primary-400"
                @click="showQuestion = !showQuestion"
              >
                {{
                  showQuestion
                    ? t('hallDetection.hideQuestion')
                    : t('hallDetection.showQuestion')
                }}
              </button>
              <pre
                v-if="showQuestion"
                class="mt-1.5 max-h-36 overflow-y-auto whitespace-pre-wrap rounded-lg bg-gray-50 p-2.5 text-[11px] leading-relaxed text-gray-700 dark:bg-dark-900/70 dark:text-gray-300"
              >{{ detection.text.question }}</pre>
            </div>
          </div>
        </div>

        <!-- Stage 3: Live Image Generation Test -->
        <div class="rounded-xl border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-800/60">
          <div class="flex items-center justify-between gap-2">
            <span class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('hallDetection.stageImage') }}
            </span>
            <span
              class="rounded-full px-2 py-0.5 text-[11px] font-medium"
              :class="stageBadgeClass(detection?.image_stage?.state)"
            >
              {{ stageStateLabel(detection?.image_stage?.state) }}
            </span>
          </div>
          <div class="mt-3 space-y-2 text-xs text-gray-600 dark:text-gray-300">
            <div class="flex items-center justify-between">
              <span class="text-gray-400">{{ t('hallDetection.testedModel') }}</span>
              <span class="font-mono font-medium">
                {{ detection?.image_stage?.model || '—' }}
              </span>
            </div>
            <div v-if="latestImageTitle" class="truncate text-gray-700 dark:text-gray-200" :title="latestImageTitle">
              {{ t('hallDetection.imagePrompt') }}：{{ latestImageTitle }}
            </div>
            <div v-if="latestImagePreviewUrl" class="pt-1">
              <button
                type="button"
                class="group relative block w-full overflow-hidden rounded-lg border border-gray-200 bg-gray-50 dark:border-dark-700 dark:bg-dark-900"
                @click="openLightbox(detection!.image!)"
              >
                <img
                  :src="latestImagePreviewUrl"
                  :alt="latestImageTitle"
                  loading="lazy"
                  class="h-36 w-full object-cover transition-transform duration-200 group-hover:scale-105"
                />
                <span class="absolute bottom-1.5 right-1.5 rounded bg-black/60 px-2 py-0.5 text-[10px] text-white">
                  {{ t('hallDetection.clickZoom') }}
                </span>
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Historical Image Gallery -->
      <div class="space-y-3">
        <div class="flex items-center justify-between">
          <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('hallDetection.historyGalleryTitle') }}
            <span v-if="historyImages.length" class="ml-1 text-xs font-normal text-gray-400">
              ({{ historyImages.length }})
            </span>
          </h4>
        </div>

        <div v-if="loadingImages" class="py-8 text-center text-xs text-gray-400">
          {{ t('common.loading', 'Loading...') }}
        </div>
        <div
          v-else-if="historyImages.length === 0"
          class="rounded-xl border border-dashed border-gray-200 py-8 text-center text-xs text-gray-400 dark:border-dark-700"
        >
          {{ t('hallDetection.noHistoryImages') }}
        </div>
        <div v-else class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
          <button
            v-for="rec in historyImages"
            :key="rec.id || rec.image.token"
            type="button"
            class="group flex flex-col overflow-hidden rounded-xl border border-gray-200 bg-white text-left transition-shadow hover:shadow-md dark:border-dark-700 dark:bg-dark-800/70"
            @click="openLightbox(rec.image, rec.published_at)"
          >
            <div class="relative aspect-square w-full overflow-hidden bg-gray-100 dark:bg-dark-900">
              <img
                :src="resolveHallArtifactUrl(rec.image.preview_url || rec.image.url)"
                :alt="rec.image.title_zh || rec.image.title_en || rec.id"
                loading="lazy"
                class="h-full w-full object-cover transition-transform duration-200 group-hover:scale-105"
              />
              <span
                v-if="rec.verification"
                class="absolute left-2 top-2 rounded-full px-2 py-0.5 text-[10px] font-semibold shadow-sm"
                :class="statusBadgeClass(rec.verification)"
              >
                {{ statusLabel(rec.verification) }}
              </span>
            </div>
            <div class="flex flex-1 flex-col justify-between p-2.5 text-xs">
              <div
                class="line-clamp-1 font-medium text-gray-800 dark:text-gray-200"
                :title="formatImageTitle(rec.image)"
              >
                {{ formatImageTitle(rec.image) || '#' + rec.id }}
              </div>
              <div class="mt-1 text-[11px] text-gray-400">
                {{ formatTime(rec.published_at) }}
              </div>
            </div>
          </button>
        </div>
      </div>

      <!-- Full-Resolution Lightbox Overlay inside Modal -->
      <div
        v-if="lightbox"
        class="rounded-xl border border-primary-200 bg-gray-950/95 p-4 text-white dark:border-primary-800"
      >
        <div class="mb-2.5 flex items-center justify-between gap-2 text-xs">
          <div class="truncate font-medium">
            {{ lightbox.title }}
            <span v-if="lightbox.time" class="ml-2 text-gray-400">{{ lightbox.time }}</span>
          </div>
          <button
            type="button"
            class="rounded bg-white/15 px-2.5 py-1 text-xs hover:bg-white/25"
            @click="lightbox = null"
          >
            {{ t('hallDetection.closeZoom') }}
          </button>
        </div>
        <div class="flex max-h-[60vh] justify-center overflow-auto">
          <img
            :src="lightbox.url"
            :alt="lightbox.title"
            class="max-h-[56vh] rounded-lg object-contain"
          />
        </div>
      </div>
    </div>

    <template #footer>
      <div class="flex justify-end">
        <button type="button" class="btn btn-secondary text-sm" @click="emit('close')">
          {{ t('common.close', '关闭') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import {
  getPublicGroupImages,
  resolveHallArtifactUrl,
  type HallDetectionDetail,
  type HallDetectionImage,
  type HallImageRecord
} from '@/api/hallDetections'
import { getProviderImages } from '@/api/admin/upstreamHall'

const props = defineProps<{
  show: boolean
  title: string
  detection?: HallDetectionDetail | null
  upstreamGroupId?: number
  localGroupId?: number
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const { t, locale } = useI18n()

const showQuestion = ref(false)
const loadingImages = ref(false)
const historyImages = ref<HallImageRecord[]>([])
const lightbox = ref<{ url: string; title: string; time?: string } | null>(null)

const modalTitle = computed(() =>
  t('hallDetection.modalTitle', { name: props.title || '' })
)

function formatImageTitle(img?: HallDetectionImage | null): string {
  if (!img) return ''
  const isZh = String(locale.value || 'zh').toLowerCase().startsWith('zh')
  if (isZh) {
    return img.title_zh || img.title_en || ''
  }
  return img.title_en || img.title_zh || ''
}

const latestImageTitle = computed(() => formatImageTitle(props.detection?.image))
const latestImagePreviewUrl = computed(() =>
  resolveHallArtifactUrl(props.detection?.image?.preview_url || props.detection?.image?.url)
)

const overallBannerClass = computed(() => {
  const st = props.detection?.status || ''
  if (['passed', 'verified', 'match'].includes(st)) {
    return 'border-emerald-200 bg-emerald-50/70 dark:border-emerald-800/50 dark:bg-emerald-950/25'
  }
  if (['detection_failed', 'failed', 'mismatch'].includes(st)) {
    return 'border-red-200 bg-red-50/70 dark:border-red-800/50 dark:bg-red-950/25'
  }
  if (['suspected', 'insufficient_evidence'].includes(st)) {
    return 'border-amber-200 bg-amber-50/70 dark:border-amber-800/50 dark:bg-amber-950/25'
  }
  return 'border-gray-200 bg-gray-50/70 dark:border-dark-700 dark:bg-dark-800/50'
})

function statusBadgeClass(st?: string): string {
  if (['passed', 'verified', 'match', 'green'].includes(st || '')) {
    return 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/50 dark:text-emerald-200'
  }
  if (['detection_failed', 'failed', 'mismatch', 'red'].includes(st || '')) {
    return 'bg-red-100 text-red-700 dark:bg-red-900/50 dark:text-red-200'
  }
  if (['suspected', 'insufficient_evidence', 'yellow'].includes(st || '')) {
    return 'bg-amber-100 text-amber-800 dark:bg-amber-900/50 dark:text-amber-200'
  }
  return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
}

function statusDotClass(st?: string): string {
  if (['passed', 'verified', 'match'].includes(st || '')) return 'bg-emerald-500'
  if (['detection_failed', 'failed', 'mismatch'].includes(st || '')) return 'bg-red-500'
  if (['suspected', 'insufficient_evidence'].includes(st || '')) return 'bg-amber-500'
  return 'bg-gray-400'
}

function statusLabel(st?: string): string {
  switch (st) {
    case 'passed':
    case 'verified':
    case 'match':
      return t('hallDetection.statusPassed')
    case 'suspected':
      return t('hallDetection.statusSuspected')
    case 'detection_failed':
    case 'failed':
    case 'mismatch':
      return t('hallDetection.statusFailed')
    case 'insufficient_evidence':
      return t('hallDetection.statusInsufficient')
    default:
      return t('hallDetection.statusNotTested')
  }
}

function stageBadgeClass(state?: string): string {
  if (state === 'completed' || state === 'passed') {
    return 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
  }
  if (state === 'failed') {
    return 'bg-red-50 text-red-600 dark:bg-red-900/30 dark:text-red-300'
  }
  return 'bg-gray-100 text-gray-500 dark:bg-dark-700 dark:text-gray-400'
}

function stageStateLabel(state?: string): string {
  if (state === 'completed' || state === 'passed') return t('hallDetection.stageCompleted')
  if (state === 'failed') return t('hallDetection.stageFailed')
  return t('hallDetection.statusNotTested')
}

const textStageBadgeClass = computed(() => {
  if (props.detection?.text?.result === true) {
    return 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
  }
  if (props.detection?.text?.result === false || props.detection?.text_stage?.state === 'failed') {
    return 'bg-red-50 text-red-600 dark:bg-red-900/30 dark:text-red-300'
  }
  return stageBadgeClass(props.detection?.text_stage?.state)
})

const textStageLabel = computed(() => {
  if (props.detection?.text?.result === true) return t('hallDetection.answerCorrect')
  if (props.detection?.text?.result === false) return t('hallDetection.answerWrong')
  return stageStateLabel(props.detection?.text_stage?.state)
})

function formatTime(iso?: string): string {
  if (!iso) return ''
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

function openLightbox(img: HallDetectionImage, publishedAt?: string) {
  const url = resolveHallArtifactUrl(img.url || img.preview_url)
  if (!url) return
  lightbox.value = {
    url,
    title: formatImageTitle(img),
    time: publishedAt ? formatTime(publishedAt) : undefined
  }
}

async function fetchHistoryGallery() {
  historyImages.value = []
  if (!props.show) return
  loadingImages.value = true
  try {
    if (props.upstreamGroupId && props.upstreamGroupId > 0) {
      historyImages.value = await getProviderImages(props.upstreamGroupId)
    } else if (props.localGroupId && props.localGroupId > 0) {
      historyImages.value = await getPublicGroupImages(props.localGroupId)
    }
  } catch {
    historyImages.value = []
  } finally {
    loadingImages.value = false
  }
}

watch(
  () => [props.show, props.upstreamGroupId, props.localGroupId],
  ([isOpen]) => {
    lightbox.value = null
    showQuestion.value = false
    if (isOpen) {
      void fetchHistoryGallery()
    }
  },
  { immediate: true }
)
</script>
