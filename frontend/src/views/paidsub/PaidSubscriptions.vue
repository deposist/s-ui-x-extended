<template>
  <page-header v-if="nexus" :title="$t('pages.paidSub')" />
  <v-card flat>
    <v-card-title class="d-flex align-center">
      <template v-if="!nexus">
        <v-icon class="mr-2">mdi-cash-multiple</v-icon>
        {{ $t('pages.paidSub') }}
      </template>
      <v-chip :class="nexus ? '' : 'ml-3'" color="warning" size="small" variant="flat">{{ $t('paidSub.experimental') }}</v-chip>
      <v-spacer />
      <v-btn color="primary" :loading="loading" variant="tonal" @click="reloadAll">
        <v-icon start>lucide:rotate-cw</v-icon>{{ $t('actions.refresh') }}
      </v-btn>
    </v-card-title>

    <v-alert
      v-if="!secretboxKeySet"
      type="warning"
      variant="tonal"
      class="mx-4 mb-2"
      density="comfortable"
    >
      {{ $t('paidSub.secretboxWarning') }}
    </v-alert>

    <v-tabs v-model="tab" color="primary" class="px-2" show-arrows>
      <v-tab value="bindings">{{ $t('paidSub.tabs.bindings') }}</v-tab>
      <v-tab value="autoreg">{{ $t('paidSub.tabs.autoreg') }}</v-tab>
      <v-tab value="tariffs">{{ $t('paidSub.tabs.tariffs') }}</v-tab>
      <v-tab value="payments">{{ $t('paidSub.tabs.payments') }}</v-tab>
      <v-tab value="messages">{{ $t('paidSub.tabs.messages') }}</v-tab>
      <v-tab value="orders">{{ $t('paidSub.tabs.orders') }}</v-tab>
      <v-tab value="bot">{{ $t('paidSub.tabs.bot') }}</v-tab>
    </v-tabs>

    <v-alert v-if="Object.keys(settingErrors).length" type="warning" variant="tonal" class="mx-4">
      {{ $t('setting.fixErrors') }}
      <v-btn v-for="section in invalidSections" :key="section" variant="text" @click="tab = section">
        {{ $t('paidSub.tabs.' + section) }}
      </v-btn>
    </v-alert>
    <v-window v-model="tab" class="pa-4" :inert="loading">
      <!-- BINDINGS -->
      <v-window-item value="bindings">
        <div class="d-flex align-center mb-2">
          <div class="text-caption text-medium-emphasis">
            {{ $t('paidSub.bindings.hint') }}
          </div>
          <v-spacer />
          <v-btn color="primary" :disabled="bindings.length === 0" @click="openAddBinding()">
            <v-icon start>lucide:plus</v-icon>{{ $t('paidSub.bindings.add') }}
          </v-btn>
        </div>
        <v-alert v-if="!bindingsLoading && bindings.length === 0" type="info" variant="tonal" density="comfortable">
          {{ $t('paidSub.bindings.empty') }}
        </v-alert>
        <nexus-data-table
          v-else-if="nexus"
          :columns="bindingColumns"
          :items="bindings"
          :loading="bindingsLoading"
          :row-key="(item) => item.clientId"
        >
          <template #col.name="{ item }">
            <span class="paidsub-nexus__name">{{ item.name }}</span>
          </template>
          <template #col.enable="{ item }">
            <status-badge :label="item.enable ? $t('paidSub.active') : $t('paidSub.disabled')" :tone="item.enable ? 'success' : 'error'" />
          </template>
          <template #col.tgUserId="{ item }">
            <span v-if="item.tgUserId">{{ item.tgUserId }}</span>
            <span v-else class="text-disabled">—</span>
          </template>
          <template #col.desc="{ item }">
            <span v-if="item.desc">{{ item.desc }}</span>
            <span v-else class="text-disabled">—</span>
          </template>
          <template #col.expiry="{ item }">
            <template v-if="item.expiry > 0">
              {{ new Date(item.expiry * 1000).toLocaleString() }}
              (<v-chip size="x-small" label :color="item.expiry <= Date.now() / 1000 ? 'error' : ''">{{ HumanReadable.remainedDays(item.expiry) }}</v-chip>)
            </template>
            <v-chip v-else size="small" color="success" label>{{ HumanReadable.remainedDays(item.expiry) }}</v-chip>
          </template>
          <template #actions="{ item }">
            <row-actions :actions="bindingActions(item)" @action="(key) => handleBindingAction(key, item)" />
          </template>
          <template #empty>
            <empty-state icon="lucide:link" :title="$t('paidSub.bindings.none')" />
          </template>
        </nexus-data-table>
        <v-data-table v-else :headers="bindingHeaders" :items="bindings" :loading="bindingsLoading" density="comfortable">
          <template #item.enable="{ item }">
            <v-chip :color="item.enable ? 'success' : 'error'" size="small" variant="flat">
              {{ item.enable ? $t('paidSub.active') : $t('paidSub.disabled') }}
            </v-chip>
          </template>
          <template #item.tgUserId="{ item }">
            <span v-if="item.tgUserId">{{ item.tgUserId }}</span>
            <span v-else class="text-disabled">—</span>
          </template>
          <template #item.desc="{ item }">
            <span v-if="item.desc">{{ item.desc }}</span>
            <span v-else class="text-disabled">—</span>
          </template>
          <template #item.expiry="{ item }">
            <template v-if="item.expiry > 0">
              {{ new Date(item.expiry * 1000).toLocaleString() }}
              (<v-chip size="x-small" label :color="item.expiry <= Date.now() / 1000 ? 'error' : ''">{{ HumanReadable.remainedDays(item.expiry) }}</v-chip>)
            </template>
            <v-chip v-else size="small" color="success" label>{{ HumanReadable.remainedDays(item.expiry) }}</v-chip>
          </template>
          <template #item.actions="{ item }">
            <v-btn size="small" variant="text" icon="mdi-pencil" @click="openBinding(item)" />
            <v-btn v-if="item.tgUserId" size="small" variant="text" icon="mdi-link-off" color="error" @click="openUnbindConfirm(item)" />
          </template>
        </v-data-table>
      </v-window-item>

      <!-- AUTO-REGISTRATION -->
      <v-window-item value="autoreg">
        <v-row>
          <v-col cols="12" md="6">
            <v-switch v-model="autoRegister" data-setting="paidSubAutoRegister" color="primary" :label="$t('paidSub.autoreg.enable')" :hint="$t('paidSub.hint.autoRegister')" persistent-hint />
          </v-col>
          <v-col cols="12" md="6">
            <v-select
              v-model="autoInbounds" data-setting="paidSubAutoInbounds"
              :items="inboundOptions"
              item-title="title"
              item-value="value"
              :label="$t('paidSub.autoreg.inbounds')"
              multiple
              chips :hint="$t('paidSub.hint.autoInbounds')" persistent-hint />
          </v-col>
          <v-col cols="12" md="4">
            <v-text-field v-model="settings.paidSubTrialDays" data-setting="paidSubTrialDays" type="number" :min="settingLimits.paidSubTrialDays[0]" :max="settingLimits.paidSubTrialDays[1]" :error-messages="settingErrors.paidSubTrialDays" :label="$t('paidSub.autoreg.trialDays')" :hint="$t('paidSub.hint.trialDays')" persistent-hint />
          </v-col>
          <v-col cols="12" md="4">
            <v-text-field v-model="settings.paidSubTrialVolumeGB" data-setting="paidSubTrialVolumeGB" type="number" :min="settingLimits.paidSubTrialVolumeGB[0]" :max="settingLimits.paidSubTrialVolumeGB[1]" :error-messages="settingErrors.paidSubTrialVolumeGB" :label="$t('paidSub.autoreg.trialVolume')" :hint="$t('paidSub.hint.trialVolume')" persistent-hint />
          </v-col>
          <v-col cols="12" md="4">
            <v-text-field v-model="settings.paidSubMaxClients" data-setting="paidSubMaxClients" type="number" :min="settingLimits.paidSubMaxClients[0]" :max="settingLimits.paidSubMaxClients[1]" :error-messages="settingErrors.paidSubMaxClients" :label="$t('paidSub.autoreg.maxClients')" :hint="$t('paidSub.hint.maxClients')" persistent-hint />
          </v-col>
          <v-col cols="12" md="4">
            <v-text-field v-model="settings.paidSubStartRateLimitPerMin" data-setting="paidSubStartRateLimitPerMin" type="number" :min="settingLimits.paidSubStartRateLimitPerMin[0]" :max="settingLimits.paidSubStartRateLimitPerMin[1]" :error-messages="settingErrors.paidSubStartRateLimitPerMin" :label="$t('paidSub.autoreg.rateLimit')" :hint="$t('paidSub.hint.rateLimit')" persistent-hint />
          </v-col>
        </v-row>
        <v-divider class="my-4" />
        <v-btn color="primary" :loading="loading" :disabled="!canSaveSettings" @click="saveSettings">{{ $t('actions.save') }}</v-btn>
      </v-window-item>

      <!-- TARIFFS -->
      <v-window-item value="tariffs">
        <div class="d-flex mb-2">
          <v-spacer />
          <v-btn color="primary" @click="openTariff()"><v-icon start>lucide:plus</v-icon>{{ $t('paidSub.tariffs.add') }}</v-btn>
        </div>
        <nexus-data-table
          v-if="nexus"
          :columns="tariffColumns"
          :items="tariffs"
          :loading="tariffsLoading"
          :row-key="(item) => item.id"
        >
          <template #col.name="{ item }">
            <span class="paidsub-nexus__name">{{ item.name }}</span>
          </template>
          <template #col.price="{ item }">{{ (item.price / 100).toFixed(2) }} {{ item.currency }}</template>
          <template #col.starsAmount="{ item }">{{ item.starsAmount || '—' }}</template>
          <template #col.addTrafficBytes="{ item }">{{ item.addTrafficBytes ? (item.addTrafficBytes / (1024*1024*1024)).toFixed(2) + ' GB' : '∞' }}</template>
          <template #col.enabled="{ item }">
            <status-badge :label="item.enabled ? $t('nexus.on') : $t('nexus.off')" :tone="item.enabled ? 'success' : 'info'" />
          </template>
          <template #actions="{ item }">
            <row-actions :actions="tariffActions()" @action="(key) => handleTariffAction(key, item)" />
          </template>
          <template #empty>
            <empty-state icon="lucide:tag" :title="$t('paidSub.tariffs.none')" />
          </template>
        </nexus-data-table>
        <v-data-table v-else :headers="tariffHeaders" :items="tariffs" :loading="tariffsLoading" density="comfortable">
          <template #item.price="{ item }">{{ (item.price / 100).toFixed(2) }} {{ item.currency }}</template>
          <template #item.starsAmount="{ item }">{{ item.starsAmount || '—' }}</template>
          <template #item.addTrafficBytes="{ item }">{{ item.addTrafficBytes ? (item.addTrafficBytes / (1024*1024*1024)).toFixed(2) + ' GB' : '∞' }}</template>
          <template #item.enabled="{ item }">
            <v-chip :color="item.enabled ? 'success' : 'grey'" size="small" variant="flat">{{ item.enabled ? $t('nexus.on') : $t('nexus.off') }}</v-chip>
          </template>
          <template #item.actions="{ item }">
            <v-btn size="small" variant="text" icon="mdi-pencil" @click="openTariff(item)" />
            <v-btn size="small" variant="text" icon="mdi-delete" color="error" @click="openDeleteTariffConfirm(item)" />
          </template>
        </v-data-table>
      </v-window-item>

      <!-- PAYMENTS -->
      <v-window-item value="payments">
        <v-row>
          <v-col cols="12" md="4">
            <v-select v-model="settings.paidSubCurrency" data-setting="paidSubCurrency" :items="currencies" :label="$t('paidSub.payments.currency')" :hint="$t('paidSub.hint.currency')" persistent-hint />
          </v-col>
          <v-col cols="12" md="4">
            <v-text-field v-model="settings.paidSubOrderTTLMinutes" data-setting="paidSubOrderTTLMinutes" type="number" :min="settingLimits.paidSubOrderTTLMinutes[0]" :max="settingLimits.paidSubOrderTTLMinutes[1]" :error-messages="settingErrors.paidSubOrderTTLMinutes" :label="$t('paidSub.payments.orderTtl')" :hint="$t('paidSub.hint.orderTtl')" persistent-hint />
          </v-col>
          <v-col cols="12" md="4">
            <v-switch v-model="refundRevoke" data-setting="paidSubRefundRevoke" color="warning" :label="$t('paidSub.payments.refundRevoke')" :hint="$t('paidSub.payments.refundRevokeHint')" persistent-hint />
          </v-col>
        </v-row>
        <v-divider class="my-2" />
        <v-switch v-model="starsEnabled" data-setting="paidSubStarsEnabled" color="primary" :label="$t('paidSub.payments.stars')" :hint="$t('paidSub.hint.stars')" persistent-hint />
        <v-divider class="my-2" />
        <v-switch v-model="yooEnabled" data-setting="paidSubYooKassaEnabled" color="primary" :label="$t('paidSub.payments.yookassa')" :hint="$t('paidSub.hint.provider')" persistent-hint />
        <SettingsSecretField
          v-model="settings.paidSubYooKassaToken" data-setting="paidSubYooKassaToken"
          :has-secret="settings.paidSubYooKassaTokenHasSecret"
          :label="$t('paidSub.payments.yookassaToken')" :hint="$t('paidSub.hint.providerToken')" persistent-hint />
        <v-divider class="my-2" />
        <v-switch v-model="stripeEnabled" data-setting="paidSubStripeEnabled" color="primary" :label="$t('paidSub.payments.stripe')" :hint="$t('paidSub.hint.provider')" persistent-hint />
        <SettingsSecretField
          v-model="settings.paidSubStripeToken" data-setting="paidSubStripeToken"
          :has-secret="settings.paidSubStripeTokenHasSecret"
          :label="$t('paidSub.payments.stripeToken')" :hint="$t('paidSub.hint.providerToken')" persistent-hint />
        <v-divider class="my-2" />
        <v-switch v-model="paymasterEnabled" data-setting="paidSubPayMasterEnabled" color="primary" :label="$t('paidSub.payments.paymaster')" :hint="$t('paidSub.hint.provider')" persistent-hint />
        <SettingsSecretField
          v-model="settings.paidSubPayMasterToken" data-setting="paidSubPayMasterToken"
          :has-secret="settings.paidSubPayMasterTokenHasSecret"
          :label="$t('paidSub.payments.paymasterToken')" :hint="$t('paidSub.hint.providerToken')" persistent-hint />
        <v-divider class="my-2" />
        <v-switch v-model="cryptoEnabled" data-setting="paidSubCryptoBotEnabled" color="primary" :label="$t('paidSub.payments.crypto')" :hint="$t('paidSub.hint.crypto')" persistent-hint />
        <SettingsSecretField
          v-model="settings.paidSubCryptoBotToken" data-setting="paidSubCryptoBotToken"
          :has-secret="settings.paidSubCryptoBotTokenHasSecret"
          :label="$t('paidSub.payments.cryptoToken')" :hint="$t('paidSub.hint.cryptoToken')" persistent-hint />
        <v-divider class="my-2" />
        <v-switch v-model="externalEnabled" data-setting="paidSubExternalEnabled" color="primary" :label="$t('paidSub.payments.external')" :hint="$t('paidSub.hint.external')" persistent-hint />
        <v-text-field
          v-model="settings.paidSubExternalUrlTemplate" data-setting="paidSubExternalUrlTemplate"
          :label="$t('paidSub.payments.externalTemplate')" :hint="$t('paidSub.hint.externalTemplate')" persistent-hint />
        <v-btn class="mt-2" color="primary" :loading="loading" :disabled="!canSaveSettings" @click="saveSettings">{{ $t('actions.save') }}</v-btn>
      </v-window-item>

      <!-- MESSAGES -->
      <v-window-item value="messages">
        <div class="text-subtitle-2 mb-1">{{ $t('paidSub.messages.greetingTitle') }}</div>
        <div class="text-caption text-medium-emphasis mb-2">
          {{ $t('paidSub.messages.greetingHint') }}
        </div>
        <v-textarea v-model="settings.paidSubGreeting" data-setting="paidSubGreeting" :label="$t('paidSub.messages.greetingLabel')" rows="3" auto-grow counter="4096" />
        <v-btn color="primary" :loading="loading" :disabled="!canSaveSettings" @click="saveSettings">{{ $t('actions.save') }}</v-btn>

        <v-divider class="my-4" />

        <div class="text-subtitle-2 mb-1">{{ $t('paidSub.messages.broadcastTitle') }}</div>
        <div class="text-caption text-medium-emphasis mb-2">
          {{ $t('paidSub.messages.broadcastHint', { count: recipientCount }) }}
        </div>
        <v-textarea v-model="broadcastText" :label="$t('paidSub.messages.broadcastLabel')" rows="4" auto-grow counter="4096" />
        <v-btn color="primary" :loading="broadcastLoading" :disabled="!broadcastText.trim() || recipientCount === 0" @click="broadcastDialog = true">
          <v-icon start>lucide:megaphone</v-icon>{{ $t('paidSub.messages.sendAll') }}
        </v-btn>
        <v-alert v-if="broadcastResult" type="info" variant="tonal" class="mt-3" density="comfortable">
          {{ $t('paidSub.messages.result', { sent: broadcastResult.sent, failed: broadcastResult.failed }) }}
        </v-alert>
      </v-window-item>

      <!-- ORDERS -->
      <v-window-item value="orders">
        <nexus-data-table
          v-if="nexus"
          :columns="orderColumns"
          :items="orders"
          :loading="ordersLoading"
          :row-key="(item) => item.id"
        >
          <template #col.clientName="{ item }">
            <span v-if="item.clientName">{{ item.clientName }}</span>
            <span v-else class="text-disabled">—</span>
          </template>
          <template #col.telegramUserId="{ item }">
            <span v-if="item.telegramUserId">{{ item.telegramUserId }}</span>
            <span v-else class="text-disabled">—</span>
          </template>
          <template #col.clientDesc="{ item }">
            <span v-if="item.clientDesc">{{ item.clientDesc }}</span>
            <span v-else class="text-disabled">—</span>
          </template>
          <template #col.amount="{ item }">{{ formatMoney(item.amount, item.currency) }}</template>
          <template #col.status="{ item }">
            <status-badge :label="item.status" :tone="orderStatusTone(item.status)" />
          </template>
          <template #col.createdAt="{ item }">{{ item.createdAt ? new Date(item.createdAt * 1000).toLocaleString() : '' }}</template>
          <template #actions="{ item }">
            <row-actions :actions="orderActions(item)" @action="(key) => handleOrderAction(key, item)" />
          </template>
          <template #empty>
            <!-- No action button here: orders are created by paying customers,
                 not by the admin, so there is nothing for them to click. -->
            <empty-state
              :description="$t('emptyState.ordersHint')"
              icon="lucide:receipt"
              :title="$t('emptyState.orders')"
            />
          </template>
        </nexus-data-table>
        <v-data-table v-else :headers="orderHeaders" :items="orders" :loading="ordersLoading" density="comfortable">
          <template #item.clientName="{ item }">
            <span v-if="item.clientName">{{ item.clientName }}</span>
            <span v-else class="text-disabled">—</span>
          </template>
          <template #item.telegramUserId="{ item }">
            <span v-if="item.telegramUserId">{{ item.telegramUserId }}</span>
            <span v-else class="text-disabled">—</span>
          </template>
          <template #item.clientDesc="{ item }">
            <span v-if="item.clientDesc">{{ item.clientDesc }}</span>
            <span v-else class="text-disabled">—</span>
          </template>
          <template #item.amount="{ item }">{{ formatMoney(item.amount, item.currency) }}</template>
          <template #item.status="{ item }">
            <v-chip :color="orderStatusColor(item.status)" size="small" variant="flat">{{ item.status }}</v-chip>
          </template>
          <template #item.createdAt="{ item }">{{ item.createdAt ? new Date(item.createdAt * 1000).toLocaleString() : '' }}</template>
          <template #item.actions="{ item }">
            <v-btn v-if="item.status === 'paid'" size="small" variant="text" color="warning" @click="openRefund(item)">{{ $t('paidSub.orders.refund') }}</v-btn>
          </template>
        </v-data-table>
      </v-window-item>

      <!-- BOT -->
      <v-window-item value="bot">
        <v-row>
          <v-col cols="12" md="6">
            <v-switch v-model="enabled" data-setting="paidSubEnabled" color="primary" :label="$t('paidSub.bot.enable')" :hint="$t('paidSub.hint.bot')" persistent-hint />
          </v-col>
          <v-col cols="12" md="6">
            <v-text-field v-model="settings.paidSubBotPollSeconds" data-setting="paidSubBotPollSeconds" type="number" :min="settingLimits.paidSubBotPollSeconds[0]" :max="settingLimits.paidSubBotPollSeconds[1]" :error-messages="settingErrors.paidSubBotPollSeconds" :label="$t('paidSub.bot.pollTimeout')" :hint="$t('paidSub.hint.poll')" persistent-hint />
          </v-col>
          <v-col cols="12">
            <SettingsSecretField
              v-model="settings.paidSubBotToken" data-setting="paidSubBotToken"
              :has-secret="settings.paidSubBotTokenHasSecret"
              :label="$t('paidSub.bot.token')" :hint="$t('paidSub.hint.botToken')" persistent-hint />
          </v-col>
        </v-row>

        <v-divider class="my-3" />
        <div class="text-subtitle-2 mb-1">{{ $t('paidSub.bot.transportTitle') }}</div>
        <div class="text-caption text-medium-emphasis mb-2">
          {{ $t('paidSub.bot.transportHint') }}
        </div>
        <v-row>
          <v-col cols="12" md="4">
            <v-select
              v-model="settings.paidSubTransportMode" data-setting="paidSubTransportMode"
              :items="transportModes"
              item-title="title"
              item-value="value"
              :label="$t('paidSub.bot.transport')" :hint="$t('paidSub.hint.transport')" persistent-hint />
          </v-col>
          <v-col v-if="settings.paidSubTransportMode === 'outbound'" cols="12" md="8">
            <v-select
              v-model="settings.paidSubOutboundTag" data-setting="paidSubOutboundTag"
              :items="outboundOptions"
              item-title="title"
              item-value="value"
              :label="$t('paidSub.bot.outbound')"
              :hint="outboundOptions.length === 0 ? $t('paidSub.bot.noOutbounds') : $t('paidSub.hint.outbound')"
              persistent-hint
            />
          </v-col>
          <template v-else>
            <v-col cols="12" md="8">
              <SettingsSecretField
                v-model="settings.paidSubProxyURL" data-setting="paidSubProxyURL"
                :has-secret="settings.paidSubProxyURLHasSecret"
                :label="$t('paidSub.bot.proxyUrl')" :hint="$t('paidSub.hint.proxyUrl')" persistent-hint />
            </v-col>
            <v-col cols="12" md="6">
              <SettingsSecretField
                v-model="settings.paidSubProxyUsername" data-setting="paidSubProxyUsername"
                :has-secret="settings.paidSubProxyUsernameHasSecret"
                :label="$t('paidSub.bot.proxyUser')" :hint="$t('paidSub.hint.proxyUsername')" persistent-hint />
            </v-col>
            <v-col cols="12" md="6">
              <SettingsSecretField
                v-model="settings.paidSubProxyPassword" data-setting="paidSubProxyPassword"
                :has-secret="settings.paidSubProxyPasswordHasSecret"
                :label="$t('paidSub.bot.proxyPass')" :hint="$t('paidSub.hint.proxyPassword')" persistent-hint />
            </v-col>
          </template>
        </v-row>

        <v-btn color="primary" :loading="loading" :disabled="!canSaveSettings" @click="saveSettings">{{ $t('actions.save') }}</v-btn>
      </v-window-item>
    </v-window>
  </v-card>

  <!-- Binding dialog -->
  <v-dialog v-model="bindingDialog" max-width="420">
    <v-card>
      <v-card-title>{{ bindingEdit.isNew ? $t('paidSub.bindingDialog.addTitle') : $t('paidSub.bindingDialog.editTitle', { name: bindingEdit.name }) }}</v-card-title>
      <v-card-text>
        <v-select
          v-if="bindingEdit.isNew"
          v-model="bindingEdit.clientId"
          :items="clientOptions"
          item-title="title"
          item-value="value"
          :label="$t('paidSub.bindingDialog.client')"
          :hint="$t('paidSub.hint.bindingClient')" persistent-hint
        />
        <v-text-field v-model="bindingEdit.tgUserId" type="number" :label="$t('paidSub.bindingDialog.tgId')" :hint="$t('paidSub.hint.bindingId')" persistent-hint autofocus />
      </v-card-text>
      <v-card-actions>
        <v-spacer />
        <v-btn variant="text" @click="bindingDialog = false">{{ $t('actions.cancel') }}</v-btn>
        <v-btn color="primary" @click="saveBinding">{{ $t('actions.set') }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>

  <!-- Tariff dialog -->
  <v-dialog v-model="tariffDialog" max-width="560">
    <v-card>
      <v-card-title>{{ tariffEdit.id ? $t('paidSub.tariffs.edit') : $t('paidSub.tariffs.new') }}</v-card-title>
      <v-card-text>
        <v-text-field v-model="tariffEdit.name" :label="$t('paidSub.cols.name')" :hint="$t('paidSub.hint.tariffName')" persistent-hint />
        <v-text-field v-model="tariffEdit.description" :label="$t('paidSub.cols.description')" :hint="$t('paidSub.hint.tariffDescription')" persistent-hint />
        <v-row>
          <v-col cols="12" sm="6"><v-text-field v-model.number="tariffEdit.priceMajor" type="number" :label="$t('paidSub.tariffs.priceMajor')" :hint="$t('paidSub.hint.tariffPriceMajor')" persistent-hint /></v-col>
          <v-col cols="12" sm="6"><v-select v-model="tariffEdit.currency" :items="currencies" :label="$t('paidSub.tariffs.currency')" :hint="$t('paidSub.hint.tariffCurrency')" persistent-hint /></v-col>
          <v-col cols="12" sm="6"><v-text-field v-model.number="tariffEdit.starsAmount" type="number" :label="$t('paidSub.tariffs.starsAmount')" :hint="$t('paidSub.hint.tariffStarsAmount')" persistent-hint /></v-col>
          <v-col cols="12" sm="6"><v-text-field v-model.number="tariffEdit.addDays" type="number" :label="$t('paidSub.tariffs.addDays')" :hint="$t('paidSub.hint.tariffAddDays')" persistent-hint /></v-col>
          <v-col cols="12" sm="6"><v-text-field v-model.number="tariffEdit.addTrafficGB" type="number" :label="$t('paidSub.tariffs.addTrafficGB')" :hint="$t('paidSub.hint.tariffAddTrafficGB')" persistent-hint /></v-col>
          <v-col cols="12" sm="6"><v-text-field v-model.number="tariffEdit.maxAwgDevices" type="number" min="0" max="100" :label="$t('paidSub.tariffs.maxAwgDevices')" :hint="$t('paidSub.hint.tariffMaxAwgDevices')" persistent-hint /></v-col>
          <v-col cols="12" sm="6"><v-text-field v-model.number="tariffEdit.sort" type="number" :label="$t('paidSub.tariffs.sort')" :hint="$t('paidSub.hint.tariffSort')" persistent-hint /></v-col>
        </v-row>
        <v-switch v-model="tariffEdit.enabled" color="primary" :label="$t('paidSub.tariffs.enabledField')" :hint="$t('paidSub.hint.tariffEnabled')" persistent-hint />
      </v-card-text>
      <v-card-actions>
        <v-spacer />
        <v-btn variant="text" @click="tariffDialog = false">{{ $t('actions.cancel') }}</v-btn>
        <v-btn color="primary" @click="saveTariff">{{ $t('actions.set') }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>

  <!-- Delete tariff confirm dialog -->
  <v-dialog v-model="deleteTariffDialog" max-width="440">
    <v-card>
      <v-card-title>{{ $t('actions.del') }} {{ deleteTariffEdit.name }}</v-card-title>
      <v-card-text>{{ $t('confirm') }}</v-card-text>
      <v-card-actions>
        <v-spacer />
        <v-btn variant="text" @click="deleteTariffDialog = false">{{ $t('actions.cancel') }}</v-btn>
        <v-btn color="error" :loading="deleteTariffBusy" @click="deleteTariff">{{ $t('actions.del') }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>

  <!-- Broadcast confirm dialog -->
  <v-dialog v-model="broadcastDialog" max-width="460">
    <v-card>
      <v-card-title>{{ $t('paidSub.messages.confirmTitle') }}</v-card-title>
      <v-card-text>{{ $t('paidSub.messages.confirmText', { count: recipientCount }) }}</v-card-text>
      <v-card-actions>
        <v-spacer />
        <v-btn variant="text" @click="broadcastDialog = false">{{ $t('actions.cancel') }}</v-btn>
        <v-btn color="primary" @click="sendBroadcast">{{ $t('paidSub.messages.send') }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>

  <!-- Refund confirm dialog -->
  <v-dialog v-model="refundDialog" max-width="480">
    <v-card>
      <v-card-title>{{ $t('paidSub.refund.title', { id: refundEdit.id }) }}</v-card-title>
      <v-card-text>
        <div class="mb-2">{{ refundEdit.provider }} · {{ formatMoney(refundEdit.amount, refundEdit.currency) }}</div>
        <v-alert :type="refundEdit.provider === 'stars' ? 'info' : 'warning'" variant="tonal" density="comfortable" class="mb-3">
          {{ refundEdit.provider === 'stars' ? $t('paidSub.refund.starsNote') : $t('paidSub.refund.manualNote') }}
        </v-alert>
        <v-switch
          v-model="refundEdit.revoke"
          color="primary"
          :hint="$t('paidSub.hint.refundOrder')" persistent-hint
          :label="$t('paidSub.refund.revoke')"
        />
      </v-card-text>
      <v-card-actions>
        <v-spacer />
        <v-btn variant="text" @click="refundDialog = false">{{ $t('actions.cancel') }}</v-btn>
        <v-btn color="warning" :loading="refundBusy" @click="doRefund">{{ $t('paidSub.orders.refund') }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>

  <!-- Unbind confirm dialog -->
  <v-dialog v-model="unbindDialog" max-width="440">
    <v-card>
      <v-card-title>{{ $t('paidSub.unbind.title', { name: unbindEdit.name }) }}</v-card-title>
      <v-card-text>
        {{ $t('paidSub.unbind.text', { clientId: unbindEdit.clientId, tgUserId: unbindEdit.tgUserId }) }}
      </v-card-text>
      <v-card-actions>
        <v-spacer />
        <v-btn variant="text" @click="unbindDialog = false">{{ $t('actions.cancel') }}</v-btn>
        <v-btn color="error" :loading="unbindBusy" @click="doUnbind">{{ $t('paidSub.unbind.confirm') }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { focusSetting } from '../settingsGuide'
import HttpUtils from '@/plugins/httputil'
import { HumanReadable } from '@/plugins/utils'
import SettingsSecretField from '@/components/SettingsSecretField.vue'
import { integerInRange, settingsPatch } from '../settingsForm'
import { paidDefaults as defaults } from './paidSettings'
import { normalizeSecretFields } from '@/components/settingsSecretField'
import { push } from 'notivue'
import { i18n } from '@/locales'
import type { Column } from '@/components/nexus/data/dataTableColumns'
import NexusDataTable from '@/components/nexus/data/NexusDataTable.vue'
import RowActions from '@/components/nexus/data/RowActions.vue'
import type { RowAction } from '@/components/nexus/data/rowActions'
import EmptyState from '@/components/nexus/primitives/EmptyState.vue'
import PageHeader from '@/components/nexus/primitives/PageHeader.vue'
import StatusBadge from '@/components/nexus/primitives/StatusBadge.vue'
import { useUiMode } from '@/uiMode/useUiMode'
import { inboundAssignable } from '@/types/capabilities'

const { mode } = useUiMode()
const nexus = computed(() => mode.value === 'nexus')

// Nexus column labels are i18n keys (resolved via $t in NexusTableHeader); the
// classic v-data-table headers below render titles directly, so they use
// i18n.global.t. EN + RU translated; other locales fall back to EN.
const bindingColumns: Column<any>[] = [
  { key: 'name', labelKey: 'paidSub.cols.client', sortable: true },
  { key: 'clientId', labelKey: 'paidSub.cols.clientId', sortable: true },
  { key: 'desc', labelKey: 'paidSub.cols.description' },
  { key: 'tgUserId', labelKey: 'paidSub.cols.telegramId' },
  { key: 'expiry', labelKey: 'paidSub.cols.expiry', sortable: true },
  { key: 'enable', labelKey: 'paidSub.cols.status' },
]
const tariffColumns: Column<any>[] = [
  { key: 'name', labelKey: 'paidSub.cols.name', sortable: true },
  { key: 'price', labelKey: 'paidSub.cols.price' },
  { key: 'starsAmount', labelKey: 'paidSub.cols.stars' },
  { key: 'addDays', labelKey: 'paidSub.cols.addDays' },
  { key: 'addTrafficBytes', labelKey: 'paidSub.cols.addTraffic' },
  { key: 'maxAwgDevices', labelKey: 'paidSub.cols.maxAwgDevices' },
  { key: 'enabled', labelKey: 'paidSub.cols.enabled' },
]
const orderColumns: Column<any>[] = [
  { key: 'id', labelKey: 'paidSub.cols.id', sortable: true },
  { key: 'clientName', labelKey: 'paidSub.cols.clientName' },
  { key: 'telegramUserId', labelKey: 'paidSub.cols.telegramId' },
  { key: 'clientDesc', labelKey: 'paidSub.cols.description' },
  { key: 'provider', labelKey: 'paidSub.cols.provider' },
  { key: 'amount', labelKey: 'paidSub.cols.amount' },
  { key: 'status', labelKey: 'paidSub.cols.status', sortable: true },
  { key: 'createdAt', labelKey: 'paidSub.cols.created', sortable: true },
]

const bindingActions = (item: any): RowAction[] => [
  { key: 'edit', labelKey: 'actions.edit', icon: 'lucide:pencil', inline: true },
  { key: 'unbind', labelKey: 'paidSub.unbind.confirm', icon: 'lucide:unlink', tone: 'error', inline: true, hidden: !item.tgUserId },
]
const tariffActions = (): RowAction[] => [
  { key: 'edit', labelKey: 'actions.edit', icon: 'lucide:pencil', inline: true },
  { key: 'del', labelKey: 'actions.del', icon: 'lucide:trash-2', tone: 'error', inline: true },
]
const orderActions = (item: any): RowAction[] => [
  { key: 'refund', labelKey: 'paidSub.orders.refund', icon: 'lucide:rotate-ccw', inline: true, hidden: item.status !== 'paid' },
]

const handleBindingAction = (key: string, item: any) => {
  if (key === 'edit') openBinding(item)
  else if (key === 'unbind') openUnbindConfirm(item)
}
const handleTariffAction = (key: string, item: any) => {
  if (key === 'edit') openTariff(item)
  else if (key === 'del') openDeleteTariffConfirm(item)
}
const handleOrderAction = (key: string, item: any) => {
  if (key === 'refund') openRefund(item)
}
const orderStatusTone = (status: string): 'info' | 'success' | 'warning' | 'error' =>
  status === 'paid' ? 'success' : status === 'pending' ? 'warning' : status === 'failed' ? 'error' : 'info'

type SMap = Record<string, string>

// The shared axios instance defaults POST bodies to x-www-form-urlencoded; the
// paidsub endpoints parse JSON, so these POSTs must opt into a JSON body.
const jsonPost = { headers: { 'Content-Type': 'application/json' } }

const route = useRoute()
const initialTab = String(route.query.tab ?? '')
const tab = ref(['autoreg', 'payments', 'messages', 'bot', 'orders', 'tariffs'].includes(initialTab) ? initialTab : 'bindings')
const loading = ref(false)
const settings = ref<SMap>({ ...defaults })
const secretboxKeySet = ref(true)
const savedSettings = ref<SMap | null>(null)
const settingsChanges = computed(() => settingsPatch(settings.value, savedSettings.value))
const settingLimits: Record<string, [number, number]> = {
  paidSubTrialDays: [0, 3650], paidSubTrialVolumeGB: [0, 1048576], paidSubMaxClients: [0, 10000000],
  paidSubStartRateLimitPerMin: [0, 1000], paidSubOrderTTLMinutes: [1, 1440], paidSubBotPollSeconds: [1, 50],
}
const settingErrors = computed(() => {
  const errors: SMap = {}
  for (const [key, value] of Object.entries(settingsChanges.value)) {
    if (!settingLimits[key]) continue
    const [min, max] = settingLimits[key]
    if (!integerInRange(value, min, max)) errors[key] = i18n.global.t('setting.integerRange', { min, max })
  }
  return errors
})
const invalidSections = computed(() => new Set(Object.keys(settingErrors.value).map(key => {
  if (key === 'paidSubBotPollSeconds') return 'bot'
  if (key === 'paidSubOrderTTLMinutes') return 'payments'
  return 'autoreg'
})))
const canSaveSettings = computed(() => Object.keys(settingsChanges.value).length > 0 && !Object.keys(settingErrors.value).length)


const pickSettings = (all: SMap): SMap => {
  const out: SMap = {}
  for (const k of Object.keys(defaults)) {
    if (all[k] !== undefined) out[k] = String(all[k])
    else out[k] = defaults[k]
  }
  // Warn about unknown keys from the backend so schema drift is visible.
  const known = new Set(Object.keys(defaults))
  const unknown = Object.keys(all).filter(k => k.startsWith('paidSub') && !known.has(k))
  if (unknown.length > 0) {
    console.warn('[paidsub] unknown settings keys from backend, ignored:', unknown.join(', '))
  }
  return out
}

const boolSetting = (key: string) => computed({
  get: () => settings.value[key] === 'true',
  set: (v: boolean) => { settings.value[key] = v ? 'true' : 'false' },
})
const enabled = boolSetting('paidSubEnabled')
const autoRegister = boolSetting('paidSubAutoRegister')
const starsEnabled = boolSetting('paidSubStarsEnabled')
const yooEnabled = boolSetting('paidSubYooKassaEnabled')
const stripeEnabled = boolSetting('paidSubStripeEnabled')
const paymasterEnabled = boolSetting('paidSubPayMasterEnabled')
const cryptoEnabled = boolSetting('paidSubCryptoBotEnabled')
const externalEnabled = boolSetting('paidSubExternalEnabled')
const refundRevoke = boolSetting('paidSubRefundRevoke')

const autoInbounds = computed<number[]>({
  get: () => {
    try { return JSON.parse(settings.value.paidSubAutoInbounds || '[]') } catch { return [] }
  },
  set: (v: number[]) => { settings.value.paidSubAutoInbounds = JSON.stringify(v) },
})

const loadSettings = async () => {
  const msg = await HttpUtils.get('api/settings')
  if (msg.success) {
    setSettings(msg.obj)
  } else {
    push.error({ title: i18n.global.t('failed'), message: i18n.global.t('setting.loadFailed') })
  }
}

const loadStatus = async () => {
  const msg = await HttpUtils.get('api/paidsub/status')
  if (msg.success) secretboxKeySet.value = !!msg.obj?.secretboxKeySet
  else push.error({ title: i18n.global.t('failed'), message: i18n.global.t('pages.paidSub') + ': status' })
}

const setSettings = (data: SMap) => {
  settings.value = pickSettings(normalizeSecretFields({ ...defaults, ...data }) as SMap)
  savedSettings.value = { ...settings.value }
}

const saveSettings = async () => {
  if (!canSaveSettings.value || loading.value) return
  loading.value = true
  try {
    const msg = await HttpUtils.post('api/save', { object: 'settings', action: 'set', data: JSON.stringify(settingsChanges.value) })
    if (msg.success) {
      setSettings(msg.obj.settings)
      push.success({ title: i18n.global.t('success'), message: i18n.global.t('setting.saved'), duration: 4000 })
    }
  } finally {
    loading.value = false
  }
}

// ---- inbounds for the auto-reg selector ----
const inboundOptions = ref<{ title: string; value: number }[]>([])
const loadInbounds = async () => {
  const msg = await HttpUtils.get('api/inbounds')
  // api/inbounds returns { obj: { inbounds: [...] } } (LoadPartialData envelope).
  const list = msg?.obj?.inbounds
  if (msg.success && Array.isArray(list)) {
    // Only client-assignable inbounds make sense as auto-register targets
    // (direct/tun/bond/tproxy etc. cannot deliver anything to a client).
    inboundOptions.value = list
      .filter((i: any) => inboundAssignable.includes(i.type))
      .map((i: any) => ({ title: `${i.tag} (${i.type})`, value: i.id }))
  }
}

// ---- transport (proxy / outbound) ----
// Common payment currencies accepted by the backend/payment providers. XTR = Telegram Stars.
const currencies = ['RUB', 'USD', 'EUR', 'GBP', 'UAH', 'KZT', 'BYN', 'XTR']
const isAllowedCurrency = (currency: string) => currencies.includes(String(currency || '').toUpperCase())
const normalizeCurrency = (currency: string, fallback = 'RUB') => {
  const normalized = String(currency || '').toUpperCase()
  return isAllowedCurrency(normalized) ? normalized : fallback
}
const transportModes = computed(() => [
  { title: i18n.global.t('paidSub.transportModes.proxy'), value: 'proxy' },
  { title: i18n.global.t('paidSub.transportModes.outbound'), value: 'outbound' },
])
const outboundOptions = ref<{ title: string; value: string }[]>([])
const loadOutbounds = async () => {
  const msg = await HttpUtils.get('api/outbounds')
  const list = msg?.obj?.outbounds
  if (msg.success && Array.isArray(list)) {
    outboundOptions.value = list.map((o: any) => ({ title: `${o.tag} (${o.type})`, value: o.tag }))
  }
}

// ---- bindings ----
const bindings = ref<any[]>([])
const bindingsLoading = ref(false)
const bindingHeaders = [
  { title: i18n.global.t('paidSub.cols.client'), key: 'name' },
  { title: i18n.global.t('paidSub.cols.clientId'), key: 'clientId' },
  { title: i18n.global.t('paidSub.cols.description'), key: 'desc' },
  { title: i18n.global.t('paidSub.cols.telegramId'), key: 'tgUserId' },
  { title: i18n.global.t('paidSub.cols.expiry'), key: 'expiry' },
  { title: i18n.global.t('paidSub.cols.status'), key: 'enable' },
  { title: '', key: 'actions', sortable: false, align: 'end' as const },
]
const bindingDialog = ref(false)
const bindingEdit = ref<{ clientId: number; name: string; tgUserId: number | string; isNew: boolean }>({ clientId: 0, name: '', tgUserId: 0, isNew: false })

// Clients available for the "Add binding" selector (all clients from the
// bindings list, which already enumerates every client in the panel).
const clientOptions = computed(() => bindings.value.map((b: any) => ({
  title: b.tgUserId ? `${b.name} (bound: ${b.tgUserId})` : b.name,
  value: b.clientId,
})))

const loadBindings = async () => {
  bindingsLoading.value = true
  const msg = await HttpUtils.get('api/paidsub/bindings')
  if (msg.success) bindings.value = msg.obj ?? []
  bindingsLoading.value = false
}
const openBinding = (item: any) => {
  bindingEdit.value = { clientId: item.clientId, name: item.name, tgUserId: item.tgUserId || '', isNew: false }
  bindingDialog.value = true
}
const openAddBinding = () => {
  bindingEdit.value = { clientId: bindings.value[0]?.clientId ?? 0, name: '', tgUserId: '', isNew: true }
  bindingDialog.value = true
}
const saveBinding = async () => {
  if (!bindingEdit.value.clientId) return
  const rawTgUserId = String(bindingEdit.value.tgUserId ?? '').trim()
  const tgUserId = Number(rawTgUserId)
  if (rawTgUserId === '' || !Number.isSafeInteger(tgUserId) || tgUserId <= 0) {
    push.error({ title: i18n.global.t('failed'), message: i18n.global.t('paidSub.bindingDialog.invalidTgId') })
    return
  }
  const msg = await HttpUtils.post('api/paidsub/bindings', { clientId: bindingEdit.value.clientId, tgUserId }, jsonPost)
  if (msg.success) { bindingDialog.value = false; await loadBindings() }
}
const unbindDialog = ref(false)
const unbindBusy = ref(false)
const unbindEdit = ref<{ clientId: number; name: string; tgUserId: number | string }>({ clientId: 0, name: '', tgUserId: 0 })
const openUnbindConfirm = (item: any) => {
  unbindEdit.value = { clientId: item.clientId, name: item.name, tgUserId: item.tgUserId }
  unbindDialog.value = true
}
const doUnbind = async () => {
  unbindBusy.value = true
  const msg = await HttpUtils.post('api/paidsub/bindings', { clientId: unbindEdit.value.clientId, tgUserId: 0 }, jsonPost)
  unbindBusy.value = false
  if (msg.success) { unbindDialog.value = false; await loadBindings() }
}

// ---- messages: greeting + broadcast ----
const isActiveBroadcastRecipient = (binding: any, now = Date.now() / 1000) => {
  const tgUserId = Number(binding?.tgUserId)
  const expiry = Number(binding?.expiry || 0)
  return binding?.enable === true && Number.isFinite(tgUserId) && tgUserId > 0 && (expiry === 0 || expiry > now)
}
const recipientCount = computed(() => {
  const now = Date.now() / 1000
  return bindings.value.filter((b: any) => isActiveBroadcastRecipient(b, now)).length
})
const broadcastText = ref('')
const broadcastLoading = ref(false)
const broadcastDialog = ref(false)
const broadcastResult = ref<{ sent: number; failed: number } | null>(null)
const sendBroadcast = async () => {
  broadcastDialog.value = false
  broadcastLoading.value = true
  broadcastResult.value = null
  const msg = await HttpUtils.post('api/paidsub/broadcast', { text: broadcastText.value }, jsonPost)
  if (msg.success) {
    broadcastResult.value = { sent: Number(msg.obj?.sent ?? 0), failed: Number(msg.obj?.failed ?? 0) }
    broadcastText.value = ''
  }
  broadcastLoading.value = false
}

// ---- tariffs ----
const tariffs = ref<any[]>([])
const tariffsLoading = ref(false)
const tariffHeaders = [
  { title: i18n.global.t('paidSub.cols.name'), key: 'name' },
  { title: i18n.global.t('paidSub.cols.price'), key: 'price' },
  { title: i18n.global.t('paidSub.cols.stars'), key: 'starsAmount' },
  { title: i18n.global.t('paidSub.cols.addDays'), key: 'addDays' },
  { title: i18n.global.t('paidSub.cols.addTraffic'), key: 'addTrafficBytes' },
  { title: i18n.global.t('paidSub.cols.enabled'), key: 'enabled' },
  { title: '', key: 'actions', sortable: false, align: 'end' as const },
]
const tariffDialog = ref(false)
const blankTariff = () => ({ id: 0, name: '', description: '', priceMajor: 0, currency: normalizeCurrency(settings.value.paidSubCurrency), starsAmount: 0, addDays: 30, addTrafficGB: 0, maxAwgDevices: 0, sort: 0, enabled: true })
const tariffEdit = ref<any>(blankTariff())

const loadTariffs = async () => {
  tariffsLoading.value = true
  const msg = await HttpUtils.get('api/paidsub/tariffs')
  if (msg.success) tariffs.value = msg.obj ?? []
  tariffsLoading.value = false
}
const openTariff = (item?: any) => {
  if (item) {
    tariffEdit.value = {
      id: item.id, name: item.name, description: item.description,
      priceMajor: (item.price || 0) / 100, currency: normalizeCurrency(item.currency),
      starsAmount: item.starsAmount || 0, addDays: item.addDays || 0,
      maxAwgDevices: item.maxAwgDevices || 0,
      addTrafficGB: (item.addTrafficBytes || 0) / (1024 * 1024 * 1024),
      sort: item.sort || 0, enabled: !!item.enabled,
    }
  } else {
    tariffEdit.value = blankTariff()
  }
  tariffDialog.value = true
}
const saveTariff = async () => {
  const e = tariffEdit.value
  const currency = normalizeCurrency(e.currency)
  tariffEdit.value.currency = currency
  // Clamp every numeric to >= 0 so a typo / negative spinner value never reaches
  // the backend (which now also rejects negatives — defense in depth).
  const data: any = {
    name: e.name, description: e.description,
    price: Math.max(0, Math.round(Number(e.priceMajor) * 100) || 0),
    currency,
    starsAmount: Math.max(0, Math.round(Number(e.starsAmount) || 0)),
    addDays: Math.max(0, Math.round(Number(e.addDays) || 0)),
    addTrafficBytes: Math.max(0, Math.round((Number(e.addTrafficGB) || 0) * 1024 * 1024 * 1024)),
    maxAwgDevices: Math.min(100, Math.max(0, Math.round(Number(e.maxAwgDevices) || 0))),
    sort: Math.max(0, Math.round(Number(e.sort) || 0)),
    enabled: !!e.enabled,
  }
  const action = e.id ? 'edit' : 'new'
  if (e.id) data.id = e.id
  const msg = await HttpUtils.post('api/paidsub/tariffs', { action, data }, jsonPost)
  if (msg.success) { tariffDialog.value = false; await loadTariffs() }
}
const deleteTariffDialog = ref(false)
const deleteTariffBusy = ref(false)
const deleteTariffEdit = ref<{ id: number; name: string }>({ id: 0, name: '' })
const openDeleteTariffConfirm = (item: any) => {
  deleteTariffEdit.value = { id: Number(item.id), name: item.name || String(item.id) }
  deleteTariffDialog.value = true
}
const deleteTariff = async () => {
  if (!deleteTariffEdit.value.id) return
  deleteTariffBusy.value = true
  const msg = await HttpUtils.post('api/paidsub/tariffs', { action: 'del', data: deleteTariffEdit.value.id }, jsonPost)
  deleteTariffBusy.value = false
  if (msg.success) {
    deleteTariffDialog.value = false
    await loadTariffs()
  }
}

// ---- orders ----
const orders = ref<any[]>([])
const ordersLoading = ref(false)
const orderHeaders = [
  { title: i18n.global.t('paidSub.cols.id'), key: 'id' },
  { title: i18n.global.t('paidSub.cols.clientName'), key: 'clientName' },
  { title: i18n.global.t('paidSub.cols.telegramId'), key: 'telegramUserId' },
  { title: i18n.global.t('paidSub.cols.description'), key: 'clientDesc' },
  { title: i18n.global.t('paidSub.cols.provider'), key: 'provider' },
  { title: i18n.global.t('paidSub.cols.amount'), key: 'amount' },
  { title: i18n.global.t('paidSub.cols.status'), key: 'status' },
  { title: i18n.global.t('paidSub.cols.created'), key: 'createdAt' },
  { title: '', key: 'actions', sortable: false },
]
const loadOrders = async () => {
  ordersLoading.value = true
  const msg = await HttpUtils.get('api/paidsub/orders')
  if (msg.success) orders.value = msg.obj ?? []
  ordersLoading.value = false
}
const orderStatusColor = (s: string) =>
  ({ paid: 'success', pending: 'warning', failed: 'error', expired: 'grey', canceled: 'grey', refunded: 'info' } as any)[s] || 'grey'

// ---- refund (admin-initiated) ----
const refundDialog = ref(false)
const refundBusy = ref(false)
const refundEdit = ref<{ id: number; provider: string; amount: number; currency: string; revoke: boolean }>({
  id: 0, provider: '', amount: 0, currency: '', revoke: true,
})
const openRefund = (item: any) => {
  refundEdit.value = { id: item.id, provider: item.provider, amount: item.amount, currency: item.currency, revoke: true }
  refundDialog.value = true
}
const doRefund = async () => {
  refundBusy.value = true
  const msg = await HttpUtils.post('api/paidsub/refund', { orderId: refundEdit.value.id, revoke: refundEdit.value.revoke }, jsonPost)
  refundBusy.value = false
  if (msg.success) {
    refundDialog.value = false
    push.success({ title: i18n.global.t('success'), message: i18n.global.t('paidSub.payments.refunded'), duration: 4000 })
    await loadOrders()
  }
}
// Telegram Stars (XTR) are whole units; fiat amounts are stored in minor units.
const formatMoney = (amount: number, currency: string) =>
  currency === 'XTR' ? `${Number(amount)} ${currency}` : `${(Number(amount) / 100).toFixed(2)} ${currency}`

const reloadAll = async () => {
  loading.value = true
  await Promise.all([loadSettings(), loadStatus(), loadInbounds(), loadOutbounds(), loadBindings(), loadTariffs(), loadOrders()])
  loading.value = false
}

onMounted(async () => {
  await reloadAll()
  const key = route.query.setting
  if (typeof key === 'string' && Object.hasOwn(defaults, key)) void focusSetting(key)
})
</script>

<style scoped>
:deep(.v-messages__message) {
  white-space: normal;
  overflow-wrap: anywhere;
  line-height: 1.45;
}
:deep(.v-switch .v-label) {
  white-space: normal;
}

.paidsub-nexus__name {
  color: var(--nexus-text-primary);
  font-weight: 600;
}
</style>
