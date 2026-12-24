/**
 * Admin OpenAI Identity Profile API endpoints
 * Handles OpenAI client identity spoofing profile CRUD for administrators
 */

import { apiClient } from '../client'

/**
 * OpenAI identity profile interface
 */
export interface OpenAIIdentityProfile {
  id: number
  name: string
  scope: 'global' | 'account'
  is_default: boolean
  is_builtin: boolean
  identity_mode: 'codex' | 'custom'
  originator: string
  client_version: string
  ua_suffix: string
  ua_trailer: string
  version_source: 'manual' | 'auto_sync' | 'builtin'
  device_id: string
  fingerprint_mode: 'off' | 'device' | 'session' | 'full'
  identity_namespace: string
  tls_profile_id: number | null
  description: string
  extra_json: Record<string, unknown> | null
  created_at: string
  updated_at: string
}

/**
 * Create profile request
 */
export interface CreateIdentityProfileRequest {
  name: string
  scope: 'global' | 'account'
  identity_mode?: string
  originator?: string
  client_version?: string
  ua_suffix?: string
  ua_trailer?: string
  version_source?: string
  device_id?: string
  fingerprint_mode?: string
  identity_namespace?: string
  tls_profile_id?: number | null
  description?: string
  extra_json?: Record<string, unknown> | null
}

/**
 * Update profile request
 */
export interface UpdateIdentityProfileRequest {
  name?: string
  scope?: 'global' | 'account'
  identity_mode?: string
  originator?: string
  client_version?: string
  ua_suffix?: string
  ua_trailer?: string
  version_source?: string
  device_id?: string
  fingerprint_mode?: string
  identity_namespace?: string
  tls_profile_id?: number | null
  description?: string
  extra_json?: Record<string, unknown> | null
}

export async function list(): Promise<OpenAIIdentityProfile[]> {
  const { data } = await apiClient.get<OpenAIIdentityProfile[]>('/admin/openai-identity-profiles')
  return data
}

export async function getById(id: number): Promise<OpenAIIdentityProfile> {
  const { data } = await apiClient.get<OpenAIIdentityProfile>(`/admin/openai-identity-profiles/${id}`)
  return data
}

export async function create(profileData: CreateIdentityProfileRequest): Promise<OpenAIIdentityProfile> {
  const { data } = await apiClient.post<OpenAIIdentityProfile>('/admin/openai-identity-profiles', profileData)
  return data
}

export async function update(id: number, updates: UpdateIdentityProfileRequest): Promise<OpenAIIdentityProfile> {
  const { data } = await apiClient.put<OpenAIIdentityProfile>(`/admin/openai-identity-profiles/${id}`, updates)
  return data
}

export async function deleteProfile(id: number): Promise<{ message: string }> {
  const { data } = await apiClient.delete<{ message: string }>(`/admin/openai-identity-profiles/${id}`)
  return data
}

export async function setDefault(id: number): Promise<{ message: string }> {
  const { data } = await apiClient.put<{ message: string }>(`/admin/openai-identity-profiles/${id}/default`)
  return data
}

export const openAIIdentityProfileAPI = {
  list,
  getById,
  create,
  update,
  delete: deleteProfile,
  setDefault
}

export default openAIIdentityProfileAPI
