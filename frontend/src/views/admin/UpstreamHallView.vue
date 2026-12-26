<template>
  <AppLayout>
    <div class="space-y-4">
      <!-- Top Hall API Connection & Sync Summary Card -->
      <div class="card overflow-hidden">
        <div class="flex flex-wrap items-center justify-between gap-3 px-5 py-3.5">
          <div class="flex flex-wrap items-center gap-2.5">
            <span class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('admin.upstreamHall.configCardTitle') }}
            </span>
            <span
              v-if="settings.hall_api_key_configured"
              class="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 px-2.5 py-0.5 text-xs font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300"
            >
              <span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
              {{ t('admin.upstreamHall.configConfigured') }} ({{ settings.hall_api_key_masked }})
            </span>
            <span
              v-else
              class="inline-flex items-center gap-1.5 rounded-full bg-amber-50 px-2.5 py-0.5 text-xs font-medium text-amber-700 dark:bg-amber-900/30 dark:text-amber-300"
            >
              <span class="h-1.5 w-1.5 rounded-full bg-amber-500"></span>
              {{ t('admin.upstreamHall.configMissing') }}
            </span>
            <span class="text-xs text-gray-500 dark:text-gray-400">
              {{ settings.base_url }} · +{{ formatRate(settings.default_profit_margin) }}
            </span>
            <span
              v-if="settings.last_sync_at"
              class="text-xs text-gray-400 dark:text-gray-500"
            >
              {{ t('admin.upstreamHall.lastSyncedAt', { time: formatTime(settings.last_sync_at) }) }}
            </span>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <button
              type="button"
              class="btn btn-secondary text-xs"
              @click="configExpanded = !configExpanded"
            >
              <Icon name="edit" size="sm" class="mr-1.5" />
              {{
                configExpanded
                  ? t('admin.upstreamHall.collapseConfig')
                  : t('admin.upstreamHall.editConfig')
              }}
            </button>
            <button
              type="button"
              class="btn btn-primary text-xs"
              :disabled="syncing || !settings.hall_api_key_configured"
              @click="handleSyncNow"
            >
              <Icon name="refresh" size="sm" class="mr-1.5" :class="syncing ? 'animate-spin' : ''" />
              {{ syncing ? t('admin.upstreamHall.syncing') : t('admin.upstreamHall.syncNow') }}
            </button>
          </div>
        </div>

        <div
          v-if="settings.last_sync_error"
          class="border-t border-red-100 bg-red-50/70 px-5 py-2 text-xs text-red-700 dark:border-red-900/40 dark:bg-red-950/30 dark:text-red-300"
        >
          {{ settings.last_sync_error }}
        </div>

        <!-- Collapsible Settings Form -->
        <div
          v-if="configExpanded"
          class="border-t border-gray-100 bg-gray-50/60 px-5 py-4 dark:border-dark-700 dark:bg-dark-800/40"
        >
          <div class="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-5">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                {{ t('admin.upstreamHall.baseUrlLabel') }}
              </label>
              <input
                v-model.trim="settingsForm.base_url"
                type="text"
                class="input text-sm"
                :placeholder="t('admin.upstreamHall.baseUrlPlaceholder')"
              />
            </div>

            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                {{ t('admin.upstreamHall.hallKeyLabel') }}
              </label>
              <input
                v-model.trim="settingsForm.hall_api_key"
                type="password"
                autocomplete="off"
                class="input text-sm"
                :placeholder="
                  settings.hall_api_key_configured
                    ? t('admin.upstreamHall.hallKeyPlaceholderKeep', {
                        masked: settings.hall_api_key_masked
                      })
                    : t('admin.upstreamHall.hallKeyPlaceholderNew')
                "
              />
            </div>

            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                {{ t('admin.upstreamHall.proxyLabel') }}
              </label>
              <select v-model.number="settingsForm.proxy_id" class="input text-sm">
                <option :value="0">{{ t('admin.upstreamHall.proxyDirectOrEnv') }}</option>
                <option v-for="px in localProxies" :key="px.id" :value="px.id">
                  #{{ px.id }} · {{ px.name || `${px.protocol}://${px.host}:${px.port}` }}
                </option>
              </select>
            </div>

            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                {{ t('admin.upstreamHall.defaultProfitLabel') }}
              </label>
              <input
                v-model.number="settingsForm.default_profit_margin"
                type="number"
                min="0"
                max="100"
                step="0.005"
                class="input text-sm"
              />
            </div>

            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                {{ t('admin.upstreamHall.intervalMinutesLabel') }}
              </label>
              <input
                v-model.number="settingsForm.interval_minutes"
                type="number"
                min="1"
                max="1440"
                step="1"
                class="input text-sm"
              />
            </div>
          </div>

          <div class="mt-3.5 flex flex-wrap items-center justify-between gap-3">
            <div class="flex flex-wrap items-center gap-5 text-xs text-gray-700 dark:text-gray-300">
              <label class="inline-flex cursor-pointer items-center gap-2">
                <input
                  v-model="settingsForm.auto_sync_enabled"
                  type="checkbox"
                  class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                />
                <span>{{ t('admin.upstreamHall.autoSyncEnabledLabel') }}</span>
              </label>
              <label class="inline-flex cursor-pointer items-center gap-2">
                <input
                  v-model="settingsForm.auto_pause_unavailable"
                  type="checkbox"
                  class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                />
                <span>{{ t('admin.upstreamHall.autoPauseLabel') }}</span>
              </label>
            </div>

            <button
              type="button"
              class="btn btn-primary text-xs"
              :disabled="savingSettings"
              @click="handleSaveSettings"
            >
              {{
                savingSettings
                  ? t('admin.upstreamHall.savingSettings')
                  : t('admin.upstreamHall.saveSettings')
              }}
            </button>
          </div>
        </div>
      </div>

      <!-- Tabs + Filter Toolbar -->
      <div class="card overflow-hidden">
        <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 px-5 py-3 dark:border-dark-700">
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="rounded-lg px-3.5 py-1.5 text-sm font-medium transition-colors"
              :class="
                activeTab === 'catalog'
                  ? 'bg-primary-600 text-white shadow-sm'
                  : 'text-gray-600 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-dark-700'
              "
              @click="activeTab = 'catalog'"
            >
              {{ t('admin.upstreamHall.tabCatalog', { count: filteredCatalog.length }) }}
            </button>
            <button
              type="button"
              class="rounded-lg px-3.5 py-1.5 text-sm font-medium transition-colors"
              :class="
                activeTab === 'bindings'
                  ? 'bg-primary-600 text-white shadow-sm'
                  : 'text-gray-600 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-dark-700'
              "
              @click="activeTab = 'bindings'"
            >
              {{ t('admin.upstreamHall.tabBindings', { count: bindings.length }) }}
            </button>
          </div>

          <button
            type="button"
            class="btn btn-secondary text-xs"
            :disabled="loadingCatalog || !settings.hall_api_key_configured"
            @click="loadAll(true)"
          >
            <Icon name="refresh" size="sm" class="mr-1.5" :class="loadingCatalog ? 'animate-spin' : ''" />
            {{ t('admin.upstreamHall.refreshCatalog') }}
          </button>
        </div>

        <!-- Catalog Tab -->
        <div v-if="activeTab === 'catalog'">
          <!-- AIHub-Style Multi-Dimensional Sort, Search, Filter & Top Pagination Toolbar -->
          <div class="border-b border-gray-100 px-5 py-3.5 dark:border-dark-700">
            <HallFilterToolbar
              v-model:state="filterState"
              v-model:page="currentPage"
              v-model:page-size="pageSize"
              :time-range="timeRange"
              show-time-range
              :total-filtered="filteredCatalog.length"
              :platforms="platformOptions"
              :available-models="availableModels"
              :available-tools="availableTools"
              @update:time-range="handleTimeRangeChange"
            >
              <template #extra-controls>
                <select
                  v-model="adminFilters.availability"
                  class="rounded-md border border-slate-200 bg-white px-2.5 py-1 text-xs text-slate-700 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300"
                >
                  <option value="available">{{ t('admin.upstreamHall.filterAvailableOnly') }}</option>
                  <option value="all">{{ t('admin.upstreamHall.filterAllStatus') }}</option>
                </select>

                <select
                  v-model="adminFilters.boundState"
                  class="rounded-md border border-slate-200 bg-white px-2.5 py-1 text-xs text-slate-700 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300"
                >
                  <option value="all">{{ t('admin.upstreamHall.filterBindAll') }}</option>
                  <option value="bound">{{ t('admin.upstreamHall.filterBindBound') }}</option>
                  <option value="unbound">{{ t('admin.upstreamHall.filterBindUnbound') }}</option>
                </select>

                <div class="inline-flex rounded-md border border-slate-200 bg-slate-50 p-0.5 text-xs dark:border-dark-600 dark:bg-dark-800">
                  <button
                    type="button"
                    class="rounded px-2 py-0.5 font-medium transition-colors"
                    :class="
                      viewMode === 'cards'
                        ? 'bg-white text-primary-600 shadow-xs dark:bg-dark-700 dark:text-primary-400'
                        : 'text-gray-500 hover:text-gray-800 dark:text-gray-400'
                    "
                    @click="viewMode = 'cards'"
                  >
                    {{ t('hallDetection.cardView') }}
                  </button>
                  <button
                    type="button"
                    class="rounded px-2 py-0.5 font-medium transition-colors"
                    :class="
                      viewMode === 'table'
                        ? 'bg-white text-primary-600 shadow-xs dark:bg-dark-700 dark:text-primary-400'
                        : 'text-gray-500 hover:text-gray-800 dark:text-gray-400'
                    "
                    @click="viewMode = 'table'"
                  >
                    {{ t('hallDetection.tableView') }}
                  </button>
                </div>
              </template>
            </HallFilterToolbar>
          </div>

          <div v-if="!settings.hall_api_key_configured" class="px-6 py-12 text-center text-sm text-gray-500 dark:text-gray-400">
            {{ t('admin.upstreamHall.emptyNeedKey') }}
          </div>
          <div v-else-if="loadingCatalog && catalogItems.length === 0" class="px-6 py-12 text-center text-sm text-gray-500 dark:text-gray-400">
            Loading...
          </div>
          <div v-else-if="filteredCatalog.length === 0" class="px-6 py-12 text-center text-sm text-gray-500 dark:text-gray-400">
            {{ t('admin.upstreamHall.emptyCatalog') }}
          </div>
          <div v-else>
            <!-- AIHub-Style 2-Column Rich Hall Cards -->
            <div
              v-if="viewMode === 'cards'"
              class="grid grid-cols-1 gap-4 p-5 xl:grid-cols-2"
            >
              <HallProviderCard
                v-for="item in pagedCatalog"
                :key="`card-${item.group_id}`"
                :title="item.code"
                :subtitle-id="item.group_id"
                :platform="item.platform"
                :description="item.public_detail"
                :available="item.available"
                :availability-unknown="item.availability_unknown"
                :visible-in-hall="item.visible_in_hall"
                :rate-multiplier="item.rate_multiplier"
                :secondary-rate-text="cardSecondaryRate(item)"
                :bound-label="cardBoundLabel(item)"
                :warnings="item.warnings"
                :models="item.models"
                :detection="item.detection"
                :metrics="item.metrics"
                :time-range-label="timeRange"
                :primary-action-label="
                  item.local_bindings && item.local_bindings.length
                    ? t('admin.upstreamHall.btnAdjust')
                    : t('admin.upstreamHall.btnOnboard')
                "
                :primary-action-secondary-style="Boolean(item.local_bindings && item.local_bindings.length)"
                @primary-click="openBindModalFromCatalog(item)"
                @test-click="openDetectionFromCatalog(item)"
              />
            </div>

            <!-- Compact Table View -->
            <div v-else class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-100 text-sm dark:divide-dark-700">
              <thead class="bg-gray-50/70 text-left text-xs font-semibold uppercase tracking-wider text-gray-500 dark:bg-dark-800/60 dark:text-gray-400">
                <tr>
                  <th class="px-5 py-3">{{ t('admin.upstreamHall.colUpstreamGroup') }}</th>
                  <th class="px-4 py-3">{{ t('admin.upstreamHall.colPlatformModels') }}</th>
                  <th class="px-4 py-3">{{ t('admin.upstreamHall.colQuality') }}</th>
                  <th class="px-4 py-3">{{ t('admin.upstreamHall.colPricing') }}</th>
                  <th class="px-5 py-3 text-right">{{ t('admin.upstreamHall.colActions') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 dark:divide-dark-700">
                <tr
                  v-for="item in pagedCatalog"
                  :key="item.group_id"
                  class="hover:bg-gray-50/70 dark:hover:bg-dark-800/40"
                >
                  <td class="px-5 py-3.5 align-top">
                    <div class="flex items-start gap-2.5">
                      <button
                        v-if="itemPreviewUrl(item.detection)"
                        type="button"
                        class="group relative h-11 w-11 shrink-0 overflow-hidden rounded-lg border border-gray-200 bg-gray-100 dark:border-dark-700 dark:bg-dark-900"
                        :title="t('hallDetection.viewDetailBtn')"
                        @click="openDetectionFromCatalog(item)"
                      >
                        <img
                          :src="itemPreviewUrl(item.detection)"
                          :alt="item.code"
                          loading="lazy"
                          class="h-full w-full object-cover transition-transform duration-200 group-hover:scale-110"
                        />
                      </button>

                      <div class="min-w-0 flex-1">
                        <div class="flex flex-wrap items-center gap-1.5">
                          <span class="font-semibold text-gray-900 dark:text-white">{{ item.code }}</span>
                          <span class="text-xs text-gray-400">#{{ item.group_id }}</span>
                          <button
                            v-if="item.model_detection_status || item.detection"
                            type="button"
                            class="inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-[11px] font-medium transition-opacity hover:opacity-80"
                            :class="
                              ['passed', 'verified', 'match'].includes(item.model_detection_status || '')
                                ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
                                : ['detection_failed', 'failed', 'mismatch'].includes(item.model_detection_status || '')
                                  ? 'bg-red-50 text-red-600 dark:bg-red-900/30 dark:text-red-300'
                                  : 'bg-amber-50 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
                            "
                            @click="openDetectionFromCatalog(item)"
                          >
                            <span>{{ item.model_detection_status || 'details' }}</span>
                            <span class="underline">{{ t('hallDetection.viewDetailBtn') }}</span>
                          </button>
                          <span
                            v-for="warn in item.warnings || []"
                            :key="warn"
                            class="rounded bg-red-50 px-1.5 py-0.5 text-[11px] font-medium text-red-600 dark:bg-red-900/30 dark:text-red-300"
                          >
                            {{ warn }}
                          </span>
                        </div>
                        <p
                          v-if="item.public_detail"
                          class="mt-1 max-w-md line-clamp-2 text-xs text-gray-500 dark:text-gray-400"
                          :title="item.public_detail"
                        >
                          {{ item.public_detail }}
                        </p>
                      </div>
                    </div>
                  </td>

                  <td class="px-4 py-3.5 align-top">
                    <div class="mb-1.5">
                      <span class="inline-flex items-center rounded-md bg-primary-50 px-2 py-0.5 text-xs font-medium uppercase text-primary-700 dark:bg-primary-900/30 dark:text-primary-300">
                        {{ item.platform }}
                      </span>
                    </div>
                    <div v-if="item.models && item.models.length" class="flex max-w-xs flex-wrap gap-1">
                      <span
                        v-for="m in item.models.slice(0, 4)"
                        :key="m"
                        class="rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[11px] text-gray-700 dark:bg-dark-700 dark:text-gray-300"
                      >
                        {{ m }}
                      </span>
                      <span
                        v-if="item.models.length > 4"
                        class="rounded bg-gray-100 px-1.5 py-0.5 text-[11px] text-gray-500 dark:bg-dark-700 dark:text-gray-400"
                        :title="item.models.join(', ')"
                      >
                        +{{ item.models.length - 4 }}
                      </span>
                    </div>
                    <span v-else class="text-xs text-gray-400">
                      {{ t('admin.upstreamHall.modelsEmpty') }}
                    </span>
                  </td>

                  <td class="px-4 py-3.5 align-top text-xs">
                    <div class="flex items-center gap-1.5">
                      <span
                        class="h-2 w-2 rounded-full"
                        :class="
                          item.available
                            ? 'bg-emerald-500'
                            : isItemServiceable(item)
                              ? 'bg-amber-500'
                              : 'bg-red-500'
                        "
                      ></span>
                      <span
                        :class="
                          item.available
                            ? 'font-medium text-emerald-700 dark:text-emerald-300'
                            : isItemServiceable(item)
                              ? 'font-medium text-amber-700 dark:text-amber-300'
                              : 'font-medium text-red-600 dark:text-red-400'
                        "
                      >
                        {{
                          item.available
                            ? t('admin.upstreamHall.statusOnline')
                            : isItemServiceable(item)
                              ? t('hallDetection.probeUnknownTag')
                              : t('admin.upstreamHall.statusOffline')
                        }}
                      </span>
                      <span v-if="item.probe_success_rate_6h > 0" class="text-gray-600 dark:text-gray-300">
                        · {{ formatPercent(item.probe_success_rate_6h) }}
                      </span>
                    </div>
                    <div class="mt-1 text-gray-400 dark:text-gray-500">
                      <span v-if="item.avg_ttft_ms > 0">TTFT {{ Math.round(item.avg_ttft_ms) }}ms</span>
                      <span v-if="item.output_tps > 0" class="ml-2">{{ item.output_tps.toFixed(1) }} tok/s</span>
                    </div>
                  </td>

                  <td class="px-4 py-3.5 align-top">
                    <div class="font-mono text-sm font-semibold text-gray-900 dark:text-white">
                      {{ formatRate(item.rate_multiplier) }}x
                    </div>
                    <div v-if="item.local_bindings && item.local_bindings.length" class="mt-1 space-y-1">
                      <div
                        v-for="b in item.local_bindings"
                        :key="b.account_id"
                        class="inline-flex items-center rounded bg-emerald-50 px-2 py-0.5 text-xs font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300"
                      >
                        {{
                          t('admin.upstreamHall.boundBadge', {
                            group: b.local_group_name || `#${b.local_group_id}`,
                            sale: formatRate(b.local_group_rate_multiplier || b.last_sale_rate)
                          })
                        }}
                      </div>
                    </div>
                    <div v-else class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
                      {{
                        t('admin.upstreamHall.estSaleLabel', {
                          margin: formatRate(settings.default_profit_margin)
                        })
                      }}:
                      <span class="font-mono font-medium text-primary-600 dark:text-primary-400">
                        {{ formatRate(item.rate_multiplier + settings.default_profit_margin) }}x
                      </span>
                    </div>
                  </td>

                  <td class="px-5 py-3.5 text-right align-top">
                    <button
                      type="button"
                      class="btn text-xs"
                      :class="
                        item.local_bindings && item.local_bindings.length
                          ? 'btn-secondary'
                          : 'btn-primary'
                      "
                      @click="openBindModalFromCatalog(item)"
                    >
                      {{
                        item.local_bindings && item.local_bindings.length
                          ? t('admin.upstreamHall.btnAdjust')
                          : t('admin.upstreamHall.btnOnboard')
                      }}
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
            </div>

            <!-- Pagination -->
            <div class="flex flex-wrap items-center justify-between gap-3 border-t border-gray-100 px-5 py-3 text-xs text-gray-500 dark:border-dark-700 dark:text-gray-400">
              <span>
                {{
                  t('admin.upstreamHall.pageSummary', {
                    total: filteredCatalog.length,
                    page: currentPage,
                    pages: totalPages
                  })
                }}
              </span>
              <div class="flex items-center gap-2">
                <button
                  type="button"
                  class="btn btn-secondary px-2.5 py-1 text-xs"
                  :disabled="currentPage <= 1"
                  @click="currentPage--"
                >
                  {{ t('admin.upstreamHall.prevPage') }}
                </button>
                <button
                  type="button"
                  class="btn btn-secondary px-2.5 py-1 text-xs"
                  :disabled="currentPage >= totalPages"
                  @click="currentPage++"
                >
                  {{ t('admin.upstreamHall.nextPage') }}
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Bound Products Tab -->
        <div v-else>
          <div v-if="bindings.length === 0" class="px-6 py-12 text-center text-sm text-gray-500 dark:text-gray-400">
            {{ t('admin.upstreamHall.emptyBindings') }}
          </div>
          <div v-else class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-100 text-sm dark:divide-dark-700">
              <thead class="bg-gray-50/70 text-left text-xs font-semibold uppercase tracking-wider text-gray-500 dark:bg-dark-800/60 dark:text-gray-400">
                <tr>
                  <th class="px-5 py-3">{{ t('admin.upstreamHall.colLocalAccount') }}</th>
                  <th class="px-4 py-3">{{ t('admin.upstreamHall.colUpstreamSource') }}</th>
                  <th class="px-4 py-3">{{ t('admin.upstreamHall.colPriceFormula') }}</th>
                  <th class="px-4 py-3">{{ t('admin.upstreamHall.colSyncPolicy') }}</th>
                  <th class="px-5 py-3 text-right">{{ t('admin.upstreamHall.colActions') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 dark:divide-dark-700">
                <tr
                  v-for="b in bindings"
                  :key="b.account_id"
                  class="hover:bg-gray-50/70 dark:hover:bg-dark-800/40"
                >
                  <td class="px-5 py-3.5 align-top">
                    <div class="flex items-center gap-1.5">
                      <span class="font-semibold text-gray-900 dark:text-white">{{ b.account_name }}</span>
                      <span class="text-xs text-gray-400">#{{ b.account_id }}</span>
                    </div>
                    <div class="mt-1 flex flex-wrap items-center gap-1.5 text-xs">
                      <span class="rounded bg-primary-50 px-1.5 py-0.5 uppercase text-primary-700 dark:bg-primary-900/30 dark:text-primary-300">
                        {{ b.account_platform }}
                      </span>
                      <span
                        v-if="b.schedulable"
                        class="rounded bg-emerald-50 px-1.5 py-0.5 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300"
                      >
                        {{ t('admin.upstreamHall.schedulableOn') }}
                      </span>
                      <span
                        v-else-if="b.paused_by_hall"
                        class="rounded bg-amber-50 px-1.5 py-0.5 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300"
                      >
                        {{ t('admin.upstreamHall.schedulablePausedByHall') }}
                      </span>
                      <span
                        v-else
                        class="rounded bg-gray-100 px-1.5 py-0.5 text-gray-600 dark:bg-dark-700 dark:text-gray-400"
                      >
                        {{ t('admin.upstreamHall.schedulableOff') }}
                      </span>
                    </div>
                  </td>

                  <td class="px-4 py-3.5 align-top">
                    <div class="flex items-start gap-2.5">
                      <button
                        v-if="itemPreviewUrl(b.detection)"
                        type="button"
                        class="group h-10 w-10 shrink-0 overflow-hidden rounded-lg border border-gray-200 bg-gray-100 dark:border-dark-700 dark:bg-dark-900"
                        :title="t('hallDetection.viewDetailBtn')"
                        @click="openDetectionFromBinding(b)"
                      >
                        <img
                          :src="itemPreviewUrl(b.detection)"
                          :alt="b.upstream_code"
                          loading="lazy"
                          class="h-full w-full object-cover transition-transform duration-200 group-hover:scale-110"
                        />
                      </button>
                      <div>
                        <div class="font-medium text-gray-900 dark:text-white">
                          {{ b.upstream_code || `#${b.upstream_group_id}` }}
                          <span class="text-xs text-gray-400">#{{ b.upstream_group_id }}</span>
                        </div>
                        <div class="mt-1 flex flex-wrap items-center gap-1.5 text-xs">
                          <span
                            class="h-2 w-2 rounded-full"
                            :class="
                              b.last_availability_unknown
                                ? 'bg-amber-500'
                                : b.last_available
                                  ? 'bg-emerald-500'
                                  : 'bg-red-500'
                            "
                          ></span>
                          <span class="text-gray-500 dark:text-gray-400">
                            {{
                              b.last_availability_unknown
                                ? t('hallDetection.probeUnknownTag')
                                : b.last_available
                                  ? t('admin.upstreamHall.statusOnline')
                                  : t('admin.upstreamHall.statusOffline')
                            }}
                          </span>
                          <button
                            type="button"
                            class="text-primary-600 hover:underline dark:text-primary-400"
                            @click="openDetectionFromBinding(b)"
                          >
                            · {{ t('hallDetection.viewDetailBtn') }}
                          </button>
                        </div>
                      </div>
                    </div>
                  </td>

                  <td class="px-4 py-3.5 align-top">
                    <div class="font-mono text-xs text-gray-700 dark:text-gray-200">
                      {{ formatRate(b.account_rate_multiplier) }}x
                      <span class="text-gray-400">+</span>
                      <span class="text-amber-600 dark:text-amber-400">{{ formatRate(b.profit_margin) }}</span>
                      <span class="text-gray-400">=</span>
                      <span class="text-sm font-bold text-emerald-600 dark:text-emerald-400">
                        {{ formatRate(b.local_group_rate_multiplier || b.last_sale_rate) }}x
                      </span>
                    </div>
                    <div class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                      → {{ b.local_group_name || `#${b.local_group_id}` }}
                      <span class="text-gray-400">(#{{ b.local_group_id }})</span>
                    </div>
                  </td>

                  <td class="px-4 py-3.5 align-top text-xs">
                    <div class="flex flex-wrap gap-1">
                      <span
                        v-if="b.auto_sync_price"
                        class="rounded bg-blue-50 px-1.5 py-0.5 text-blue-700 dark:bg-blue-900/30 dark:text-blue-300"
                      >
                        {{ t('admin.upstreamHall.policyAutoPrice') }}
                      </span>
                      <span
                        v-if="b.auto_pause_unavailable"
                        class="rounded bg-purple-50 px-1.5 py-0.5 text-purple-700 dark:bg-purple-900/30 dark:text-purple-300"
                      >
                        {{ t('admin.upstreamHall.policyAutoPause') }}
                      </span>
                      <span
                        v-if="b.sync_models"
                        class="rounded bg-teal-50 px-1.5 py-0.5 text-teal-700 dark:bg-teal-900/30 dark:text-teal-300"
                      >
                        {{ t('admin.upstreamHall.policySyncModels') }}
                      </span>
                    </div>
                    <div v-if="b.last_synced_at" class="mt-1 text-gray-400">
                      {{ formatTime(b.last_synced_at) }}
                    </div>
                    <div v-if="b.last_sync_error" class="mt-1 text-red-600 dark:text-red-400">
                      {{ b.last_sync_error }}
                    </div>
                  </td>

                  <td class="px-5 py-3.5 text-right align-top">
                    <div class="inline-flex items-center gap-2">
                      <button
                        type="button"
                        class="btn btn-secondary text-xs"
                        @click="openBindModalFromBinding(b)"
                      >
                        {{ t('admin.upstreamHall.btnEditProfit') }}
                      </button>
                      <button
                        type="button"
                        class="btn btn-secondary text-xs text-red-600 hover:text-red-700 dark:text-red-400"
                        @click="handleUnbind(b)"
                      >
                        {{ t('admin.upstreamHall.btnUnbind') }}
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>

    <!-- Onboard & Profit Pricing Modal -->
    <BaseDialog
      :show="bindModal.show"
      :title="
        t('admin.upstreamHall.modalTitleOnboard', {
          code: bindModal.item?.code || `#${bindModal.upstreamGroupId}`
        })
      "
      width="wide"
      @close="bindModal.show = false"
    >
      <div v-if="bindModal.item" class="space-y-5">
        <!-- Live Formula Preview -->
        <div class="rounded-xl border border-primary-200 bg-primary-50/60 p-4 dark:border-primary-800/50 dark:bg-primary-900/20">
          <div class="grid grid-cols-1 items-center gap-3 sm:grid-cols-3">
            <div>
              <div class="text-xs text-gray-500 dark:text-gray-400">
                {{ t('admin.upstreamHall.modalFormulaCost') }}
              </div>
              <div class="mt-1 font-mono text-lg font-bold text-gray-900 dark:text-white">
                {{ formatRate(bindModal.item.rate_multiplier) }}x
              </div>
            </div>

            <div>
              <label class="block text-xs font-medium text-gray-700 dark:text-gray-300">
                + {{ t('admin.upstreamHall.modalFormulaMargin') }}
              </label>
              <input
                v-model.number="bindForm.profit_margin"
                type="number"
                min="0"
                max="100"
                step="0.005"
                class="input mt-1 font-mono text-sm font-semibold"
              />
            </div>

            <div>
              <div class="text-xs text-gray-500 dark:text-gray-400">
                = {{ t('admin.upstreamHall.modalFormulaSale') }}
              </div>
              <div
                class="mt-1 font-mono text-xl font-bold"
                :class="
                  computedSaleRate > 0
                    ? 'text-emerald-600 dark:text-emerald-400'
                    : 'text-red-600 dark:text-red-400'
                "
              >
                {{ formatRate(computedSaleRate) }}x
              </div>
            </div>
          </div>
          <p v-if="computedSaleRate <= 0" class="mt-2 text-xs text-red-600 dark:text-red-400">
            {{ t('admin.upstreamHall.modalZeroRateWarn') }}
          </p>
        </div>

        <!-- Step 1: Account & Inference Key -->
        <div class="space-y-3 rounded-xl border border-gray-200 p-4 dark:border-dark-700">
          <div class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('admin.upstreamHall.sectionAccount') }}
          </div>

          <div class="flex flex-wrap gap-4 text-xs">
            <label class="inline-flex cursor-pointer items-center gap-2">
              <input
                v-model="bindForm.accountMode"
                type="radio"
                value="new"
                class="text-primary-600 focus:ring-primary-500"
              />
              <span>{{ t('admin.upstreamHall.accountModeNew') }}</span>
            </label>
            <label class="inline-flex cursor-pointer items-center gap-2">
              <input
                v-model="bindForm.accountMode"
                type="radio"
                value="existing"
                class="text-primary-600 focus:ring-primary-500"
              />
              <span>
                {{ t('admin.upstreamHall.accountModeExisting') }} ({{ matchingAccounts.length }})
              </span>
            </label>
          </div>

          <div v-if="bindForm.accountMode === 'new'" class="grid grid-cols-1 gap-3 sm:grid-cols-3">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                {{ t('admin.upstreamHall.accountNameLabel') }}
              </label>
              <input v-model.trim="bindForm.account_name" type="text" class="input text-sm" />
            </div>
            <div class="sm:col-span-2">
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                {{ t('admin.upstreamHall.apiKeyLabelNew') }} *
              </label>
              <input
                v-model.trim="bindForm.api_key"
                type="password"
                autocomplete="off"
                class="input text-sm"
                :placeholder="t('admin.upstreamHall.apiKeyPlaceholderNew')"
              />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                {{ t('admin.upstreamHall.concurrencyLabel') }}
              </label>
              <input
                v-model.number="bindForm.concurrency"
                type="number"
                min="1"
                max="1000"
                class="input text-sm"
              />
            </div>
            <div class="sm:col-span-2">
              <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                {{ t('admin.upstreamHall.proxyLabel') }}
              </label>
              <select v-model.number="bindForm.proxy_id" class="input text-sm">
                <option :value="0">{{ t('admin.upstreamHall.proxyDirectOrEnv') }}</option>
                <option v-for="px in localProxies" :key="px.id" :value="px.id">
                  #{{ px.id }} · {{ px.name || `${px.protocol}://${px.host}:${px.port}` }}
                </option>
              </select>
            </div>
          </div>

          <div v-else class="space-y-3">
            <div v-if="matchingAccounts.length === 0" class="text-xs text-amber-600 dark:text-amber-400">
              {{ t('admin.upstreamHall.noExistingAccount') }}
            </div>
            <div v-else class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div>
                <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                  {{ t('admin.upstreamHall.selectExistingAccount') }}
                </label>
                <select v-model.number="bindForm.account_id" class="input text-sm">
                  <option v-for="acc in matchingAccounts" :key="acc.id" :value="acc.id">
                    #{{ acc.id }} · {{ acc.name }} ({{ formatRate(acc.rate_multiplier ?? 1) }}x)
                  </option>
                </select>
              </div>
              <div>
                <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                  {{ t('admin.upstreamHall.apiKeyLabelExisting') }}
                </label>
                <input
                  v-model.trim="bindForm.api_key"
                  type="password"
                  autocomplete="off"
                  class="input text-sm"
                  :placeholder="t('admin.upstreamHall.apiKeyPlaceholderExisting')"
                />
              </div>
            </div>
            <label class="inline-flex cursor-pointer items-center gap-2 text-xs text-gray-700 dark:text-gray-300">
              <input
                v-model="bindForm.replace_groups"
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              />
              <span>{{ t('admin.upstreamHall.replaceGroupsLabel') }}</span>
            </label>
          </div>
        </div>

        <!-- Step 2: Local Downstream Sales Group -->
        <div class="space-y-3 rounded-xl border border-gray-200 p-4 dark:border-dark-700">
          <div class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('admin.upstreamHall.sectionGroup') }}
          </div>

          <div class="flex flex-wrap gap-4 text-xs">
            <label class="inline-flex cursor-pointer items-center gap-2">
              <input
                v-model="bindForm.groupMode"
                type="radio"
                value="new"
                class="text-primary-600 focus:ring-primary-500"
              />
              <span>{{ t('admin.upstreamHall.groupModeNew') }}</span>
            </label>
            <label class="inline-flex cursor-pointer items-center gap-2">
              <input
                v-model="bindForm.groupMode"
                type="radio"
                value="existing"
                class="text-primary-600 focus:ring-primary-500"
              />
              <span>
                {{ t('admin.upstreamHall.groupModeExisting') }} ({{ matchingGroups.length }})
              </span>
            </label>
          </div>

          <div v-if="bindForm.groupMode === 'new'" class="space-y-3">
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div>
                <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                  {{ t('admin.upstreamHall.groupNameLabel') }}
                </label>
                <input v-model.trim="bindForm.group_name" type="text" class="input text-sm" />
              </div>
              <div>
                <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
                  {{ t('admin.upstreamHall.groupDescLabel') }}
                </label>
                <input v-model.trim="bindForm.group_description" type="text" class="input text-sm" />
              </div>
            </div>
            <label class="inline-flex cursor-pointer items-center gap-2 text-xs text-gray-700 dark:text-gray-300">
              <input
                v-model="bindForm.is_exclusive"
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
              />
              <span>{{ t('admin.upstreamHall.exclusiveGroupLabel') }}</span>
            </label>
          </div>

          <div v-else>
            <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
              {{ t('admin.upstreamHall.selectExistingGroup') }}
            </label>
            <select v-model.number="bindForm.local_group_id" class="input text-sm">
              <option v-for="grp in matchingGroups" :key="grp.id" :value="grp.id">
                #{{ grp.id }} · {{ grp.name }} ({{ formatRate(grp.rate_multiplier) }}x · {{ grp.platform }})
              </option>
            </select>
          </div>
        </div>

        <!-- Step 3: Auto-Sync Policies -->
        <div class="space-y-2.5 rounded-xl border border-gray-200 p-4 text-xs text-gray-700 dark:border-dark-700 dark:text-gray-300">
          <div class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('admin.upstreamHall.sectionPolicy') }}
          </div>
          <label
            v-if="bindModal.item.models && bindModal.item.models.length > 0"
            class="flex cursor-pointer items-center gap-2"
          >
            <input
              v-model="bindForm.sync_models"
              type="checkbox"
              class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            />
            <span>
              {{ t('admin.upstreamHall.syncModelsCheck', { count: bindModal.item.models.length }) }}
            </span>
          </label>
          <label class="flex cursor-pointer items-center gap-2">
            <input
              v-model="bindForm.auto_sync_price"
              type="checkbox"
              class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            />
            <span>{{ t('admin.upstreamHall.autoSyncPriceCheck') }}</span>
          </label>
          <label class="flex cursor-pointer items-center gap-2">
            <input
              v-model="bindForm.auto_pause_unavailable"
              type="checkbox"
              class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            />
            <span>{{ t('admin.upstreamHall.autoPauseCheck') }}</span>
          </label>
        </div>
      </div>

      <template #footer>
        <div class="flex items-center justify-end gap-2">
          <button type="button" class="btn btn-secondary text-sm" @click="bindModal.show = false">
            {{ t('common.cancel', '取消') }}
          </button>
          <button
            type="button"
            class="btn btn-primary text-sm"
            :disabled="submittingBind || !canSubmitBind"
            @click="handleSubmitBind"
          >
            {{
              submittingBind
                ? t('admin.upstreamHall.submittingBind')
                : t('admin.upstreamHall.submitBind')
            }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <HallDetectionModal
      :show="detectionModal.show"
      :title="detectionModal.title"
      :detection="detectionModal.detection"
      :upstream-group-id="detectionModal.upstreamGroupId"
      @close="detectionModal.show = false"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import HallDetectionModal from '@/components/channels/HallDetectionModal.vue'
import HallFilterToolbar from '@/components/channels/HallFilterToolbar.vue'
import HallProviderCard from '@/components/channels/HallProviderCard.vue'
import Icon from '@/components/icons/Icon.vue'
import { adminAPI } from '@/api/admin'
import { resolveHallArtifactUrl, type HallDetectionDetail } from '@/api/hallDetections'
import type {
  HallTimeRange,
  UpstreamHallBindingView,
  UpstreamHallCatalogItem,
  UpstreamHallSettings
} from '@/api/admin/upstreamHall'
import {
  createDefaultHallFilterState,
  filterAndSortHallItems,
  type HallFilterState
} from '@/utils/hallFilterSort'
import type { AccountListItem, AdminGroup, Proxy } from '@/types'
import { useAppStore } from '@/stores/app'

const { t } = useI18n()
const appStore = useAppStore()

const activeTab = ref<'catalog' | 'bindings'>('catalog')
const viewMode = ref<'cards' | 'table'>('cards')
const configExpanded = ref(false)
const savingSettings = ref(false)
const loadingCatalog = ref(false)
const syncing = ref(false)
const submittingBind = ref(false)

const settings = ref<UpstreamHallSettings>({
  base_url: 'https://aihub.top',
  hall_api_key_configured: false,
  hall_api_key_masked: '',
  auto_sync_enabled: true,
  interval_minutes: 3,
  default_profit_margin: 0.03,
  auto_pause_unavailable: true
})

const settingsForm = reactive({
  base_url: 'https://aihub.top',
  hall_api_key: '',
  proxy_id: 0,
  auto_sync_enabled: true,
  interval_minutes: 3,
  default_profit_margin: 0.03,
  auto_pause_unavailable: true
})

const catalogItems = ref<UpstreamHallCatalogItem[]>([])
const bindings = ref<UpstreamHallBindingView[]>([])
const localAccounts = ref<AccountListItem[]>([])
const localGroups = ref<AdminGroup[]>([])
const localProxies = ref<Proxy[]>([])

const timeRange = ref<HallTimeRange>('1h')
const filterState = ref<HallFilterState>(createDefaultHallFilterState())
const adminFilters = reactive({
  availability: 'available' as 'available' | 'all',
  boundState: 'all' as 'all' | 'bound' | 'unbound'
})

const currentPage = ref(1)
const pageSize = ref(20)

watch(
  () => [adminFilters.availability, adminFilters.boundState, pageSize.value],
  () => {
    currentPage.value = 1
  }
)

const platformOptions = computed(() => {
  const set = new Set<string>()
  for (const item of catalogItems.value) {
    if (item.platform) set.add(item.platform)
  }
  return Array.from(set).sort()
})

const availableModels = computed(() => {
  const set = new Set<string>()
  for (const item of catalogItems.value) {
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
  for (const item of catalogItems.value) {
    for (const tool of item.metrics?.passed_tools || []) {
      if (tool) set.add(tool)
    }
  }
  return Array.from(set).sort()
})

function isItemServiceable(item: UpstreamHallCatalogItem): boolean {
  return item.available || Boolean(item.availability_unknown && item.visible_in_hall)
}

const filteredCatalog = computed(() => {
  const preFiltered = catalogItems.value.filter((item) => {
    if (adminFilters.availability === 'available' && !isItemServiceable(item)) return false
    const isBound = Boolean(item.local_bindings && item.local_bindings.length > 0)
    if (adminFilters.boundState === 'bound' && !isBound) return false
    if (adminFilters.boundState === 'unbound' && isBound) return false
    return true
  })

  return filterAndSortHallItems(preFiltered, filterState.value, (item) => ({
    id: item.group_id,
    name: item.code,
    description: item.public_detail || '',
    platform: item.platform,
    rateMultiplier: item.rate_multiplier,
    available: isItemServiceable(item),
    models: item.models || [],
    detection: item.detection,
    metrics: item.metrics
  }))
})

const totalPages = computed(() => Math.max(1, Math.ceil(filteredCatalog.value.length / pageSize.value)))
const pagedCatalog = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return filteredCatalog.value.slice(start, start + pageSize.value)
})

