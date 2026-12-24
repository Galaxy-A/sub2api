<template>
  <BaseDialog
    :show="show"
    :title="t('admin.openaiIdentityProfiles.title')"
    width="wide"
    @close="$emit('close')"
  >
    <div class="space-y-4">
      <!-- Header -->
      <div class="flex items-center justify-between">
        <p class="text-sm text-gray-500 dark:text-gray-400">
          {{ t('admin.openaiIdentityProfiles.description') }}
        </p>
        <button @click="openCreate" class="btn btn-primary btn-sm">
          <Icon name="plus" size="sm" class="mr-1" />
          {{ t('admin.openaiIdentityProfiles.createProfile') }}
        </button>
      </div>

      <!-- Profiles Table -->
      <div v-if="loading" class="flex items-center justify-center py-8">
        <Icon name="refresh" size="lg" class="animate-spin text-gray-400" />
      </div>

      <div v-else-if="profiles.length === 0" class="py-8 text-center">
        <div class="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-full bg-gray-100 dark:bg-dark-700">
          <Icon name="shield" size="lg" class="text-gray-400" />
        </div>
        <h4 class="mb-1 text-sm font-medium text-gray-900 dark:text-white">
          {{ t('admin.openaiIdentityProfiles.noProfiles') }}
        </h4>
        <p class="text-sm text-gray-500 dark:text-gray-400">
          {{ t('admin.openaiIdentityProfiles.createFirstProfile') }}
        </p>
      </div>

      <div v-else class="max-h-96 overflow-auto rounded-lg border border-gray-200 dark:border-dark-600">
        <table class="min-w-full divide-y divide-gray-200 dark:divide-dark-700">
          <thead class="sticky top-0 bg-gray-50 dark:bg-dark-700">
            <tr>
              <th class="px-3 py-2 text-left text-xs font-medium uppercase text-gray-500 dark:text-gray-400">
                {{ t('admin.openaiIdentityProfiles.columns.name') }}
              </th>
              <th class="px-3 py-2 text-left text-xs font-medium uppercase text-gray-500 dark:text-gray-400">
                {{ t('admin.openaiIdentityProfiles.columns.scope') }}
              </th>
              <th class="px-3 py-2 text-left text-xs font-medium uppercase text-gray-500 dark:text-gray-400">
                {{ t('admin.openaiIdentityProfiles.columns.originator') }}
              </th>
              <th class="px-3 py-2 text-left text-xs font-medium uppercase text-gray-500 dark:text-gray-400">
                {{ t('admin.openaiIdentityProfiles.columns.version') }}
              </th>
              <th class="px-3 py-2 text-left text-xs font-medium uppercase text-gray-500 dark:text-gray-400">
                {{ t('admin.openaiIdentityProfiles.columns.fingerprint') }}
              </th>
              <th class="px-3 py-2 text-left text-xs font-medium uppercase text-gray-500 dark:text-gray-400">
                {{ t('admin.openaiIdentityProfiles.columns.default') }}
              </th>
              <th class="px-3 py-2 text-left text-xs font-medium uppercase text-gray-500 dark:text-gray-400">
                {{ t('admin.openaiIdentityProfiles.columns.actions') }}
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-200 bg-white dark:divide-dark-700 dark:bg-dark-800">
            <tr v-for="profile in profiles" :key="profile.id" class="hover:bg-gray-50 dark:hover:bg-dark-700">
              <td class="px-3 py-2">
                <div class="flex items-center gap-1.5">
                  <span class="font-medium text-gray-900 dark:text-white text-sm">{{ profile.name }}</span>
                  <span v-if="profile.is_builtin" class="badge badge-secondary text-xs">
                    {{ t('admin.openaiIdentityProfiles.builtin') }}
                  </span>
                </div>
                <div v-if="profile.description" class="text-xs text-gray-500 dark:text-gray-400 max-w-xs truncate">
                  {{ profile.description }}
                </div>
              </td>
              <td class="px-3 py-2">
                <span class="badge text-xs" :class="profile.scope === 'global' ? 'badge-primary' : 'badge-secondary'">
                  {{ profile.scope === 'global'
                    ? t('admin.openaiIdentityProfiles.scope.global')
                    : t('admin.openaiIdentityProfiles.scope.account') }}
                </span>
              </td>
              <td class="px-3 py-2">
                <div class="text-sm text-gray-700 dark:text-gray-300 font-mono">{{ profile.originator || '—' }}</div>
                <div class="text-xs text-gray-400 dark:text-gray-600">{{ profile.identity_mode === 'custom' ? 'custom' : 'codex' }}</div>
              </td>
              <td class="px-3 py-2">
                <div class="text-sm text-gray-700 dark:text-gray-300 font-mono">{{ displayVersion(profile) }}</div>
                <div class="text-xs text-gray-400 dark:text-gray-600">{{ profile.version_source }}</div>
              </td>
              <td class="px-3 py-2">
                <span class="badge text-xs" :class="profile.fingerprint_mode === 'off' ? 'badge-secondary' : 'badge-primary'">
                  {{ profile.fingerprint_mode }}
                </span>
              </td>
              <td class="px-3 py-2">
                <button
                  v-if="profile.scope === 'global' && !profile.is_default"
                  @click="handleSetDefault(profile)"
                  class="p-1 text-gray-400 hover:text-primary-600 dark:hover:text-primary-400"
                  :title="t('admin.openaiIdentityProfiles.setDefault')"
                >
                  <Icon name="checkCircle" size="sm" />
                </button>
                <Icon v-else-if="profile.is_default" name="check" size="sm" class="text-primary-600 dark:text-primary-400" />
                <span v-else class="text-xs text-gray-400 dark:text-gray-600">—</span>
              </td>
              <td class="px-3 py-2">
                <div class="flex items-center gap-1">
                  <button
                    @click="handleEdit(profile)"
                    class="p-1 text-gray-500 hover:text-primary-600 dark:hover:text-primary-400"
                    :title="t('common.edit')"
                  >
                    <Icon name="edit" size="sm" />
                  </button>
                  <button
                    v-if="!profile.is_builtin"
                    @click="handleDelete(profile)"
                    class="p-1 text-gray-500 hover:text-red-600 dark:hover:text-red-400"
                    :title="t('common.delete')"
                  >
                    <Icon name="trash" size="sm" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <template #footer>
      <div class="flex justify-end">
        <button @click="$emit('close')" class="btn btn-secondary">
          {{ t('common.close') }}
        </button>
      </div>
    </template>

    <!-- Create/Edit Modal -->
    <BaseDialog
      :show="showCreateModal || showEditModal"
      :title="showEditModal ? t('admin.openaiIdentityProfiles.editProfile') : t('admin.openaiIdentityProfiles.createProfile')"
      width="wide"
      :z-index="60"
      @close="closeFormModal"
    >
      <form @submit.prevent="handleSubmit" class="space-y-4">
        <!-- Basic Info -->
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="input-label">{{ t('admin.openaiIdentityProfiles.form.name') }}</label>
            <input
              v-model="form.name"
              type="text"
              required
              :disabled="showEditModal && editingProfile?.is_builtin"
              class="input"
              :placeholder="t('admin.openaiIdentityProfiles.form.namePlaceholder')"
            />
          </div>
          <div>
            <label class="input-label">{{ t('admin.openaiIdentityProfiles.form.scope') }}</label>
            <select v-model="form.scope" :disabled="showEditModal && editingProfile?.is_builtin" class="input">
              <option value="global">{{ t('admin.openaiIdentityProfiles.scope.global') }}</option>
              <option value="account">{{ t('admin.openaiIdentityProfiles.scope.account') }}</option>
            </select>
          </div>
        </div>

        <div>
          <label class="input-label">{{ t('admin.openaiIdentityProfiles.form.description') }}</label>
          <input
            v-model="form.description"
            type="text"
            class="input"
            :placeholder="t('admin.openaiIdentityProfiles.form.descriptionPlaceholder')"
          />
        </div>

        <hr class="border-gray-200 dark:border-dark-600" />

        <!-- Identity -->
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="input-label">{{ t('admin.openaiIdentityProfiles.form.identityMode') }}</label>
            <select v-model="form.identity_mode" class="input">
              <option value="codex">{{ t('admin.openaiIdentityProfiles.identityMode.codex') }}</option>
              <option value="custom">{{ t('admin.openaiIdentityProfiles.identityMode.custom') }}</option>
            </select>
            <p class="input-hint text-xs">{{ t('admin.openaiIdentityProfiles.form.identityModeHint') }}</p>
          </div>
          <div>
            <label class="input-label">{{ t('admin.openaiIdentityProfiles.form.originator') }}</label>
            <input
              v-model="form.originator"
              type="text"
              class="input font-mono text-sm"
              :placeholder="form.identity_mode === 'custom' ? 'e.g. my_private_client' : 'e.g. codex_cli_rs'"
            />
          </div>
        </div>

        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="input-label">{{ t('admin.openaiIdentityProfiles.form.versionSource') }}</label>
            <select v-model="form.version_source" class="input">
              <option value="manual">{{ t('admin.openaiIdentityProfiles.versionSource.manual') }}</option>
              <option value="auto_sync">{{ t('admin.openaiIdentityProfiles.versionSource.auto_sync') }}</option>
              <option value="builtin">{{ t('admin.openaiIdentityProfiles.versionSource.builtin') }}</option>
            </select>
            <p class="input-hint text-xs">{{ t('admin.openaiIdentityProfiles.form.versionSourceHint') }}</p>
          </div>
          <div>
            <label class="input-label">{{ t('admin.openaiIdentityProfiles.form.clientVersion') }}</label>
            <input
              v-model="form.client_version"
              type="text"
              class="input font-mono text-sm"
              :disabled="form.version_source !== 'manual'"
              :placeholder="t('admin.openaiIdentityProfiles.form.clientVersionPlaceholder')"
            />
          </div>
        </div>

        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="input-label">{{ t('admin.openaiIdentityProfiles.form.uaSuffix') }}</label>
            <input
              v-model="form.ua_suffix"
              type="text"
              class="input font-mono text-xs"
              :placeholder="t('admin.openaiIdentityProfiles.form.uaSuffixPlaceholder')"
            />
            <p class="input-hint text-xs">{{ t('admin.openaiIdentityProfiles.form.uaSuffixHint') }}</p>
          </div>
          <div>
            <label class="input-label">{{ t('admin.openaiIdentityProfiles.form.uaTrailer') }}</label>
            <input
              v-model="form.ua_trailer"
              type="text"
              class="input font-mono text-xs"
              :placeholder="t('admin.openaiIdentityProfiles.form.uaTrailerPlaceholder')"
            />
            <p class="input-hint text-xs">{{ t('admin.openaiIdentityProfiles.form.uaTrailerHint') }}</p>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="input-label">{{ t('admin.openaiIdentityProfiles.form.deviceId') }}</label>
            <input
              v-model="form.device_id"
              type="text"
              class="input font-mono text-xs"
              :placeholder="t('admin.openaiIdentityProfiles.form.deviceIdPlaceholder')"
            />
          </div>
          <div>
            <label class="input-label">{{ t('admin.openaiIdentityProfiles.form.fingerprintMode') }}</label>
            <select v-model="form.fingerprint_mode" class="input">
              <option value="off">{{ t('admin.openaiIdentityProfiles.fingerprintMode.off') }}</option>
              <option value="device">{{ t('admin.openaiIdentityProfiles.fingerprintMode.device') }}</option>
              <option value="session">{{ t('admin.openaiIdentityProfiles.fingerprintMode.session') }}</option>
              <option value="full">{{ t('admin.openaiIdentityProfiles.fingerprintMode.full') }}</option>
            </select>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="input-label">{{ t('admin.openaiIdentityProfiles.form.identityNamespace') }}</label>
            <input
              v-model="form.identity_namespace"
              type="text"
              class="input font-mono text-xs"
              :placeholder="t('admin.openaiIdentityProfiles.form.identityNamespacePlaceholder')"
            />
          </div>
          <div>
            <label class="input-label">{{ t('admin.openaiIdentityProfiles.form.tlsProfile') }}</label>
            <select v-model="form.tls_profile_id" class="input">
              <option :value="null">{{ t('admin.openaiIdentityProfiles.form.tlsProfileNone') }}</option>
              <option v-for="tls in tlsProfiles" :key="tls.id" :value="tls.id">{{ tls.name }}</option>
            </select>
          </div>
        </div>
      </form>

      <template #footer>
        <div class="flex justify-end gap-3">
          <button @click="closeFormModal" type="button" class="btn btn-secondary">
            {{ t('common.cancel') }}
          </button>
          <button @click="handleSubmit" :disabled="submitting" class="btn btn-primary">
            <Icon v-if="submitting" name="refresh" size="sm" class="mr-1 animate-spin" />
            {{ showEditModal ? t('common.update') : t('common.create') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Delete Confirmation -->
    <ConfirmDialog
      :show="showDeleteDialog"
      :title="t('admin.openaiIdentityProfiles.deleteProfile')"
      :message="t('admin.openaiIdentityProfiles.deleteConfirmMessage', { name: deletingProfile?.name })"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      :danger="true"
      @confirm="confirmDelete"
      @cancel="showDeleteDialog = false"
    />
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { OpenAIIdentityProfile } from '@/api/admin/openaiIdentityProfile'
import type { TLSFingerprintProfile } from '@/api/admin/tlsFingerprintProfile'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Icon from '@/components/icons/Icon.vue'

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits<{
  close: []
}>()

// eslint-disable-next-line @typescript-eslint/no-unused-vars
void emit // suppress unused warning - emit is used via $emit in template

const { t } = useI18n()
const appStore = useAppStore()

const profiles = ref<OpenAIIdentityProfile[]>([])
const tlsProfiles = ref<TLSFingerprintProfile[]>([])
const loading = ref(false)
const submitting = ref(false)
const showCreateModal = ref(false)
const showEditModal = ref(false)
const showDeleteDialog = ref(false)
const editingProfile = ref<OpenAIIdentityProfile | null>(null)
const deletingProfile = ref<OpenAIIdentityProfile | null>(null)

const form = reactive({
  name: '',
  scope: 'account' as 'global' | 'account',
  description: '',
  identity_mode: 'codex' as 'codex' | 'custom',
  originator: '',
  client_version: '',
  ua_suffix: '',
  ua_trailer: '',
  version_source: 'auto_sync' as 'manual' | 'auto_sync' | 'builtin',
  device_id: '',
  fingerprint_mode: 'off' as 'off' | 'device' | 'session' | 'full',
  identity_namespace: '',
  tls_profile_id: null as number | null
})

// Load profiles when dialog opens
watch(() => props.show, (newVal) => {
  if (newVal) {
    loadProfiles()
    loadTLSProfiles()
  }
})

const loadProfiles = async () => {
  loading.value = true
  try {
    profiles.value = await adminAPI.openAIIdentityProfiles.list()
  } catch (error) {
    appStore.showError(t('admin.openaiIdentityProfiles.loadFailed'))
    console.error('Error loading OpenAI identity profiles:', error)
  } finally {
    loading.value = false
  }
}

const loadTLSProfiles = async () => {
  try {
    tlsProfiles.value = await adminAPI.tlsFingerprintProfiles.list()
  } catch (error) {
    console.error('Error loading TLS fingerprint profiles:', error)
  }
}

const displayVersion = (profile: OpenAIIdentityProfile): string => {
  if (profile.version_source === 'builtin') return t('admin.openaiIdentityProfiles.versionBuiltin')
  return profile.client_version || '—'
}

const resetForm = () => {
  form.name = ''
  form.scope = 'account'
  form.description = ''
  form.identity_mode = 'codex'
  form.originator = ''
  form.client_version = ''
  form.ua_suffix = ''
  form.ua_trailer = ''
  form.version_source = 'auto_sync'
  form.device_id = ''
  form.fingerprint_mode = 'off'
  form.identity_namespace = ''
  form.tls_profile_id = null
}

const openCreate = () => {
  resetForm()
  showCreateModal.value = true
}

const closeFormModal = () => {
  showCreateModal.value = false
  showEditModal.value = false
  editingProfile.value = null
  resetForm()
}

const handleEdit = (profile: OpenAIIdentityProfile) => {
  editingProfile.value = profile
  form.name = profile.name
  form.scope = profile.scope
  form.description = profile.description || ''
  form.identity_mode = profile.identity_mode
  form.originator = profile.originator
  form.client_version = profile.client_version
  form.ua_suffix = profile.ua_suffix
  form.ua_trailer = profile.ua_trailer
  form.version_source = profile.version_source
  form.device_id = profile.device_id
  form.fingerprint_mode = profile.fingerprint_mode
  form.identity_namespace = profile.identity_namespace
  form.tls_profile_id = profile.tls_profile_id
  showEditModal.value = true
}

const handleDelete = (profile: OpenAIIdentityProfile) => {
  deletingProfile.value = profile
  showDeleteDialog.value = true
}

const handleSetDefault = async (profile: OpenAIIdentityProfile) => {
  try {
    await adminAPI.openAIIdentityProfiles.setDefault(profile.id)
    appStore.showSuccess(t('admin.openaiIdentityProfiles.defaultSetSuccess'))
    loadProfiles()
  } catch (error: any) {
    appStore.showError(extractApiErrorMessage(error, t('admin.openaiIdentityProfiles.defaultSetFailed')))
    console.error('Error setting default OpenAI identity profile:', error)
  }
}

const handleSubmit = async () => {
  if (!form.name.trim()) {
    appStore.showError(t('admin.openaiIdentityProfiles.form.name') + ' ' + t('common.required'))
    return
  }

  submitting.value = true
  try {
    const data = {
      name: form.name.trim(),
      scope: form.scope,
      description: form.description.trim(),
      identity_mode: form.identity_mode,
      originator: form.originator.trim(),
      client_version: form.client_version.trim(),
      ua_suffix: form.ua_suffix,
      ua_trailer: form.ua_trailer.trim(),
      version_source: form.version_source,
      device_id: form.device_id.trim(),
      fingerprint_mode: form.fingerprint_mode,
      identity_namespace: form.identity_namespace.trim(),
      tls_profile_id: form.tls_profile_id
    }

    if (showEditModal.value && editingProfile.value) {
      await adminAPI.openAIIdentityProfiles.update(editingProfile.value.id, data)
      appStore.showSuccess(t('admin.openaiIdentityProfiles.updateSuccess'))
    } else {
      await adminAPI.openAIIdentityProfiles.create(data)
      appStore.showSuccess(t('admin.openaiIdentityProfiles.createSuccess'))
    }

    closeFormModal()
    loadProfiles()
  } catch (error: any) {
    appStore.showError(extractApiErrorMessage(error, t('admin.openaiIdentityProfiles.saveFailed')))
    console.error('Error saving OpenAI identity profile:', error)
  } finally {
    submitting.value = false
  }
}

const confirmDelete = async () => {
  if (!deletingProfile.value) return

  try {
    await adminAPI.openAIIdentityProfiles.delete(deletingProfile.value.id)
    appStore.showSuccess(t('admin.openaiIdentityProfiles.deleteSuccess'))
    showDeleteDialog.value = false
    deletingProfile.value = null
    loadProfiles()
  } catch (error: any) {
    appStore.showError(extractApiErrorMessage(error, t('admin.openaiIdentityProfiles.deleteFailed')))
    console.error('Error deleting OpenAI identity profile:', error)
  }
}
</script>
