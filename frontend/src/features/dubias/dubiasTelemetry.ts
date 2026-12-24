import { computed, ref, watch, type Ref } from 'vue'
import type { ConnectionMode, Route } from '@/api/admin/dubias'
import { isLocalApiUrl } from './upstream/dubiasShared.js'

const preferenceKey = 'dubias-detection-stats'

export function extractPublicHttpsHost(baseUrl: string): string | null {
  let url: URL
  try {
    url = new URL(baseUrl)
  } catch {
    return null
  }
  if (url.protocol !== 'https:' || url.username || url.password || isLocalApiUrl(url)) return null
  const host = url.hostname.replace(/\.$/, '')
  if (host.length > 253 || /\.(?:\d+|test|invalid|example|onion|home|corp|intranet)$/.test(host)) return null
  return host.split('.').every(label => /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/.test(label)) ? host : null
}

export async function hashApiHost(hostname: string) {
  const bytes = new TextEncoder().encode(`dubias:api-host:v1:${hostname}`)
  const hash = await crypto.subtle.digest('SHA-256', bytes)
  return Array.from(new Uint8Array(hash), byte => byte.toString(16).padStart(2, '0')).join('')
}

export function useDubiasTelemetry(custom: Ref<boolean>, baseUrl: Ref<string>, mode: Ref<ConnectionMode>) {
  const preferred = ref(localStorage.getItem(preferenceKey) !== 'false')
  const actualRoute = ref<Route>()
  const managedHash = ref('')
  const host = computed(() => custom.value ? extractPublicHttpsHost(baseUrl.value) : null)
  function resetRoute() {
    actualRoute.value = undefined
    managedHash.value = ''
  }
  watch([custom, baseUrl, mode], resetRoute, { flush: 'sync' })
  const eligible = computed(() => {
    if (mode.value !== 'proxy' && mode.value !== 'auto') return false
    if (actualRoute.value && actualRoute.value !== 'proxy') return false
    if (custom.value) return !baseUrl.value.trim() || (!!host.value && !!crypto.subtle)
    return actualRoute.value === undefined || !!managedHash.value
  })
  const shareStats = computed({
    get: () => eligible.value && preferred.value,
    set(value: boolean) {
      preferred.value = value
      localStorage.setItem(preferenceKey, String(value))
    },
  })
  async function statsHash() {
    if (!shareStats.value || actualRoute.value !== 'proxy') return undefined
    const hash = custom.value ? host.value && await hashApiHost(host.value) : managedHash.value
    return hash && /^[a-f0-9]{64}$/.test(hash) ? hash : undefined
  }
  return { actualRoute, managedHash, eligible, shareStats, statsHash, resetRoute }
}