async function handleTimeRangeChange(rng: HallTimeRange) {
  if (timeRange.value === rng) return
  timeRange.value = rng
  currentPage.value = 1
  await loadAll(false)
}

const bindModal = reactive<{
  show: boolean
  upstreamGroupId: number
  item: UpstreamHallCatalogItem | null
}>({
  show: false,
  upstreamGroupId: 0,
  item: null
})

const detectionModal = reactive<{
  show: boolean
  title: string
  upstreamGroupId: number
  detection: HallDetectionDetail | null
}>({
  show: false,
  title: '',
  upstreamGroupId: 0,
  detection: null
})

function itemPreviewUrl(det?: HallDetectionDetail | null): string {
  return resolveHallArtifactUrl(det?.image?.preview_url || det?.image?.url)
}

function cardBoundLabel(item: UpstreamHallCatalogItem): string {
  const b = item.local_bindings?.[0]
  if (!b) return ''
  return t('admin.upstreamHall.boundBadge', {
    group: b.local_group_name || `#${b.local_group_id}`,
    sale: formatRate(b.local_group_rate_multiplier || b.last_sale_rate)
  })
}

function cardSecondaryRate(item: UpstreamHallCatalogItem): string {
  const b = item.local_bindings?.[0]
  if (b) {
    return `售价 ${formatRate(b.local_group_rate_multiplier || b.last_sale_rate)}x`
  }
  return `${t('admin.upstreamHall.estSaleLabel', {
    margin: formatRate(settings.value.default_profit_margin)
  })}: ${formatRate(item.rate_multiplier + settings.value.default_profit_margin)}x`
}

function openDetectionFromCatalog(item: UpstreamHallCatalogItem) {
  detectionModal.title = `${item.code} (#${item.group_id})`
  detectionModal.upstreamGroupId = item.group_id
  detectionModal.detection = item.detection || null
  detectionModal.show = true
}

function openDetectionFromBinding(b: UpstreamHallBindingView) {
  const live = catalogItems.value.find((it) => it.group_id === b.upstream_group_id)
  detectionModal.title = `${b.local_group_name || b.upstream_code} (#${b.upstream_group_id})`
  detectionModal.upstreamGroupId = b.upstream_group_id
  detectionModal.detection = live?.detection || b.detection || null
  detectionModal.show = true
}

const bindForm = reactive({
  accountMode: 'new' as 'new' | 'existing',
  account_id: 0,
  account_name: '',
  api_key: '',
  concurrency: 10,
  proxy_id: 0,
  replace_groups: true,
  groupMode: 'new' as 'new' | 'existing',
  local_group_id: 0,
  group_name: '',
  group_description: '',
  is_exclusive: false,
  profit_margin: 0.03,
  sync_models: true,
  auto_sync_price: true,
  auto_pause_unavailable: true
})

const matchingAccounts = computed(() => {
  const platform = bindModal.item?.platform || ''
  return localAccounts.value.filter((a) => a.type === 'apikey' && a.platform === platform)
})

const matchingGroups = computed(() => {
  const platform = bindModal.item?.platform || ''
  return localGroups.value.filter((g) => g.platform === platform || g.platform === 'composite')
})

const computedSaleRate = computed(() => {
  const cost = bindModal.item?.rate_multiplier ?? 0
  const margin = Number(bindForm.profit_margin) || 0
  return Math.round((cost + margin) * 10000) / 10000
})

const canSubmitBind = computed(() => {
  if (!bindModal.item || computedSaleRate.value <= 0) return false
  if (Number(bindForm.profit_margin) < 0) return false
  if (bindForm.accountMode === 'new' && !bindForm.api_key.trim()) return false
  if (bindForm.accountMode === 'existing' && bindForm.account_id <= 0) return false
  if (bindForm.groupMode === 'existing' && bindForm.local_group_id <= 0) return false
  return true
})

function formatRate(val: number | undefined | null): string {
  const num = Number(val ?? 0)
  if (!Number.isFinite(num)) return '0'
  return Number(num.toFixed(4)).toString()
}

function formatPercent(val: number): string {
  if (!Number.isFinite(val)) return '—'
  const normalized = val <= 1 ? val * 100 : val
  return `${normalized.toFixed(1)}%`
}

function formatTime(iso?: string): string {
  if (!iso) return ''
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

function extractErrMessage(err: unknown): string {
  const anyErr = err as { response?: { data?: { message?: string; error?: string } }; message?: string }
  return (
    anyErr?.response?.data?.message ||
    anyErr?.response?.data?.error ||
    anyErr?.message ||
    'Request failed'
  )
}

function applySettingsToForm(s: UpstreamHallSettings) {
  settings.value = s
  settingsForm.base_url = s.base_url || 'https://aihub.top'
  settingsForm.hall_api_key = ''
  settingsForm.proxy_id = s.proxy_id || 0
  settingsForm.auto_sync_enabled = s.auto_sync_enabled
  settingsForm.interval_minutes = s.interval_minutes
  settingsForm.default_profit_margin = s.default_profit_margin
  settingsForm.auto_pause_unavailable = s.auto_pause_unavailable
}

async function loadLocalResources() {
  const [accRes, grpRes, pxRes] = await Promise.all([
    adminAPI.accounts.list(1, 500, { type: 'apikey' }).catch(() => ({ items: [] as AccountListItem[] })),
    adminAPI.groups.list(1, 500).catch(() => ({ items: [] as AdminGroup[] })),
    adminAPI.proxies.getAll().catch(() => [] as Proxy[])
  ])
  localAccounts.value = accRes.items || []
  localGroups.value = grpRes.items || []
  localProxies.value = pxRes || []
}

async function loadAll(forceRefreshCatalog = false) {
  try {
    const s = await adminAPI.upstreamHall.getSettings()
    applySettingsToForm(s)
    if (!s.hall_api_key_configured) {
      configExpanded.value = true
      bindings.value = await adminAPI.upstreamHall.listBindings().catch(() => [])
      return
    }
    loadingCatalog.value = true
    const [cat, boundList] = await Promise.all([
      adminAPI.upstreamHall.getCatalog(forceRefreshCatalog, timeRange.value),
      adminAPI.upstreamHall.listBindings(),
      loadLocalResources()
    ])
    catalogItems.value = cat.items || []
    bindings.value = boundList || []
  } catch (err) {
    appStore.showError(extractErrMessage(err))
  } finally {
    loadingCatalog.value = false
  }
}

async function handleSaveSettings() {
  savingSettings.value = true
  try {
    const saved = await adminAPI.upstreamHall.updateSettings({
      base_url: settingsForm.base_url,
      hall_api_key: settingsForm.hall_api_key || undefined,
      proxy_id: settingsForm.proxy_id > 0 ? settingsForm.proxy_id : null,
      auto_sync_enabled: settingsForm.auto_sync_enabled,
      interval_minutes: Number(settingsForm.interval_minutes) || 3,
      default_profit_margin: Number(settingsForm.default_profit_margin) || 0,
      auto_pause_unavailable: settingsForm.auto_pause_unavailable
    })
    applySettingsToForm(saved)
    configExpanded.value = false
    appStore.showSuccess(t('admin.upstreamHall.settingsSaved'))
    await loadAll(true)
  } catch (err) {
    appStore.showError(extractErrMessage(err))
  } finally {
    savingSettings.value = false
  }
}

async function handleSyncNow() {
  syncing.value = true
  try {
    const res = await adminAPI.upstreamHall.syncNow()
    appStore.showSuccess(
      t('admin.upstreamHall.syncSuccess', {
        total: res.total_bound,
        accounts: res.updated_accounts,
        groups: res.updated_groups,
        paused: res.paused_accounts,
        resumed: res.resumed_accounts
      })
    )
    await loadAll(false)
  } catch (err) {
    appStore.showError(extractErrMessage(err))
  } finally {
    syncing.value = false
  }
}

async function openBindModalFromCatalog(item: UpstreamHallCatalogItem) {
  await loadLocalResources()
  bindModal.upstreamGroupId = item.group_id
  bindModal.item = item

  const existingBind = item.local_bindings?.[0]
  const sameCodeAcc = localAccounts.value.find(
    (a) =>
      a.type === 'apikey' &&
      a.platform === item.platform &&
      a.name.trim().toLowerCase() === item.code.trim().toLowerCase()
  )
  const sameCodeGrp = localGroups.value.find(
    (g) =>
      (g.platform === item.platform || g.platform === 'composite') &&
      g.name.trim().toLowerCase() === item.code.trim().toLowerCase()
  )

  bindForm.api_key = ''
  bindForm.concurrency = 10
  bindForm.proxy_id = settings.value.proxy_id || 0
  bindForm.replace_groups = true
  bindForm.is_exclusive = false

  if (existingBind) {
    bindForm.accountMode = 'existing'
    bindForm.account_id = existingBind.account_id
    bindForm.account_name = existingBind.account_name
    bindForm.groupMode = 'existing'
    bindForm.local_group_id = existingBind.local_group_id
    bindForm.group_name = existingBind.local_group_name || item.code
    bindForm.group_description = item.public_detail || ''
    bindForm.profit_margin = existingBind.profit_margin
    bindForm.sync_models = existingBind.sync_models
    bindForm.auto_sync_price = existingBind.auto_sync_price
    bindForm.auto_pause_unavailable = existingBind.auto_pause_unavailable
  } else {
    if (sameCodeAcc) {
      bindForm.accountMode = 'existing'
      bindForm.account_id = sameCodeAcc.id
      bindForm.account_name = sameCodeAcc.name
    } else {
      bindForm.accountMode = 'new'
      bindForm.account_id = matchingAccounts.value[0]?.id || 0
      bindForm.account_name = item.code
    }

    if (sameCodeGrp) {
      bindForm.groupMode = 'existing'
      bindForm.local_group_id = sameCodeGrp.id
    } else {
      bindForm.groupMode = 'new'
      bindForm.local_group_id = matchingGroups.value[0]?.id || 0
    }
    bindForm.group_name = item.code
    bindForm.group_description = item.public_detail || ''
    bindForm.profit_margin = settings.value.default_profit_margin
    bindForm.sync_models = Boolean(item.models && item.models.length > 0)
    bindForm.auto_sync_price = true
    bindForm.auto_pause_unavailable = settings.value.auto_pause_unavailable
  }

  bindModal.show = true
}

watch(
  () => bindForm.accountMode,
  (mode) => {
    if (mode === 'existing' && bindForm.account_id <= 0 && matchingAccounts.value.length > 0) {
      bindForm.account_id = matchingAccounts.value[0].id
    }
  }
)

watch(
  () => bindForm.groupMode,
  (mode) => {
    if (mode === 'existing' && bindForm.local_group_id <= 0 && matchingGroups.value.length > 0) {
      bindForm.local_group_id = matchingGroups.value[0].id
    }
  }
)

async function openBindModalFromBinding(b: UpstreamHallBindingView) {
  let item = catalogItems.value.find((it) => it.group_id === b.upstream_group_id) || null
  if (!item) {
    item = {
      group_id: b.upstream_group_id,
      code: b.upstream_code || `#${b.upstream_group_id}`,
      public_detail: '',
      platform: b.upstream_platform || b.account_platform,
      subscription_type: 'standard',
      rate_multiplier: b.last_upstream_rate || b.account_rate_multiplier,
      available: b.last_available,
      visible_in_hall: true,
      models: [],
      avg_ttft_ms: 0,
      output_tps: 0,
      probe_success_rate_6h: 0,
      cache_hit_rate: 0,
      local_bindings: [b]
    }
  }
  await openBindModalFromCatalog(item)
}

async function handleSubmitBind() {
  if (!bindModal.item || !canSubmitBind.value) return
  submittingBind.value = true
  try {
    const view = await adminAPI.upstreamHall.upsertBinding({
      upstream_group_id: bindModal.item.group_id,
      account_id: bindForm.accountMode === 'existing' ? bindForm.account_id : 0,
      account_name: bindForm.accountMode === 'new' ? bindForm.account_name : undefined,
      api_key: bindForm.api_key.trim() || undefined,
      concurrency: bindForm.accountMode === 'new' ? bindForm.concurrency : undefined,
      proxy_id:
        bindForm.accountMode === 'new' && bindForm.proxy_id > 0 ? bindForm.proxy_id : undefined,
      replace_groups: bindForm.accountMode === 'existing' ? bindForm.replace_groups : true,
      local_group_id: bindForm.groupMode === 'existing' ? bindForm.local_group_id : 0,
      group_name: bindForm.groupMode === 'new' ? bindForm.group_name : undefined,
      group_description: bindForm.groupMode === 'new' ? bindForm.group_description : undefined,
      is_exclusive: bindForm.groupMode === 'new' ? bindForm.is_exclusive : undefined,
      profit_margin: Number(bindForm.profit_margin) || 0,
      sync_models: bindForm.sync_models,
      auto_sync_price: bindForm.auto_sync_price,
      auto_pause_unavailable: bindForm.auto_pause_unavailable
    })
    bindModal.show = false
    appStore.showSuccess(
      t('admin.upstreamHall.bindSuccess', {
        group: view.local_group_name || `#${view.local_group_id}`,
        sale: formatRate(view.local_group_rate_multiplier || view.last_sale_rate),
        cost: formatRate(view.account_rate_multiplier),
        margin: formatRate(view.profit_margin)
      })
    )
    await loadAll(false)
  } catch (err) {
    appStore.showError(extractErrMessage(err))
  } finally {
    submittingBind.value = false
  }
}

async function handleUnbind(b: UpstreamHallBindingView) {
  if (!window.confirm(t('admin.upstreamHall.unbindConfirm', { name: b.account_name }))) {
    return
  }
  try {
    await adminAPI.upstreamHall.removeBinding(b.account_id)
    appStore.showSuccess(t('admin.upstreamHall.unbindSuccess'))
    await loadAll(false)
  } catch (err) {
    appStore.showError(extractErrMessage(err))
  }
}

onMounted(() => {
  void loadAll(false)
})
</script>
