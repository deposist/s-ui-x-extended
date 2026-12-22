<template>
  <page-header v-if="nexus" :title="$t('pages.settings')" />
  <v-card :loading="loading" :flat="nexus" :class="{ 'settings-nexus-card': nexus }" class="settings-panel">
    <div class="settings-navigation">
      <v-select
        v-model="tab" class="settings-section-picker" variant="outlined" density="compact"
        :label="$t('setting.section')" :items="sectionItems" hide-details
      />
      <v-tabs v-model="tab" class="settings-tabs" color="primary" align-tabs="center" show-arrows>
        <v-tab v-for="section in sectionItems" :key="section.value" :value="section.value"
          :class="{ 'text-error': invalidTabs.has(section.value) }">
          {{ section.title }}
        </v-tab>
      </v-tabs>
      <SettingsGuide :dirty="hasUnsavedChanges || basicsHasUnsavedChanges" @select="openSetting" />
    </div>
  <v-card-text>
    <v-row
      v-if="tab !== 't5' && tab !== 't7'"
      align="center"
      class="settings-actions"
      :class="{ 'settings-actions--nexus': nexus }"
      justify="center"
    >
      <!-- Save is the primary action: it must outrank "Restart app" visually.
           Previously Save was a muted tonal button next to an outlined warning
           button, which made restarting look like the main thing to do. -->
      <v-col cols="auto" v-if="tab !== 't6'">
        <v-btn
          color="primary"
          variant="flat"
          prepend-icon="lucide:save"
          @click="save"
          :loading="loading"
          :disabled="!hasUnsavedChanges || invalidTabs.size > 0"
        >
          {{ $t('actions.save') }}
        </v-btn>
      </v-col>
      <v-col cols="auto" v-else>
        <v-btn
          color="primary"
          variant="flat"
          prepend-icon="lucide:save"
          @click="saveBasicsConfig"
          :loading="loading"
          :disabled="!coreReady || !basicsHasUnsavedChanges"
        >
          {{ $t('actions.save') }}
        </v-btn>
      </v-col>
      <v-col cols="auto">
        <v-btn variant="text" color="warning" @click="restartApp" :loading="loading"
          :disabled="hasUnsavedChanges || basicsHasUnsavedChanges || loadFailed"
          :aria-label="$t('actions.restartApp')">
          <span class="d-none d-sm-inline">{{ $t('actions.restartApp') }}</span>
          <span class="d-sm-none">{{ $t('setting.restartShort') }}</span>
        </v-btn>
      </v-col>
      <!-- Tells the user *why* Save is enabled and that leaving now loses work. -->
      <v-col cols="auto" v-if="(tab !== 't6' ? hasUnsavedChanges : basicsHasUnsavedChanges)" class="settings-dirty-col">
        <span class="settings-dirty">
          <v-icon icon="lucide:alert-circle" size="14" />
          {{ $t('form.unsavedChanges') }}
        </span>
      </v-col>
    </v-row>
    <v-alert v-if="tab === 't6' && !coreReady && !loading" type="error" variant="tonal" class="my-3">
      {{ $t('setting.coreNotLoaded') }}
      <v-btn variant="text" @click="Data().loadData()">{{ $t('setting.retry') }}</v-btn>
    </v-alert>
    <v-alert v-if="loadFailed" type="error" variant="tonal" class="my-3">
      {{ $t('setting.loadFailed') }}
      <v-btn variant="text" @click="loadData">{{ $t('setting.retry') }}</v-btn>
    </v-alert>
    <v-alert v-if="invalidTabs.size && !invalidTabs.has(tab) && tab !== 't6'" type="warning" variant="tonal" class="my-3">
      {{ $t('setting.fixErrors') }}
      <v-btn v-for="invalid in invalidTabs" :key="invalid" variant="text" @click="tab = invalid">
        {{ sectionItems.find(item => item.value === invalid)?.title }}
      </v-btn>
    </v-alert>
    <v-window v-model="tab" :disabled="loading" :touch="false" :inert="windowDisabled">
      <v-window-item value="t1">
        <v-row class="settings-grid" v-if="nexus">
          <v-col cols="12" md="6">
            <v-card variant="outlined" class="settings-section-card">
              <v-card-title class="settings-section-title">{{ $t('setting.interface') }}</v-card-title>
              <v-card-text class="pa-4 pt-2">
                <v-row>
                  <v-col cols="12" sm="6">
                    <v-text-field v-model="settings.webListen" data-setting="webListen" :label="$t('setting.addr')" placeholder="0.0.0.0" persistent-placeholder :error-messages="errors.webListen" hide-details="auto">
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.webListen')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-text-field v-model="settings.webPort" data-setting="webPort" min="1" max="65535" :error-messages="errors.webPort" type="number" :label="$t('setting.port')" placeholder="2095" persistent-placeholder hide-details="auto">
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.webPort')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-text-field v-model="settings.webPath" data-setting="webPath" :label="$t('setting.webPath')" placeholder="/app/" persistent-placeholder hide-details>
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.webPath')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-text-field v-model="settings.webDomain" data-setting="webDomain" :label="$t('setting.domain')" placeholder="example.com" persistent-placeholder :error-messages="errors.webDomain" hide-details="auto">
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.webDomain')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12">
                    <v-text-field v-model="settings.webURI" data-setting="webURI" :label="$t('setting.webUri')" placeholder="https://panel.example.com/app/" persistent-placeholder :error-messages="errors.webURI" hide-details="auto">
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.webUri')" /></template>
                    </v-text-field>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>
          </v-col>

          <v-col cols="12" md="6">
            <v-card variant="outlined" class="settings-section-card">
              <v-card-title class="settings-section-title">{{ $t('setting.panelAccess') }}</v-card-title>
              <v-card-text class="pa-4 pt-2">
                <v-row>
                  <!-- Filesystem paths get the full row: at half width both the
                       label and the value ("/etc/s-ui/panel.key") were clipped. -->
                  <v-col cols="12">
                    <v-text-field v-model="settings.webKeyFile" data-setting="webKeyFile" :label="$t('setting.sslKey')" placeholder="/etc/s-ui/panel.key" persistent-placeholder :error-messages="errors.webKeyFile" hide-details="auto">
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.sslKey')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12">
                    <v-text-field v-model="settings.webCertFile" data-setting="webCertFile" :label="$t('setting.sslCert')" placeholder="/etc/s-ui/panel.crt" persistent-placeholder :error-messages="errors.webCertFile" hide-details="auto">
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.sslCert')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-text-field
                      type="number"
                      v-model="settings.sessionMaxAge" data-setting="sessionMaxAge" min="0" max="35791394" :error-messages="errors.sessionMaxAge"
                      :label="$t('setting.sessionAge')"
                      :suffix="$t('setting.unit.minutes')"
                      placeholder="0"
                      persistent-placeholder
                      :hint="$t('setting.unit.sessionZero')"
                      persistent-hint
                      >
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.sessionAge')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-text-field
                      type="number"
                      v-model="settings.trafficAge" data-setting="trafficAge" min="1" max="106751" :error-messages="errors.trafficAge"
                      :label="$t('setting.trafficAge')"
                      :suffix="$t('setting.unit.days')"
                      placeholder="30"
                      persistent-placeholder
                      :hint="$t('setting.unit.trafficMin')"
                      persistent-hint
                      >
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.trafficAge')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12">
                    <v-autocomplete
                      v-model="settings.timeLocation" data-setting="timeLocation"
                      :items="timezones"
                      :label="$t('setting.timeLoc')"
                      placeholder="Europe/Moscow"
                      persistent-placeholder
                      auto-select-first
                      hide-details>
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.timeLoc')" /></template>
                    </v-autocomplete>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>
          </v-col>
        </v-row>

        <!-- Classic Fallback layout: -->
        <v-row v-else>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.webListen" data-setting="webListen" :label="$t('setting.addr')" placeholder="0.0.0.0" persistent-placeholder :error-messages="errors.webListen" hide-details="auto">
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.webListen')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.webPort" data-setting="webPort" min="1" max="65535" :error-messages="errors.webPort" type="number" :label="$t('setting.port')" placeholder="2095" persistent-placeholder hide-details="auto">
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.webPort')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.webPath" data-setting="webPath" :label="$t('setting.webPath')" placeholder="/app/" persistent-placeholder hide-details>
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.webPath')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.webDomain" data-setting="webDomain" :label="$t('setting.domain')" placeholder="example.com" persistent-placeholder :error-messages="errors.webDomain" hide-details="auto">
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.webDomain')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.webKeyFile" data-setting="webKeyFile" :label="$t('setting.sslKey')" placeholder="/etc/s-ui/panel.key" persistent-placeholder :error-messages="errors.webKeyFile" hide-details="auto">
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.sslKey')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.webCertFile" data-setting="webCertFile" :label="$t('setting.sslCert')" placeholder="/etc/s-ui/panel.crt" persistent-placeholder :error-messages="errors.webCertFile" hide-details="auto">
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.sslCert')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.webURI" data-setting="webURI" :label="$t('setting.webUri')" placeholder="https://panel.example.com/app/" persistent-placeholder :error-messages="errors.webURI" hide-details="auto">
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.webUri')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field
              type="number"
              v-model="settings.sessionMaxAge" data-setting="sessionMaxAge" min="0" max="35791394" :error-messages="errors.sessionMaxAge"
              :label="$t('setting.sessionAge')"
              :suffix="$t('date.m')"
              placeholder="0"
              persistent-placeholder
              hide-details="auto"
              >
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.sessionAge')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field
              type="number"
              v-model="settings.trafficAge" data-setting="trafficAge" min="1" max="106751" :error-messages="errors.trafficAge"
              :label="$t('setting.trafficAge')"
              :suffix="$t('date.d')"
              placeholder="30"
              persistent-placeholder
              hide-details="auto"
              >
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.trafficAge')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-autocomplete
              v-model="settings.timeLocation" data-setting="timeLocation"
              :items="timezones"
              :label="$t('setting.timeLoc')"
              placeholder="Europe/Moscow"
              persistent-placeholder
              auto-select-first
              hide-details>
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.timeLoc')" /></template>
            </v-autocomplete>
          </v-col>
        </v-row>
      </v-window-item>

      <v-window-item value="t8">
        <PanelRuntimeSettings :settings="settings" :errors="errors" />
      </v-window-item>

      <v-window-item value="t2">
        <v-row v-if="!nexus">
          <v-col cols="12" sm="6" md="4">
            <div class="d-flex align-center">
              <v-switch color="primary" v-model="subEncode" data-setting="subEncode" :label="$t('setting.subEncode')" hide-details />
              <SettingInfo :text="$t('setting.hint.subEncode')" class="ms-1" />
            </div>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <div class="d-flex align-center">
              <v-switch color="primary" v-model="subShowInfo" data-setting="subShowInfo" :label="$t('setting.subInfo')" hide-details />
              <SettingInfo :text="$t('setting.hint.subInfo')" class="ms-1" />
            </div>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <div class="d-flex align-center">
              <v-switch color="primary" v-model="subSecretRequired" data-setting="subSecretRequired" :label="$t('setting.subSecretRequired')" hide-details />
              <SettingInfo :text="$t('setting.hint.subSecretRequired')" class="ms-1" />
            </div>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <div class="d-flex align-center">
              <v-switch color="primary" v-model="subLinkEnable" data-setting="subLinkEnable" :label="$t('setting.subLinkEnable')" hide-details />
              <SettingInfo :text="$t('setting.hint.subLinkEnable')" class="ms-1" />
            </div>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <div class="d-flex align-center">
              <v-switch color="primary" v-model="subJsonEnable" data-setting="subJsonEnable" :label="$t('setting.subJsonEnable')" hide-details />
              <SettingInfo :text="$t('setting.hint.subJsonEnable')" class="ms-1" />
            </div>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <div class="d-flex align-center">
              <v-switch color="primary" v-model="subClashEnable" data-setting="subClashEnable" :label="$t('setting.subClashEnable')" hide-details />
              <SettingInfo :text="$t('setting.hint.subClashEnable')" class="ms-1" />
            </div>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.subListen" data-setting="subListen" :label="$t('setting.addr')" placeholder="0.0.0.0" persistent-placeholder :error-messages="errors.subListen" hide-details="auto">
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subListen')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field
              type="number"
              v-model="settings.subPort" data-setting="subPort" min="1" max="65535" :error-messages="errors.subPort"
              :label="$t('setting.port')"
              placeholder="2096"
              persistent-placeholder
              hide-details="auto">
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subPort')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.subKeyFile" data-setting="subKeyFile" :label="$t('setting.sslKey')" placeholder="/etc/s-ui/sub.key" persistent-placeholder :error-messages="errors.subKeyFile" hide-details="auto">
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subKeyFile')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.subCertFile" data-setting="subCertFile" :label="$t('setting.sslCert')" placeholder="/etc/s-ui/sub.crt" persistent-placeholder :error-messages="errors.subCertFile" hide-details="auto">
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subCertFile')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.subDomain" data-setting="subDomain" :label="$t('setting.domain')" placeholder="example.com" persistent-placeholder :error-messages="errors.subDomain" hide-details="auto">
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subDomain')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.subPath" data-setting="subPath" :label="$t('setting.path')" placeholder="/sub/" persistent-placeholder hide-details>
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subPath')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field
              type="number"
              v-model="settings.subUpdates" data-setting="subUpdates" min="0" max="2147483647" :error-messages="errors.subUpdates"
              :label="$t('setting.update')"
              :suffix="$t('date.h')"
              placeholder="12"
              persistent-placeholder
              hide-details="auto"
              >
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.update')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.subURI" data-setting="subURI" :label="$t('setting.subUri')" placeholder="https://sub.example.com/sub/" persistent-placeholder :error-messages="errors.subURI" hide-details="auto">
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subUri')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" class="v-card-subtitle">{{ $t('setting.subAdvanced') }}</v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.subTitle" data-setting="subTitle" :label="$t('setting.subTitle')" placeholder="My VPN" persistent-placeholder hide-details>
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subTitle')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.subSupportUrl" data-setting="subSupportUrl" :label="$t('setting.subSupportUrl')" placeholder="https://t.me/yoursupport" persistent-placeholder :error-messages="errors.subSupportUrl" hide-details="auto">
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subSupportUrl')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.subProfileUrl" data-setting="subProfileUrl" :label="$t('setting.subProfileUrl')" placeholder="https://example.com" persistent-placeholder :error-messages="errors.subProfileUrl" hide-details="auto">
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subProfileUrl')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field
              v-model="settings.subRateLimitPerIP" data-setting="subRateLimitPerIP" min="1" max="10000" :error-messages="errors.subRateLimitPerIP"
              type="number"
              :label="$t('setting.subRateLimitPerIP')"
              placeholder="60"
              persistent-placeholder
              hide-details="auto"
            >
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subRateLimitPerIP')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <div class="d-flex align-center">
              <v-switch color="primary" v-model="subNameInRemark" data-setting="subNameInRemark" :label="$t('setting.subNameInRemark')" hide-details />
              <SettingInfo :text="$t('setting.hint.subNameInRemark')" class="ms-1" />
            </div>
          </v-col>
          <v-col cols="12">
            <v-textarea v-model="settings.subAnnounce" data-setting="subAnnounce" :label="$t('setting.subAnnounce')" rows="2" placeholder="Welcome!" persistent-placeholder hide-details>
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subAnnounce')" /></template>
            </v-textarea>
          </v-col>
        </v-row>

        <v-row class="settings-grid" v-else>
          <v-col cols="12" md="6">
            <v-card variant="outlined" class="settings-section-card">
              <v-card-title class="settings-section-title">{{ $t('setting.subFormats') }}</v-card-title>
              <v-card-text class="pa-4 pt-2">
                <v-row>
                  <v-col cols="12" sm="6">
                    <div class="d-flex align-center">
                      <v-switch color="primary" v-model="subEncode" data-setting="subEncode" :label="$t('setting.subEncode')" hide-details />
                      <SettingInfo :text="$t('setting.hint.subEncode')" class="ms-1" />
                    </div>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <div class="d-flex align-center">
                      <v-switch color="primary" v-model="subShowInfo" data-setting="subShowInfo" :label="$t('setting.subInfo')" hide-details />
                      <SettingInfo :text="$t('setting.hint.subInfo')" class="ms-1" />
                    </div>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <div class="d-flex align-center">
                      <v-switch color="primary" v-model="subSecretRequired" data-setting="subSecretRequired" :label="$t('setting.subSecretRequired')" hide-details />
                      <SettingInfo :text="$t('setting.hint.subSecretRequired')" class="ms-1" />
                    </div>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <div class="d-flex align-center">
                      <v-switch color="primary" v-model="subLinkEnable" data-setting="subLinkEnable" :label="$t('setting.subLinkEnable')" hide-details />
                      <SettingInfo :text="$t('setting.hint.subLinkEnable')" class="ms-1" />
                    </div>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <div class="d-flex align-center">
                      <v-switch color="primary" v-model="subJsonEnable" data-setting="subJsonEnable" :label="$t('setting.subJsonEnable')" hide-details />
                      <SettingInfo :text="$t('setting.hint.subJsonEnable')" class="ms-1" />
                    </div>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <div class="d-flex align-center">
                      <v-switch color="primary" v-model="subClashEnable" data-setting="subClashEnable" :label="$t('setting.subClashEnable')" hide-details />
                      <SettingInfo :text="$t('setting.hint.subClashEnable')" class="ms-1" />
                    </div>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>
          </v-col>

          <v-col cols="12" md="6">
            <v-card variant="outlined" class="settings-section-card">
              <v-card-title class="settings-section-title">{{ $t('setting.subConnection') }}</v-card-title>
              <v-card-text class="pa-4 pt-2">
                <v-row>
                  <v-col cols="12" sm="6">
                    <v-text-field v-model="settings.subListen" data-setting="subListen" :label="$t('setting.addr')" placeholder="0.0.0.0" persistent-placeholder :error-messages="errors.subListen" hide-details="auto">
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subListen')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-text-field
                      type="number"
                      v-model="settings.subPort" data-setting="subPort" min="1" max="65535" :error-messages="errors.subPort"
                      :label="$t('setting.port')"
                      placeholder="2096"
                      persistent-placeholder
                      hide-details="auto">
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subPort')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-text-field v-model="settings.subKeyFile" data-setting="subKeyFile" :label="$t('setting.sslKey')" placeholder="/etc/s-ui/sub.key" persistent-placeholder :error-messages="errors.subKeyFile" hide-details="auto">
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subKeyFile')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-text-field v-model="settings.subCertFile" data-setting="subCertFile" :label="$t('setting.sslCert')" placeholder="/etc/s-ui/sub.crt" persistent-placeholder :error-messages="errors.subCertFile" hide-details="auto">
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subCertFile')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-text-field v-model="settings.subDomain" data-setting="subDomain" :label="$t('setting.domain')" placeholder="example.com" persistent-placeholder :error-messages="errors.subDomain" hide-details="auto">
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subDomain')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-text-field v-model="settings.subPath" data-setting="subPath" :label="$t('setting.path')" placeholder="/sub/" persistent-placeholder hide-details>
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subPath')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-text-field
                      type="number"
                      v-model="settings.subUpdates" data-setting="subUpdates" min="0" max="2147483647" :error-messages="errors.subUpdates"
                      :label="$t('setting.update')"
                      :suffix="$t('date.h')"
                      placeholder="12"
                      persistent-placeholder
                      hide-details="auto"
                      >
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.update')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-text-field v-model="settings.subURI" data-setting="subURI" :label="$t('setting.subUri')" placeholder="https://sub.example.com/sub/" persistent-placeholder :error-messages="errors.subURI" hide-details="auto">
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subUri')" /></template>
                    </v-text-field>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>
          </v-col>

          <v-col cols="12">
            <v-card variant="outlined" class="settings-section-card">
              <v-card-title class="settings-section-title">{{ $t('setting.subAdvanced') }}</v-card-title>
              <v-card-text class="pa-4 pt-2">
                <v-row>
                  <v-col cols="12" sm="6" md="3">
                    <v-text-field v-model="settings.subTitle" data-setting="subTitle" :label="$t('setting.subTitle')" placeholder="My VPN" persistent-placeholder hide-details>
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subTitle')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6" md="3">
                    <v-text-field v-model="settings.subSupportUrl" data-setting="subSupportUrl" :label="$t('setting.subSupportUrl')" placeholder="https://t.me/yoursupport" persistent-placeholder :error-messages="errors.subSupportUrl" hide-details="auto">
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subSupportUrl')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6" md="3">
                    <v-text-field v-model="settings.subProfileUrl" data-setting="subProfileUrl" :label="$t('setting.subProfileUrl')" placeholder="https://example.com" persistent-placeholder :error-messages="errors.subProfileUrl" hide-details="auto">
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subProfileUrl')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6" md="3">
                    <v-text-field
                      v-model="settings.subRateLimitPerIP" data-setting="subRateLimitPerIP" min="1" max="10000" :error-messages="errors.subRateLimitPerIP"
                      type="number"
                      :label="$t('setting.subRateLimitPerIP')"
                      placeholder="60"
                      persistent-placeholder
                      hide-details="auto"
                    >
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subRateLimitPerIP')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12">
                    <div class="d-flex align-center">
                      <v-switch color="primary" v-model="subNameInRemark" data-setting="subNameInRemark" :label="$t('setting.subNameInRemark')" hide-details />
                      <SettingInfo :text="$t('setting.hint.subNameInRemark')" class="ms-2" />
                    </div>
                  </v-col>
                  <v-col cols="12">
                    <v-textarea v-model="settings.subAnnounce" data-setting="subAnnounce" :label="$t('setting.subAnnounce')" rows="2" placeholder="Welcome!" persistent-placeholder hide-details>
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subAnnounce')" /></template>
                    </v-textarea>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>
          </v-col>
        </v-row>
      </v-window-item>

      <v-window-item value="t3">
        <v-row v-if="!nexus">
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.subJsonPath" data-setting="subJsonPath" :label="$t('setting.jsonPath')" placeholder="/json/" persistent-placeholder hide-details>
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.jsonPath')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.subJsonURI" data-setting="subJsonURI" :label="$t('setting.subUri')" placeholder="https://sub.example.com/json/" persistent-placeholder :error-messages="errors.subJsonURI" hide-details="auto">
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subJsonURI')" /></template>
            </v-text-field>
          </v-col>
        </v-row>
        <v-row class="settings-grid" v-else>
          <v-col cols="12">
            <v-card variant="outlined" class="settings-section-card">
              <v-card-title class="settings-section-title">{{ $t('setting.jsonSub') }}</v-card-title>
              <v-card-text class="pa-4 pt-2">
                <v-row>
                  <v-col cols="12" sm="6">
                    <v-text-field v-model="settings.subJsonPath" data-setting="subJsonPath" :label="$t('setting.jsonPath')" placeholder="/json/" persistent-placeholder hide-details>
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.jsonPath')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-text-field v-model="settings.subJsonURI" data-setting="subJsonURI" :label="$t('setting.subUri')" placeholder="https://sub.example.com/json/" persistent-placeholder :error-messages="errors.subJsonURI" hide-details="auto">
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subJsonURI')" /></template>
                    </v-text-field>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>
          </v-col>
        </v-row>
        <SubJsonExtVue :settings="settings" :errors="errors" />
      </v-window-item>

      <v-window-item value="t4">
        <v-row v-if="!nexus">
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.subClashPath" data-setting="subClashPath" :label="$t('setting.clashPath')" placeholder="/clash/" persistent-placeholder hide-details>
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.clashPath')" /></template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="settings.subClashURI" data-setting="subClashURI" :label="$t('setting.subUri')" placeholder="https://sub.example.com/clash/" persistent-placeholder :error-messages="errors.subClashURI" hide-details="auto">
              <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subClashURI')" /></template>
            </v-text-field>
          </v-col>
        </v-row>
        <v-row class="settings-grid" v-else>
          <v-col cols="12">
            <v-card variant="outlined" class="settings-section-card">
              <v-card-title class="settings-section-title">{{ $t('setting.clashSub') }}</v-card-title>
              <v-card-text class="pa-4 pt-2">
                <v-row>
                  <v-col cols="12" sm="6">
                    <v-text-field v-model="settings.subClashPath" data-setting="subClashPath" :label="$t('setting.clashPath')" placeholder="/clash/" persistent-placeholder hide-details>
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.clashPath')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-text-field v-model="settings.subClashURI" data-setting="subClashURI" :label="$t('setting.subUri')" placeholder="https://sub.example.com/clash/" persistent-placeholder :error-messages="errors.subClashURI" hide-details="auto">
                      <template v-slot:append-inner><SettingInfo :text="$t('setting.hint.subClashURI')" /></template>
                    </v-text-field>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>
          </v-col>
        </v-row>
        <SubClashExtVue :settings="settings" />
      </v-window-item>

      <v-window-item value="t6">
        <CoreOptionsEditor v-model="appConfig" />
        <!-- Basics layout -->
        <v-row class="settings-grid align-stretch" v-if="nexus">
          <!-- Log & NTP -->
          <v-col cols="12" md="6" class="d-flex flex-column">
            <v-card variant="outlined" class="settings-section-card d-flex flex-column flex-grow-1 mb-4">
              <v-card-title class="settings-section-title">{{ $t('basic.log.title') }}</v-card-title>
              <v-card-text class="pa-4 pt-2">
                <v-row>
                  <v-col cols="12" sm="6">
                    <div class="d-flex align-center">
                      <v-switch v-model="appConfig.log.disabled" data-setting="log.disabled" color="primary" :label="$t('disable')" :hint="$t('basic.hint.logDisabled')" persistent-hint></v-switch>
                    </div>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-select
                      hide-details
                      :label="$t('basic.log.level')"
                      :items="levels"
                      clearable
                      @click:clear="delete appConfig.log.level"
                      v-model="appConfig.log.level" data-setting="log.level">
                      <template #append-inner><SettingInfo :text="$t('basic.hint.logLevel')" /></template>
                    </v-select>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-text-field
                      v-model="appConfig.log.output" data-setting="log.output"
                      hide-details
                      placeholder="box.log"
                      persistent-placeholder
                      :label="$t('basic.log.output')"
                    >
                      <template #append-inner><SettingInfo :text="$t('basic.hint.logOutput')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-switch v-model="appConfig.log.timestamp" data-setting="log.timestamp" color="primary" :label="$t('basic.log.timestamp')" :hint="$t('basic.hint.logTimestamp')" persistent-hint></v-switch>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>

            <v-card variant="outlined" class="settings-section-card d-flex flex-column flex-grow-1">
              <v-card-title class="settings-section-title">{{ $t('setting.ntpTitle') }}</v-card-title>
              <v-card-text class="pa-4 pt-2">
                <v-row>
                  <v-col cols="12" sm="6">
                    <v-switch v-model="enableNtp" data-setting="ntp.enabled" color="primary" :label="$t('enable')" :hint="$t('basic.hint.ntpEnabled')" persistent-hint></v-switch>
                  </v-col>
                  <v-col cols="12" sm="6" v-if="appConfig.ntp?.enabled">
                    <v-text-field
                      v-model="appConfig.ntp.server" data-setting="ntp.server"
                      hide-details
                      placeholder="time.apple.com"
                      persistent-placeholder
                      :label="$t('out.addr')"
                    >
                      <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.ntpServer')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6" v-if="appConfig.ntp?.enabled">
                    <v-text-field
                      v-model.number="appConfig.ntp.server_port" data-setting="ntp.server_port"
                      hide-details
                      type="number"
                      clearable
                      placeholder="123"
                      persistent-placeholder
                      @click:clear="delete appConfig.ntp?.server_port"
                      :label="$t('out.port')"
                    >
                      <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.ntpPort')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6" v-if="appConfig.ntp?.enabled">
                    <v-text-field
                      v-model="ntpInterval" data-setting="ntp.interval"
                      hide-details
                      :suffix="$t('date.m')"
                      min="0"
                      type="number"
                      placeholder="30"
                      persistent-placeholder
                      :label="$t('ruleset.interval')"
                    >
                      <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.ntpInterval')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6" v-if="appConfig.ntp?.enabled">
                    <v-switch v-model="appConfig.ntp.write_to_system" data-setting="ntp.write_to_system" color="primary" :label="$t('singbox.writeSystemClock')" :hint="$t('basic.hint.ntpClock')" persistent-hint></v-switch>
                  </v-col>
                  <v-col cols="12" v-if="appConfig.ntp?.write_to_system">
                    <v-alert density="compact" type="warning" variant="tonal" class="text-caption">
                      {{ $t('singbox.writeSystemClockWarning') }}
                    </v-alert>
                  </v-col>
                </v-row>
                <Dial :dial="appConfig.ntp" v-if="appConfig.ntp?.enabled" />
              </v-card-text>
            </v-card>
          </v-col>

          <!-- Trust -->
          <v-col cols="12" md="6" class="d-flex flex-column">
            <v-card variant="outlined" class="settings-section-card d-flex flex-column flex-grow-1">
              <v-card-title class="settings-section-title">{{ $t('singbox.certificateTrust') }}</v-card-title>
              <v-card-text class="pa-4 pt-2">
                <v-row>
                  <v-col cols="12" :sm="appConfig.certificate ? 6 : 12">
                    <v-select v-model="certificateMode" data-setting="certificate" :label="$t('singbox.preset')"
                      :items="certificateModes" :hint="$t('basic.hint.trustMode')" persistent-hint />
                  </v-col>
                  <v-col cols="12" sm="6" v-if="appConfig.certificate">
                    <v-select
                      v-model="appConfig.certificate.store" data-setting="certificate.store"
                      hide-details
                      clearable
                      @click:clear="delete appConfig.certificate?.store"
                      :label="$t('tls.store')"
                      :items="certificateStores">
                      <template #append-inner><SettingInfo :text="$t('basic.hint.trustStore')" /></template>
                    </v-select>
                  </v-col>
                  <v-col cols="12" v-if="appConfig.certificate && (certificateMode == 'file' || certificateMode == 'custom')">
                    <v-textarea v-model="certificatePathText" data-setting="certificate.certificate_path" rows="2" auto-grow hide-details :label="$t('singbox.caFilePaths')">
                      <template #append-inner><SettingInfo :text="$t('basic.hint.trustFile')" /></template>
                    </v-textarea>
                  </v-col>
                  <v-col cols="12" v-if="appConfig.certificate && (certificateMode == 'directory' || certificateMode == 'custom')">
                    <v-textarea v-model="certificateDirectoryText" data-setting="certificate.certificate_directory_path" rows="2" auto-grow hide-details :label="$t('singbox.caDirectoryPaths')">
                      <template #append-inner><SettingInfo :text="$t('basic.hint.trustDirectory')" /></template>
                    </v-textarea>
                  </v-col>
                  <v-col cols="12" v-if="appConfig.certificate && (certificateMode == 'pem' || certificateMode == 'custom')">
                    <v-textarea v-model="certificateText" data-setting="certificate.certificate" rows="4" auto-grow hide-details :label="$t('singbox.pemCertificates')">
                      <template #append-inner><SettingInfo :text="$t('basic.hint.trustPem')" /></template>
                    </v-textarea>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>
          </v-col>

          <!-- Clash API -->
          <v-col cols="12" md="6" class="d-flex flex-column">
            <v-card variant="outlined" class="settings-section-card d-flex flex-column flex-grow-1">
              <v-card-title class="settings-section-title">Clash API</v-card-title>
              <v-card-text class="pa-4 pt-2">
                <v-row>
                  <v-col cols="12" sm="6">
                    <v-switch v-model="enableClashApi" data-setting="experimental.clash_api" color="primary" :label="$t('enable') + ' Clash API'" :hint="$t('basic.hint.clashApi')" persistent-hint></v-switch>
                  </v-col>
                  <v-col cols="12" sm="6" v-if="appConfig.experimental.clash_api">
                    <v-text-field
                      v-model="appConfig.experimental.clash_api.external_controller" data-setting="experimental.clash_api.external_controller"
                      hide-details
                      placeholder="127.0.0.1:9090"
                      persistent-placeholder
                      :label="$t('basic.exp.extController')"
                    >
                      <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.clashController')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6" v-if="appConfig.experimental.clash_api">
                    <v-text-field
                      v-model="appConfig.experimental.clash_api.secret" data-setting="experimental.clash_api.secret"
                      hide-details
                      :label="$t('basic.exp.secret')"
                    >
                      <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.clashSecret')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6" v-if="appConfig.experimental.clash_api">
                    <v-text-field
                      v-model="appConfig.experimental.clash_api.external_ui" data-setting="experimental.clash_api.external_ui"
                      hide-details
                      :label="$t('basic.exp.extUi')"
                    >
                      <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.clashExtUi')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6" v-if="appConfig.experimental.clash_api">
                    <v-text-field
                      v-model="appConfig.experimental.clash_api.external_ui_download_url" data-setting="experimental.clash_api.external_ui_download_url"
                      hide-details
                      :label="$t('basic.exp.extUiDownloadUrl')"
                    >
                      <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.clashExtUiUrl')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6" v-if="appConfig.experimental.clash_api">
                    <v-select
                      v-model="appConfig.experimental.clash_api.external_ui_download_detour" data-setting="experimental.clash_api.external_ui_download_detour"
                      hide-details
                      :items="outboundTags"
                      clearable
                      @click:clear="delete appConfig.experimental.clash_api.external_ui_download_detour"
                      :label="$t('basic.exp.extUiDownloadDetour')"
                    >
                      <template #append-inner><SettingInfo :text="$t('basic.hint.clashDetour')" /></template>
                    </v-select>
                  </v-col>
                  <v-col cols="12" sm="6" v-if="appConfig.experimental.clash_api">
                    <v-select
                      v-model="appConfig.experimental.clash_api.default_mode" data-setting="experimental.clash_api.default_mode"
                      hide-details
                      clearable
                      :items="['rule','global','direct']"
                      placeholder="rule"
                      persistent-placeholder
                      :label="$t('basic.exp.defaultMode')"
                    >
                      <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.clashDefaultMode')" /></template>
                    </v-select>
                  </v-col>
                  <v-col cols="12" sm="6" v-if="appConfig.experimental.clash_api">
                    <v-text-field
                      v-model="origin" data-setting="experimental.clash_api.access_control_allow_origin"
                      hide-details
                      :label="$t('basic.exp.allowOrigin')"
                    >
                      <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.clashAllowOrigin')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6" v-if="appConfig.experimental.clash_api">
                    <v-switch v-model="appConfig.experimental.clash_api.access_control_allow_private_network" data-setting="experimental.clash_api.access_control_allow_private_network" color="primary" :label="$t('basic.exp.allowPrivate')" :hint="$t('basic.hint.clashPrivate')" persistent-hint></v-switch>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>
          </v-col>

          <!-- V2Ray API -->
          <v-col cols="12" md="6" class="d-flex flex-column">
            <v-card variant="outlined" class="settings-section-card d-flex flex-column flex-grow-1">
              <v-card-title class="settings-section-title">V2Ray API</v-card-title>
              <v-card-text class="pa-4 pt-2">
                <v-row>
                  <v-col cols="12" sm="6">
                    <v-switch v-model="enableV2rayApi" data-setting="experimental.v2ray_api" color="primary" :label="$t('enable') + ' V2Ray API'" :hint="$t('basic.hint.v2rayApi')" persistent-hint></v-switch>
                  </v-col>
                  <v-col cols="12" sm="6" v-if="appConfig.experimental.v2ray_api">
                    <v-text-field
                      v-model="appConfig.experimental.v2ray_api.listen" data-setting="experimental.v2ray_api.listen"
                      hide-details
                      placeholder="127.0.0.1:8080"
                      persistent-placeholder
                      :label="$t('objects.listen')"
                    >
                      <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.v2rayListen')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6" v-if="appConfig.experimental.v2ray_api">
                    <v-switch v-model="enableV2rayStats" data-setting="experimental.v2ray_api.stats.enabled"
                      color="primary"
                      :label="$t('stats.enable')"
                      :hint="$t('basic.hint.v2rayStats')" persistent-hint></v-switch>
                  </v-col>
                </v-row>
                <v-row v-if="appConfig.experimental.v2ray_api?.stats?.enabled">
                  <v-col cols="12" sm="6">
                    <v-select
                      hide-details
                      :label="$t('pages.inbounds')"
                      multiple chips closable-chips
                      :items="inboundTags"
                      v-model="appConfig.experimental.v2ray_api.stats.inbounds" data-setting="experimental.v2ray_api.stats.inbounds">
                      <template #append-inner><SettingInfo :text="$t('basic.hint.v2rayInbounds')" /></template>
                    </v-select>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-select
                      hide-details
                      :label="$t('pages.outbounds')"
                      multiple chips closable-chips
                      :items="outboundTags"
                      v-model="appConfig.experimental.v2ray_api.stats.outbounds" data-setting="experimental.v2ray_api.stats.outbounds">
                      <template #append-inner><SettingInfo :text="$t('basic.hint.v2rayOutbounds')" /></template>
                    </v-select>
                  </v-col>
                  <v-col cols="12" sm="6">
                    <v-select
                      hide-details
                      :label="$t('pages.clients')"
                      multiple chips closable-chips
                      :items="clientNames"
                      v-model="appConfig.experimental.v2ray_api.stats.users" data-setting="experimental.v2ray_api.stats.users">
                      <template #append-inner><SettingInfo :text="$t('basic.hint.v2rayUsers')" /></template>
                    </v-select>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>
          </v-col>

          <!-- Experimental settings (full width) -->
          <v-col cols="12" class="d-flex flex-column">
            <v-card variant="outlined" class="settings-section-card d-flex flex-column">
              <v-card-title class="settings-section-title">{{ $t('setting.experimentalTitle') }}</v-card-title>
              <v-card-text class="pa-4 pt-2">
                <v-row>
                  <v-col cols="12" class="v-card-subtitle px-0 pb-1">{{ $t('singbox.cacheFile') }}</v-col>
                  <v-col cols="12" sm="6" md="3">
                    <v-switch v-model="enableCacheFile" data-setting="experimental.cache_file.enabled" color="primary" :label="$t('enable')" :hint="$t('basic.hint.cacheEnabled')" persistent-hint></v-switch>
                  </v-col>
                  <v-col cols="12" sm="6" md="3" v-if="enableCacheFile">
                    <v-text-field
                      v-model="appConfig.experimental.cache_file.path" data-setting="experimental.cache_file.path"
                      hide-details
                      placeholder="cache.db"
                      persistent-placeholder
                      :label="$t('transport.path')"
                    >
                      <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.cachePath')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6" md="3" v-if="enableCacheFile">
                    <v-text-field
                      v-model="appConfig.experimental.cache_file.cache_id" data-setting="experimental.cache_file.cache_id"
                      hide-details
                      :label="$t('singbox.cacheId')"
                    >
                      <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.cacheId')" /></template>
                    </v-text-field>
                  </v-col>
                  <v-col cols="12" sm="6" md="3" v-if="enableCacheFile">
                    <v-switch v-model="appConfig.experimental.cache_file.store_fakeip" data-setting="experimental.cache_file.store_fakeip"
                      color="primary"
                      :label="$t('basic.exp.storeFakeIp')"
                      :hint="$t('basic.hint.storeFakeIp')" persistent-hint></v-switch>
                  </v-col>
                  <v-col cols="12" sm="6" md="3" v-if="enableCacheFile">
                    <v-switch v-model="appConfig.experimental.cache_file.store_dns" data-setting="experimental.cache_file.store_dns"
                      color="primary"
                      :label="$t('singbox.storeRdrc')"
                      :hint="$t('basic.hint.storeDns')" persistent-hint></v-switch>
                  </v-col>
                  <template v-if="enableCacheFile">
                    <v-col v-for="key in cacheStores" :key="key" cols="12" sm="6" md="4">
                      <v-switch v-model="appConfig.experimental.cache_file[key]" :data-setting="'experimental.cache_file.' + key" color="primary"
                        :label="$t('basic.' + key)" :hint="$t('basic.hint.' + key)" persistent-hint />
                    </v-col>
                  </template>
                  <v-col cols="12" sm="6" md="4">
                    <v-switch v-model="unifiedDelay" data-setting="experimental.unified_delay.enabled" color="primary"
                      :label="$t('basic.unifiedDelay')" :hint="$t('basic.hint.unifiedDelay')" persistent-hint />
                  </v-col>
                </v-row>

                <v-row class="mt-2">
                  <v-col cols="12" class="v-card-subtitle px-0 pb-1">{{ $t('singbox.debug') }}</v-col>
                  <v-col cols="12" sm="6" md="3">
                    <v-switch v-model="enableDebug" data-setting="experimental.debug" color="primary" :label="$t('enable')" :hint="$t('basic.hint.debugEnabled')" persistent-hint></v-switch>
                  </v-col>
                  <template v-if="appConfig.experimental.debug">
                    <v-col cols="12" sm="6" md="3">
                      <v-text-field v-model="appConfig.experimental.debug.listen" data-setting="experimental.debug.listen" hide-details placeholder="127.0.0.1:8080" persistent-placeholder :label="$t('objects.listen')">
                        <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.debugListen')" /></template>
                      </v-text-field>
                    </v-col>
                    <v-col cols="12" sm="6" md="3">
                      <v-text-field v-model.number="appConfig.experimental.debug.gc_percent" data-setting="experimental.debug.gc_percent" type="number" hide-details :label="$t('singbox.gcPercent')">
                        <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.gcPercent')" /></template>
                      </v-text-field>
                    </v-col>
                    <v-col cols="12" sm="6" md="3">
                      <v-text-field v-model="appConfig.experimental.debug.memory_limit" data-setting="experimental.debug.memory_limit" hide-details placeholder="256MiB" persistent-placeholder :label="$t('singbox.memoryLimit')">
                        <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.memoryLimit')" /></template>
                      </v-text-field>
                    </v-col>
                    <v-col cols="12" sm="6" md="3">
                      <v-text-field v-model.number="appConfig.experimental.debug.max_stack" data-setting="experimental.debug.max_stack" type="number" hide-details :label="$t('singbox.maxStack')">
                        <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.maxStack')" /></template>
                      </v-text-field>
                    </v-col>
                    <v-col cols="12" sm="6" md="3">
                      <v-text-field v-model.number="appConfig.experimental.debug.max_threads" data-setting="experimental.debug.max_threads" type="number" hide-details :label="$t('singbox.maxThreads')">
                        <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.maxThreads')" /></template>
                      </v-text-field>
                    </v-col>
                    <v-col cols="12" sm="6" md="3">
                      <v-switch v-model="appConfig.experimental.debug.panic_on_fault" data-setting="experimental.debug.panic_on_fault" color="primary" :label="$t('singbox.panicOnFault')" :hint="$t('basic.hint.panicOnFault')" persistent-hint></v-switch>
                    </v-col>
                    <v-col cols="12" sm="6" md="3">
                      <v-select
                        v-model="appConfig.experimental.debug.trace_back" data-setting="experimental.debug.trace_back"
                        hide-details clearable
                        @click:clear="delete appConfig.experimental.debug?.trace_back"
                        :label="$t('singbox.traceback')"
                        :items="['none','single','all','system','crash']">
                        <template #append-inner><SettingInfo :text="$t('basic.hint.traceback')" /></template>
                      </v-select>
                    </v-col>
                  </template>
                </v-row>
              </v-card-text>
            </v-card>
          </v-col>
          <!-- Additional collections (full width) -->
          <v-col cols="12" class="d-flex flex-column">
            <v-card variant="outlined" class="settings-section-card d-flex flex-column">
              <v-card-title class="settings-section-title">{{ $t('basic.collections.title') }}</v-card-title>
              <v-card-text class="pa-4 pt-2">
                <ConfigCollection
                  kind="certificate"
                  :title="$t('basic.collections.certProviders')"
                  :items="appConfig.certificate_providers ?? []"
                  :new-item="() => ({ type: 'acme' })"
                  default-type-label="acme"
                  @add="collectionAdd('certificate_providers', $event)"
                  @update="(i, item) => collectionUpdate('certificate_providers', i, item)"
                  @remove="collectionRemove('certificate_providers', $event)"
                />
                <v-divider class="my-4"></v-divider>
                <ConfigCollection
                  kind="http"
                  :title="$t('basic.collections.httpClients')"
                  :items="appConfig.http_clients ?? []"
                  :new-item="() => ({})"
                  @add="collectionAdd('http_clients', $event)"
                  @update="(i, item) => collectionUpdate('http_clients', i, item)"
                  @remove="collectionRemove('http_clients', $event)"
                />
                <v-divider class="my-4"></v-divider>
                <ConfigCollection
                  kind="namespace"
                  :title="$t('basic.collections.netNamespaces')"
                  :items="appConfig.network_namespaces ?? []"
                  :new-item="() => ({ type: 'unshare' })"
                  default-type-label="default"
                  @add="collectionAdd('network_namespaces', $event)"
                  @update="(i, item) => collectionUpdate('network_namespaces', i, item)"
                  @remove="collectionRemove('network_namespaces', $event)"
                />
              </v-card-text>
            </v-card>
          </v-col>
        </v-row>

        <!-- Classic Fallback layout: -->
        <v-row v-else>
          <v-col cols="12">
            <v-expansion-panels v-model="classicSection">
              <v-expansion-panel value="log" :title="$t('basic.log.title')">
                <v-expansion-panel-text>
                  <v-row>
                    <v-col cols="12" sm="6" md="3" lg="2">
                      <v-switch v-model="appConfig.log.disabled" data-setting="log.disabled" color="primary" :label="$t('disable')" :hint="$t('basic.hint.logDisabled')" persistent-hint></v-switch>
                    </v-col>
                    <v-col cols="12" sm="6" md="3" lg="2">
                      <v-select
                        hide-details
                        :label="$t('basic.log.level')"
                        :items="levels"
                        clearable
                        @click:clear="delete appConfig.log.level"
                        v-model="appConfig.log.level" data-setting="log.level">
                        <template #append-inner><SettingInfo :text="$t('basic.hint.logLevel')" /></template>
                      </v-select>
                    </v-col>
                    <v-col cols="12" sm="6" md="3" lg="2">
                      <v-text-field
                        v-model="appConfig.log.output" data-setting="log.output"
                        hide-details
                        placeholder="box.log"
                        persistent-placeholder
                        :label="$t('basic.log.output')"
                      >
                        <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.logOutput')" /></template>
                      </v-text-field>
                    </v-col>
                    <v-col cols="12" sm="6" md="3" lg="2">
                      <v-switch v-model="appConfig.log.timestamp" data-setting="log.timestamp" color="primary" :label="$t('basic.log.timestamp')" :hint="$t('basic.hint.logTimestamp')" persistent-hint></v-switch>
                    </v-col>
                  </v-row>
                </v-expansion-panel-text>
              </v-expansion-panel>
              <v-expansion-panel value="ntp" title="NTP">
                <v-expansion-panel-text>
                  <v-row>
                    <v-col cols="12" sm="6" md="3" lg="2">
                      <v-switch v-model="enableNtp" data-setting="ntp.enabled" color="primary" :label="$t('enable')" :hint="$t('basic.hint.ntpEnabled')" persistent-hint></v-switch>
                    </v-col>
                    <v-col cols="12" sm="6" md="3" lg="2" v-if="appConfig.ntp?.enabled">
                      <v-text-field
                        v-model="appConfig.ntp.server" data-setting="ntp.server"
                        hide-details
                        placeholder="time.apple.com"
                        persistent-placeholder
                        :label="$t('out.addr')"
                      >
                        <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.ntpServer')" /></template>
                      </v-text-field>
                    </v-col>
                    <v-col cols="12" sm="6" md="3" lg="2" v-if="appConfig.ntp?.enabled">
                      <v-text-field
                        v-model.number="appConfig.ntp.server_port" data-setting="ntp.server_port"
                        hide-details
                        type="number"
                        clearable
                        placeholder="123"
                        persistent-placeholder
                        @click:clear="delete appConfig.ntp?.server_port"
                        :label="$t('out.port')"
                      >
                        <template v-slot:append><SettingInfo :text="$t('basic.hint.ntpPort')" /></template>
                      </v-text-field>
                    </v-col>
                    <v-col cols="12" sm="6" md="3" lg="2" v-if="appConfig.ntp?.enabled">
                      <v-text-field
                        v-model="ntpInterval" data-setting="ntp.interval"
                        hide-details
                        :suffix="$t('date.m')"
                        min="0"
                        type="number"
                        placeholder="30"
                        persistent-placeholder
                        :label="$t('ruleset.interval')"
                      >
                        <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.ntpInterval')" /></template>
                      </v-text-field>
                    </v-col>
                    <v-col cols="12" sm="6" md="3" lg="2" v-if="appConfig.ntp?.enabled">
                      <v-switch v-model="appConfig.ntp.write_to_system" data-setting="ntp.write_to_system" color="primary" :label="$t('singbox.writeSystemClock')" :hint="$t('basic.hint.ntpClock')" persistent-hint></v-switch>
                    </v-col>
                    <v-col cols="12" v-if="appConfig.ntp?.write_to_system">
                      <v-alert density="compact" type="warning" variant="tonal">
                        {{ $t('singbox.writeSystemClockWarning') }}
                      </v-alert>
                    </v-col>
                  </v-row>
                  <Dial :dial="appConfig.ntp" v-if="appConfig.ntp?.enabled" />
                </v-expansion-panel-text>
              </v-expansion-panel>
              <v-expansion-panel value="certificate" :title="$t('singbox.certificateTrust')">
                <v-expansion-panel-text>
                  <v-row>
                    <v-col cols="12" sm="6">
                      <v-select v-model="certificateMode" data-setting="certificate" :label="$t('singbox.preset')"
                        :items="certificateModes" :hint="$t('basic.hint.trustMode')" persistent-hint />
                    </v-col>
                    <v-col cols="12" sm="6" md="3" lg="2" v-if="appConfig.certificate">
                      <v-select
                        v-model="appConfig.certificate.store" data-setting="certificate.store"
                        hide-details
                        clearable
                        @click:clear="delete appConfig.certificate?.store"
                        :label="$t('tls.store')"
                        :items="certificateStores">
                        <template #append-inner><SettingInfo :text="$t('basic.hint.trustStore')" /></template>
                      </v-select>
                    </v-col>
                  </v-row>
                  <v-row v-if="appConfig.certificate && (certificateMode == 'file' || certificateMode == 'custom')">
                    <v-col cols="12" sm="8">
                      <v-textarea v-model="certificatePathText" data-setting="certificate.certificate_path" rows="2" auto-grow hide-details :label="$t('singbox.caFilePaths')">
                        <template #append-inner><SettingInfo :text="$t('basic.hint.trustFile')" /></template>
                      </v-textarea>
                    </v-col>
                  </v-row>
                  <v-row v-if="appConfig.certificate && (certificateMode == 'directory' || certificateMode == 'custom')">
                    <v-col cols="12" sm="8">
                      <v-textarea v-model="certificateDirectoryText" data-setting="certificate.certificate_directory_path" rows="2" auto-grow hide-details :label="$t('singbox.caDirectoryPaths')">
                        <template #append-inner><SettingInfo :text="$t('basic.hint.trustDirectory')" /></template>
                      </v-textarea>
                    </v-col>
                  </v-row>
                  <v-row v-if="appConfig.certificate && (certificateMode == 'pem' || certificateMode == 'custom')">
                    <v-col cols="12">
                      <v-textarea v-model="certificateText" data-setting="certificate.certificate" rows="5" auto-grow hide-details :label="$t('singbox.pemCertificates')">
                        <template #append-inner><SettingInfo :text="$t('basic.hint.trustPem')" /></template>
                      </v-textarea>
                    </v-col>
                  </v-row>
                </v-expansion-panel-text>
              </v-expansion-panel>
              <v-expansion-panel value="experimental" :title="$t('setting.experimentalTitle')">
                <v-expansion-panel-text>
                  <v-row>
                    <v-col class="v-card-subtitle">{{ $t('singbox.cacheFile') }}</v-col>
                  </v-row>
                  <v-row>
                    <v-col cols="12" sm="6" md="3" lg="2">
                      <v-switch v-model="enableCacheFile" data-setting="experimental.cache_file.enabled" color="primary" :label="$t('enable')" :hint="$t('basic.hint.cacheEnabled')" persistent-hint></v-switch>
                    </v-col>
                    <v-col cols="12" sm="6" md="3" lg="2" v-if="enableCacheFile">
                      <v-text-field
                        v-model="appConfig.experimental.cache_file.path" data-setting="experimental.cache_file.path"
                        hide-details
                        placeholder="cache.db"
                        persistent-placeholder
                        :label="$t('transport.path')"
                      >
                        <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.cachePath')" /></template>
                      </v-text-field>
                    </v-col>
                    <v-col cols="12" sm="6" md="3" lg="2" v-if="enableCacheFile">
                      <v-text-field
                        v-model="appConfig.experimental.cache_file.cache_id" data-setting="experimental.cache_file.cache_id"
                        hide-details
                        :label="$t('singbox.cacheId')"
                      >
                        <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.cacheId')" /></template>
                      </v-text-field>
                    </v-col>
                    <v-col cols="12" sm="6" md="3" lg="2" v-if="enableCacheFile">
                      <v-switch v-model="appConfig.experimental.cache_file.store_fakeip" data-setting="experimental.cache_file.store_fakeip"
                        color="primary"
                        :label="$t('basic.exp.storeFakeIp')"
                        :hint="$t('basic.hint.storeFakeIp')" persistent-hint></v-switch>
                    </v-col>
                    <v-col cols="12" sm="6" md="3" lg="2" v-if="enableCacheFile">
                      <v-switch v-model="appConfig.experimental.cache_file.store_dns" data-setting="experimental.cache_file.store_dns"
                        color="primary"
                        :label="$t('singbox.storeRdrc')"
                        :hint="$t('basic.hint.storeDns')" persistent-hint></v-switch>
                    </v-col>
                    <template v-if="enableCacheFile">
                      <v-col v-for="key in cacheStores" :key="key" cols="12" sm="6" md="4">
                        <v-switch v-model="appConfig.experimental.cache_file[key]" :data-setting="'experimental.cache_file.' + key" color="primary"
                          :label="$t('basic.' + key)" :hint="$t('basic.hint.' + key)" persistent-hint />
                      </v-col>
                    </template>
                    <v-col cols="12" sm="6" md="4">
                      <v-switch v-model="unifiedDelay" data-setting="experimental.unified_delay.enabled" color="primary"
                        :label="$t('basic.unifiedDelay')" :hint="$t('basic.hint.unifiedDelay')" persistent-hint />
                    </v-col>
                  </v-row>
                  <v-row>
                    <v-col class="v-card-subtitle">{{ $t('singbox.debug') }}</v-col>
                  </v-row>
                  <v-row>
                    <v-col cols="12" sm="6" md="3" lg="2">
                      <v-switch v-model="enableDebug" data-setting="experimental.debug" color="primary" :label="$t('enable')" :hint="$t('basic.hint.debugEnabled')" persistent-hint></v-switch>
                    </v-col>
                    <template v-if="appConfig.experimental.debug">
                      <v-col cols="12" sm="6" md="3" lg="2">
                        <v-text-field v-model="appConfig.experimental.debug.listen" data-setting="experimental.debug.listen" hide-details placeholder="127.0.0.1:8080" persistent-placeholder :label="$t('objects.listen')">
                          <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.debugListen')" /></template>
                        </v-text-field>
                      </v-col>
                      <v-col cols="12" sm="6" md="3" lg="2">
                        <v-text-field v-model.number="appConfig.experimental.debug.gc_percent" data-setting="experimental.debug.gc_percent" type="number" hide-details :label="$t('singbox.gcPercent')">
                          <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.gcPercent')" /></template>
                        </v-text-field>
                      </v-col>
                      <v-col cols="12" sm="6" md="3" lg="2">
                        <v-text-field v-model="appConfig.experimental.debug.memory_limit" data-setting="experimental.debug.memory_limit" hide-details placeholder="256MiB" persistent-placeholder :label="$t('singbox.memoryLimit')">
                          <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.memoryLimit')" /></template>
                        </v-text-field>
                      </v-col>
                      <v-col cols="12" sm="6" md="3" lg="2">
                        <v-text-field v-model.number="appConfig.experimental.debug.max_stack" data-setting="experimental.debug.max_stack" type="number" hide-details :label="$t('singbox.maxStack')">
                          <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.maxStack')" /></template>
                        </v-text-field>
                      </v-col>
                      <v-col cols="12" sm="6" md="3" lg="2">
                        <v-text-field v-model.number="appConfig.experimental.debug.max_threads" data-setting="experimental.debug.max_threads" type="number" hide-details :label="$t('singbox.maxThreads')">
                          <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.maxThreads')" /></template>
                        </v-text-field>
                      </v-col>
                      <v-col cols="12" sm="6" md="3" lg="2">
                        <v-switch v-model="appConfig.experimental.debug.panic_on_fault" data-setting="experimental.debug.panic_on_fault" color="primary" :label="$t('singbox.panicOnFault')" :hint="$t('basic.hint.panicOnFault')" persistent-hint></v-switch>
                      </v-col>
                      <v-col cols="12" sm="6" md="3" lg="2">
                        <v-select
                          v-model="appConfig.experimental.debug.trace_back" data-setting="experimental.debug.trace_back"
                          hide-details clearable
                          @click:clear="delete appConfig.experimental.debug?.trace_back"
                          :label="$t('singbox.traceback')"
                          :items="['none','single','all','system','crash']">
                          <template #append-inner><SettingInfo :text="$t('basic.hint.traceback')" /></template>
                        </v-select>
                      </v-col>
                    </template>
                  </v-row>
                  <v-row>
                    <v-col class="v-card-subtitle">Clash API</v-col>
                  </v-row>
                  <v-row>
                    <v-col cols="12" sm="6" md="3" lg="2">
                      <v-switch v-model="enableClashApi" data-setting="experimental.clash_api" color="primary" :label="$t('enable')" :hint="$t('basic.hint.clashApi')" persistent-hint></v-switch>
                    </v-col>
                    <template v-if="appConfig.experimental.clash_api">
                      <v-col cols="12" sm="6" md="3" lg="2">
                        <v-text-field
                          v-model="appConfig.experimental.clash_api.external_controller" data-setting="experimental.clash_api.external_controller"
                          hide-details
                          placeholder="127.0.0.1:9090"
                          persistent-placeholder
                          :label="$t('basic.exp.extController')"
                        >
                          <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.clashController')" /></template>
                        </v-text-field>
                      </v-col>
                      <v-col cols="12" sm="6" md="3" lg="2">
                        <v-text-field
                          v-model="appConfig.experimental.clash_api.secret" data-setting="experimental.clash_api.secret"
                          hide-details
                          :label="$t('basic.exp.secret')"
                        >
                          <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.clashSecret')" /></template>
                        </v-text-field>
                      </v-col>
                    </template>
                  </v-row>
                  <v-row v-if="appConfig.experimental.clash_api">
                    <v-col cols="12" sm="6" md="3" lg="2">
                      <v-text-field
                        v-model="appConfig.experimental.clash_api.external_ui" data-setting="experimental.clash_api.external_ui"
                        hide-details
                        :label="$t('basic.exp.extUi')"
                      >
                        <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.clashExtUi')" /></template>
                      </v-text-field>
                    </v-col>
                    <v-col cols="12" sm="8" md="4">
                      <v-text-field
                        v-model="appConfig.experimental.clash_api.external_ui_download_url" data-setting="experimental.clash_api.external_ui_download_url"
                        hide-details
                        :label="$t('basic.exp.extUiDownloadUrl')"
                      >
                        <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.clashExtUiUrl')" /></template>
                      </v-text-field>
                    </v-col>
                    <v-col cols="12" sm="6" md="3" lg="2">
                      <v-select
                        v-model="appConfig.experimental.clash_api.external_ui_download_detour" data-setting="experimental.clash_api.external_ui_download_detour"
                        hide-details
                        :items="outboundTags"
                        clearable
                        @click:clear="delete appConfig.experimental.clash_api.external_ui_download_detour"
                        :label="$t('basic.exp.extUiDownloadDetour')"
                      >
                        <template #append-inner><SettingInfo :text="$t('basic.hint.clashDetour')" /></template>
                      </v-select>
                    </v-col>
                  </v-row>
                  <v-row v-if="appConfig.experimental.clash_api">
                    <v-col cols="12" sm="6" md="3" lg="2">
                      <v-select
                        v-model="appConfig.experimental.clash_api.default_mode" data-setting="experimental.clash_api.default_mode"
                        hide-details
                        clearable
                        :items="['rule','global','direct']"
                        placeholder="rule"
                        persistent-placeholder
                        :label="$t('basic.exp.defaultMode')"
                      >
                        <template v-slot:append><SettingInfo :text="$t('basic.hint.clashDefaultMode')" /></template>
                      </v-select>
                    </v-col>
                    <v-col cols="12" sm="8" md="4">
                      <v-text-field
                        v-model="origin" data-setting="experimental.clash_api.access_control_allow_origin"
                        hide-details
                        :label="$t('basic.exp.allowOrigin') + ' ' + $t('commaSeparated')"
                      >
                        <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.clashAllowOrigin')" /></template>
                      </v-text-field>
                    </v-col>
                    <v-col cols="12" sm="6" md="3" lg="2">
                      <v-switch v-model="appConfig.experimental.clash_api.access_control_allow_private_network" data-setting="experimental.clash_api.access_control_allow_private_network" color="primary" :label="$t('basic.exp.allowPrivate')" :hint="$t('basic.hint.clashPrivate')" persistent-hint></v-switch>
                    </v-col>
                  </v-row>
                  <v-row>
                    <v-col class="v-card-subtitle">V2Ray API</v-col>
                  </v-row>
                  <v-row>
                    <v-col cols="12" sm="6" md="3" lg="2">
                      <v-switch v-model="enableV2rayApi" data-setting="experimental.v2ray_api" color="primary" :label="$t('enable')" :hint="$t('basic.hint.v2rayApi')" persistent-hint></v-switch>
                    </v-col>
                    <template v-if="appConfig.experimental.v2ray_api">
                      <v-col cols="12" sm="6" md="3" lg="2">
                        <v-text-field
                          v-model="appConfig.experimental.v2ray_api.listen" data-setting="experimental.v2ray_api.listen"
                          hide-details
                          placeholder="127.0.0.1:8080"
                          persistent-placeholder
                          :label="$t('objects.listen')"
                        >
                          <template v-slot:append-inner><SettingInfo :text="$t('basic.hint.v2rayListen')" /></template>
                        </v-text-field>
                      </v-col>
                      <v-col cols="12" sm="6" md="3" lg="2">
                        <v-switch v-model="enableV2rayStats" data-setting="experimental.v2ray_api.stats.enabled"
                          color="primary"
                          :label="$t('stats.enable')"
                          :hint="$t('basic.hint.v2rayStats')" persistent-hint></v-switch>
                      </v-col>
                    </template>
                  </v-row>
                  <v-row v-if="appConfig.experimental.v2ray_api?.stats?.enabled">
                    <v-col cols="12" sm="6">
                      <v-select
                        hide-details
                        :label="$t('pages.inbounds')"
                        multiple chips closable-chips
                        :items="inboundTags"
                        v-model="appConfig.experimental.v2ray_api.stats.inbounds" data-setting="experimental.v2ray_api.stats.inbounds">
                        <template #append-inner><SettingInfo :text="$t('basic.hint.v2rayInbounds')" /></template>
                      </v-select>
                    </v-col>
                    <v-col cols="12" sm="6">
                      <v-select
                        hide-details
                        :label="$t('pages.outbounds')"
                        multiple chips closable-chips
                        :items="outboundTags"
                        v-model="appConfig.experimental.v2ray_api.stats.outbounds" data-setting="experimental.v2ray_api.stats.outbounds">
                        <template #append-inner><SettingInfo :text="$t('basic.hint.v2rayOutbounds')" /></template>
                      </v-select>
                    </v-col>
                    <v-col cols="12" sm="6">
                      <v-select
                        hide-details
                        :label="$t('pages.clients')"
                        multiple chips closable-chips
                        :items="clientNames"
                        v-model="appConfig.experimental.v2ray_api.stats.users" data-setting="experimental.v2ray_api.stats.users">
                        <template #append-inner><SettingInfo :text="$t('basic.hint.v2rayUsers')" /></template>
                      </v-select>
                    </v-col>
                  </v-row>
                </v-expansion-panel-text>
              </v-expansion-panel>
              <v-expansion-panel :title="$t('basic.collections.title')">
                <v-expansion-panel-text>
                  <ConfigCollection
                    kind="certificate"
                    :title="$t('basic.collections.certProviders')"
                    :items="appConfig.certificate_providers ?? []"
                    :new-item="() => ({ type: 'acme' })"
                    default-type-label="acme"
                    @add="collectionAdd('certificate_providers', $event)"
                    @update="(i, item) => collectionUpdate('certificate_providers', i, item)"
                    @remove="collectionRemove('certificate_providers', $event)"
                  />
                  <v-divider class="my-4"></v-divider>
                  <ConfigCollection
                    kind="http"
                    :title="$t('basic.collections.httpClients')"
                    :items="appConfig.http_clients ?? []"
                    :new-item="() => ({})"
                    @add="collectionAdd('http_clients', $event)"
                    @update="(i, item) => collectionUpdate('http_clients', i, item)"
                    @remove="collectionRemove('http_clients', $event)"
                  />
                  <v-divider class="my-4"></v-divider>
                  <ConfigCollection
                    kind="namespace"
                    :title="$t('basic.collections.netNamespaces')"
                    :items="appConfig.network_namespaces ?? []"
                    :new-item="() => ({ type: 'unshare' })"
                    default-type-label="default"
                    @add="collectionAdd('network_namespaces', $event)"
                    @update="(i, item) => collectionUpdate('network_namespaces', i, item)"
                    @remove="collectionRemove('network_namespaces', $event)"
                  />
                </v-expansion-panel-text>
              </v-expansion-panel>
            </v-expansion-panels>
          </v-col>
        </v-row>
      </v-window-item>

      <v-window-item value="t7">
        <AwgSettingsTab />
      </v-window-item>

      <v-window-item value="t5">
        <MaintenanceTab />
      </v-window-item>
    </v-window>
  </v-card-text>
</v-card>
</template>

<script lang="ts" setup>
import SettingInfo from '@/components/SettingInfo.vue'
import PageHeader from '@/components/nexus/primitives/PageHeader.vue'
import { useUiMode } from '@/uiMode/useUiMode'
import { i18n } from '@/locales'
import { Ref, computed, inject, onMounted, ref, watch } from 'vue'
import { routerKey, useRoute } from 'vue-router'
import HttpUtils from '@/plugins/httputil'
import { FindDiff } from '@/plugins/utils'
import SubJsonExtVue from '@/components/SubJsonExt.vue'
import SubClashExtVue from '@/components/SubClashExt.vue'
import MaintenanceTab from '@/components/settings/MaintenanceTab.vue'
import AwgSettingsTab from '@/components/settings/AwgSettingsTab.vue'
import PanelRuntimeSettings from '@/components/settings/PanelRuntimeSettings.vue'
import SettingsGuide from '@/components/settings/SettingsGuide.vue'
import { focusSetting, panelSections as sections, type GuideEntry } from './settingsGuide'
import Dial from '@/components/Dial.vue'
import ConfigCollection from '@/components/ConfigCollection.vue'
import CoreOptionsEditor from '@/components/CoreOptionsEditor.vue'
import { panelChanges, panelDefaults, panelErrors, panelTabForField, restartKeys, selectPanelSettings } from './panelSettings'
import { push } from 'notivue'
import { Config, Ntp } from '@/types/config'
import { cacheStores, certificateLines, trustOptions, trustPreset, type TrustPreset } from './coreSettings'
import Data from '@/store/modules/data'
const route = useRoute()
const router = inject(routerKey, null)
const sectionItems = computed(() => sections.map(({ value, label }) => ({ value, title: i18n.global.t(label) })))
const tabFromRoute = () => sections.find(section => section.query === route.query.tab)?.value ?? 't1'
const tab = ref<string>(tabFromRoute())
const classicSection = ref<string>()
const openSetting = (entry: GuideEntry) => {
  const section = sections.find(item => item.value === entry.target)
  if (section) {
    tab.value = section.value
    if (section.value === 't6') {
      classicSection.value = entry.key.split('.')[0]
    }
    void focusSetting(entry.key)
    return
  }
  if (hasUnsavedChanges.value || basicsHasUnsavedChanges.value) return
  if (entry.target === 'rules') void router?.push({ path: '/rules', query: { preset: 'regional' } })
  else if (entry.target === 'telegram') void router?.push({ path: '/telegram', query: { setting: entry.key } })
  else void router?.push({ path: '/paid-subscriptions', query: { tab: entry.target, setting: entry.key } })
}
watch(() => route.query.tab, () => { tab.value = tabFromRoute() })
watch(tab, (value) => {
  if (tabFromRoute() === value) return
  const section = sections.find(item => item.value === value)
  if (section) void router?.replace({ query: { ...route.query, tab: section.query } })
})

const oldConfig = ref<any>({})
const appConfig = ref<any>({
  log: {
    disabled: false,
    level: "info",
    output: "",
    timestamp: false
  },
  experimental: {
    cache_file: {
      enabled: false
    }
  }
})

const cloneStoreConfig = (): any => {
  const config = JSON.parse(JSON.stringify(Data().config ?? {}))
  config.log ??= {}
  config.experimental ??= {}
  return config
}

const selectedTrustMode = ref<TrustPreset | null>(null)
const resyncBasicsFromStore = () => {
  selectedTrustMode.value = null
  appConfig.value = cloneStoreConfig()
  oldConfig.value = cloneStoreConfig()
}

const basicsHasUnsavedChanges = computed(() => {
  return !FindDiff.deepCompare(appConfig.value, oldConfig.value)
})

const saveBasicsConfig = async () => {
  if (!coreReady.value || !basicsHasUnsavedChanges.value || loading.value) return
  loading.value = true
  try {
    const dataStore = Data()
    const success = await dataStore.save("config", "set", appConfig.value)
    if (success) {
      resyncBasicsFromStore()
    }
  } finally {
    loading.value = false
  }
}

const inboundTags = computed((): string[] => {
  const dataStore = Data()
  return [...dataStore.inbounds?.map((i:any) => i.tag), ...dataStore.endpoints?.filter((e:any) => e.listen_port > 0).map((e:any) => e.tag)]
})

const clientNames = computed((): string[] => {
  const dataStore = Data()
  const clients = <any[]>dataStore.clients
  return clients?.map(c => c.name)
})

const outboundTags = computed((): string[] => {
  const dataStore = Data()
  return [...dataStore.outbounds?.map((o:any) => o.tag), ...dataStore.endpoints?.map((e:any) => e.tag)]
})

// Config-blob collection mutators. The array is materialized only on a real
// edit, so simply rendering the panel never dirties the form. On empty-after-
// remove the key is dropped to keep the blob clean (matches omitempty).
type CollectionKey = 'certificate_providers' | 'http_clients' | 'network_namespaces'
const collectionArr = (key: CollectionKey): Record<string, any>[] => {
  if (!Array.isArray(appConfig.value[key])) appConfig.value[key] = []
  return appConfig.value[key] as Record<string, any>[]
}
const collectionAdd = (key: CollectionKey, item: Record<string, any>) => {
  collectionArr(key).push(item)
}
const collectionUpdate = (key: CollectionKey, index: number, item: Record<string, any>) => {
  const arr = collectionArr(key)
  if (index >= 0 && index < arr.length) arr[index] = item
}
const collectionRemove = (key: CollectionKey, index: number) => {
  const arr = collectionArr(key)
  if (index < 0 || index >= arr.length) return
  arr.splice(index, 1)
  if (arr.length == 0) delete appConfig.value[key]
}

const levels = ["trace", "debug", "info", "warn", "error", "fatal", "panic"]
const certificateModes = computed(() => [
  { title: i18n.global.t('basic.defaultTrust'), value: 'off' },
  { title: i18n.global.t('basic.systemTrust'), value: 'system' },
  { title: 'Mozilla', value: 'mozilla' },
  { title: 'Chrome', value: 'chrome' },
  { title: i18n.global.t('singbox.customCaFile'), value: 'file' },
  { title: i18n.global.t('singbox.customCaDirectory'), value: 'directory' },
  { title: i18n.global.t('singbox.pastePem'), value: 'pem' },
  { title: i18n.global.t('singbox.advanced'), value: 'custom' },
])
const certificateStores = ['system', 'mozilla', 'chrome', 'none']

function textToList(value: string): string[] | undefined {
  const items = value.split('\n').map(item => item.trim()).filter(item => item.length > 0)
  return items.length > 0 ? items : undefined
}

const enableNtp = computed({
  get() { return appConfig.value.ntp?.enabled?? false },
  set(v:boolean) {
    if (v){
      appConfig.value.ntp = <Ntp>{ enabled: true, server: 'time.apple.com', server_port: 123, interval: '30m'}
    } else { delete appConfig.value.ntp }
  }
})

const ntpInterval = computed({
  get():any { return appConfig.value.ntp?.interval? parseInt(appConfig.value.ntp?.interval.replace('m','')) : null },
  set(v:number) { if (appConfig.value.ntp) v>0 ? appConfig.value.ntp.interval =  v + 'm' : delete appConfig.value.ntp.interval }
})

const enableCacheFile = computed({
  get: () => appConfig.value.experimental?.cache_file?.enabled ?? false,
  set(enabled: boolean) {
    const experimental = appConfig.value.experimental
    experimental.cache_file = { ...experimental.cache_file, enabled }
  }
})

const enableDebug = computed({
  get() { return appConfig.value.experimental?.debug != undefined },
  set(v:boolean) {
    if (!appConfig.value.experimental) appConfig.value.experimental = {}
    v ? appConfig.value.experimental.debug = {} : delete appConfig.value.experimental.debug }
})

const certificateMode = computed({
  get: () => selectedTrustMode.value ?? trustPreset(appConfig.value.certificate),
  set(mode: TrustPreset) {
    selectedTrustMode.value = mode
    const options = trustOptions(mode, appConfig.value.certificate)
    if (options) appConfig.value.certificate = options
    else delete appConfig.value.certificate
  },
})

const unifiedDelay = computed({
  get: () => appConfig.value.experimental?.unified_delay?.enabled ?? false,
  set(enabled: boolean) {
    if (enabled) appConfig.value.experimental.unified_delay = { enabled }
    else delete appConfig.value.experimental.unified_delay
  },
})

const enableV2rayStats = computed({
  get: () => appConfig.value.experimental?.v2ray_api?.stats?.enabled ?? false,
  set(enabled: boolean) {
    const api = appConfig.value.experimental.v2ray_api
    if (api) api.stats = { ...api.stats, enabled }
  },
})

const certificateText = computed({
  get(): string { return certificateLines(appConfig.value.certificate?.certificate) },
  set(v:string) {
    if (!appConfig.value.certificate) appConfig.value.certificate = {}
    const values = textToList(v)
    values ? appConfig.value.certificate.certificate = values : delete appConfig.value.certificate.certificate
  }
})

const certificatePathText = computed({
  get(): string { return certificateLines(appConfig.value.certificate?.certificate_path) },
  set(v:string) {
    if (!appConfig.value.certificate) appConfig.value.certificate = {}
    const values = textToList(v)
    values ? appConfig.value.certificate.certificate_path = values : delete appConfig.value.certificate.certificate_path
  }
})

const certificateDirectoryText = computed({
  get(): string { return certificateLines(appConfig.value.certificate?.certificate_directory_path) },
  set(v:string) {
    if (!appConfig.value.certificate) appConfig.value.certificate = {}
    const values = textToList(v)
    values ? appConfig.value.certificate.certificate_directory_path = values : delete appConfig.value.certificate.certificate_directory_path
  }
})

const enableClashApi = computed({
  get() { return appConfig.value.experimental?.clash_api != undefined },
  set(v:boolean) {
    if (!appConfig.value.experimental) appConfig.value.experimental = {}
    appConfig.value.experimental.clash_api = v ? { external_controller: '127.0.0.1:9090' } : undefined
  }
})

const enableV2rayApi = computed({
  get() { return appConfig.value.experimental?.v2ray_api != undefined },
  set(v:boolean) {
    if (!appConfig.value.experimental) appConfig.value.experimental = {}
    appConfig.value.experimental.v2ray_api = v ? { listen: '127.0.0.1:8080', stats: { enabled: false, inbounds: [], outbounds: [], users: [] }} : undefined
  }
})

const origin = computed({
  get() { return appConfig.value.experimental?.clash_api?.access_control_allow_origin &&
    appConfig.value.experimental.clash_api.access_control_allow_origin.length>0 ? [appConfig.value.experimental.clash_api.access_control_allow_origin].flat().join(',') : '' },
  set(v:string) {
    if (appConfig.value.experimental?.clash_api) {
      appConfig.value.experimental.clash_api.access_control_allow_origin = v?.trim() ? v.split(',').map(item => item.trim()).filter(Boolean) : undefined
    }
  }
})
// Full IANA timezone list for the timezone picker (a strictly-defined set);
// fall back to a common subset on engines without Intl.supportedValuesOf.
const timezones: string[] = (() => {
  try {
    const list = (Intl as any).supportedValuesOf?.('timeZone')
    if (Array.isArray(list) && list.length) return [...new Set(['UTC', ...list])]
  } catch { /* older engine: use fallback */ }
  return ['UTC', 'Europe/Moscow', 'Europe/London', 'Europe/Berlin', 'America/New_York',
    'America/Los_Angeles', 'America/Sao_Paulo', 'Asia/Shanghai', 'Asia/Tokyo', 'Asia/Dubai',
    'Asia/Kolkata', 'Asia/Tehran', 'Australia/Sydney']
})()
const { mode } = useUiMode()
const nexus = computed(() => mode.value === 'nexus')
const loading:Ref = inject('loading')?? ref(false)
const settings = ref({ ...panelDefaults })
const oldSettings = ref<Record<string, string> | null>(null)
const loadFailed = ref(false)
const changes = computed(() => panelChanges(settings.value, oldSettings.value))
const hasUnsavedChanges = computed(() => Object.keys(changes.value).length > 0)
const errors = computed(() => panelErrors(settings.value, changes.value, i18n.global.t))
const invalidTabs = computed(() => new Set(Object.keys(errors.value).map(panelTabForField)))

const coreReady = ref(false)
const windowDisabled = computed(() => loading.value ||
  (tab.value === 't6' ? !coreReady.value : loadFailed.value && !['t5', 't7'].includes(tab.value)))
watch(() => Data().lastLoad, (revision) => {
  if (revision && !coreReady.value) {
    resyncBasicsFromStore()
    coreReady.value = true
  }
}, { immediate: true })

onMounted(() => {
  void loadData()
  if (!coreReady.value) void Data().loadData()
})

const setData = (data: Record<string, string>) => {
  settings.value = selectPanelSettings(data)
  oldSettings.value = { ...settings.value }
}

const loadData = async () => {
  loading.value = true
  loadFailed.value = false
  try {
    const msg = await HttpUtils.get('api/settings')
    if (msg.success && msg.obj) setData(msg.obj)
  } finally {
    loadFailed.value = !oldSettings.value
    loading.value = false
  }
}

const save = async () => {
  if (loading.value || !hasUnsavedChanges.value || invalidTabs.value.size) return
  const payload = changes.value
  loading.value = true
  try {
    const msg = await HttpUtils.post('api/save', { object: 'settings', action: 'set', data: JSON.stringify(payload) })
    if (!msg.success) return
    setData(msg.obj.settings)
    push.success({ title: i18n.global.t('success'), message: i18n.global.t('setting.saved'), duration: 5000 })
    if (Object.keys(payload).some(key => restartKeys.has(key))) {
      push.warning({
        title: i18n.global.t('setting.restartRequired'),
        duration: 8000,
        message: i18n.global.t('setting.restartNotice')
      })
    }
  } finally {
    loading.value = false
  }
}

const sleep = (ms: number) => new Promise(resolve => setTimeout(resolve, ms))

const restartApp = async () => {
  loading.value = true
  const msg = await HttpUtils.post('api/restartApp',{})
  if (msg.success) {
    // Use the current window location as the restart target: the form values
    // in settings.value may not have been saved yet, so building a URL from
    // them could redirect the user to a wrong address.
    await sleep(3000)
    window.location.reload()
  }
  loading.value = false
}

const subEncode = computed({
  get: () => { return settings.value.subEncode == "true" },
  set: (v:boolean) => { settings.value.subEncode = v ? "true" : "false" }
})

const subShowInfo = computed({
  get: () => { return settings.value.subShowInfo == "true" },
  set: (v:boolean) => { settings.value.subShowInfo = v ? "true" : "false" }
})

const subSecretRequired = computed({
  get: () => { return settings.value.subSecretRequired == "true" },
  set: (v:boolean) => { settings.value.subSecretRequired = v ? "true" : "false" }
})

const subLinkEnable = computed({
  get: () => { return settings.value.subLinkEnable == "true" },
  set: (v:boolean) => { settings.value.subLinkEnable = v ? "true" : "false" }
})

const subJsonEnable = computed({
  get: () => { return settings.value.subJsonEnable == "true" },
  set: (v:boolean) => { settings.value.subJsonEnable = v ? "true" : "false" }
})

const subClashEnable = computed({
  get: () => { return settings.value.subClashEnable == "true" },
  set: (v:boolean) => { settings.value.subClashEnable = v ? "true" : "false" }
})

const subNameInRemark = computed({
  get: () => { return settings.value.subNameInRemark == "true" },
  set: (v:boolean) => { settings.value.subNameInRemark = v ? "true" : "false" }
})

</script>

<style scoped>
.settings-navigation {
  display: flex;
  align-items: center;
  border-block-end: 1px solid rgba(var(--v-theme-on-surface), 0.12);
}

.settings-navigation .settings-tabs {
  flex: 1 1 0;
  min-width: 0;
}

.settings-panel .settings-section-picker {
  display: none;
}

.settings-actions {
  margin-block-end: 10px;
}

.settings-nexus-card {
  background: var(--nexus-surface-1);
  border: 1px solid var(--nexus-border);
  border-radius: var(--nexus-radius-lg);
}

.settings-nexus-card :deep(.v-card-text) {
  padding: var(--nexus-gap-5);
  padding-block-start: var(--nexus-gap-4);
}

.settings-nexus-card :deep(.v-window) {
  padding-block-start: var(--nexus-gap-2);
}

.settings-section-card {
  background: var(--nexus-surface-2) !important;
  border: 1px solid var(--nexus-border) !important;
  border-radius: var(--nexus-radius-md) !important;
}

.settings-section-card:not(.d-flex) {
  height: 100%;
}

.settings-section-card.d-flex {
  flex-shrink: 0;
}

.settings-section-title {
  white-space: normal;
  overflow-wrap: anywhere;
  line-height: 1.4;
  font-size: 0.875rem !important;
  font-weight: 700 !important;
  color: var(--nexus-text-primary) !important;
  padding: var(--nexus-gap-3) var(--nexus-gap-4) !important;
  border-bottom: 1px solid var(--nexus-border);
}

.settings-nexus-card :deep(.v-row) {
  row-gap: var(--nexus-gap-2);
}

.settings-nexus-card :deep(.v-col) {
  min-width: 0;
}

/* Two half-width fields in a stacked card can end up ~180px wide, which
 * ellipsizes both the label and the value. Below that, let them take the full
 * row instead of shrinking further. */
.settings-nexus-card :deep(.v-row > .v-col[class*="col-sm-6"]) {
  flex-basis: 15rem;
}

.settings-panel :deep(.v-messages__message) {
  hyphens: none;
  line-height: 1.4;
  white-space: normal;
  overflow-wrap: anywhere;
}

/* Floating labels must stay on a single line. Forcing `white-space: normal` +
 * `overflow: visible` made long labels ("Session Maximum Age", "SSL Certificate
 * Path") wrap to 2-3 lines; because the label is absolutely positioned inside
 * the field, those extra lines spilled out and overlapped the row above.
 * Long labels are instead ellipsized, with the full text available in the
 * adjacent info tooltip. */
.settings-nexus-card :deep(.v-field-label) {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.settings-actions--nexus {
  gap: var(--nexus-gap-2);
  margin-block-end: var(--nexus-gap-4);
}

.settings-actions--nexus :deep(.v-col) {
  padding: var(--nexus-gap-1);
}

.settings-dirty {
  align-items: center;
  color: rgb(var(--v-theme-warning));
  display: inline-flex;
  font-size: 0.8rem;
  font-weight: 600;
  gap: 0.35rem;
  white-space: nowrap;
}

@media (max-width: 600px) {
  .settings-nexus-card :deep(.v-card-text) {
    padding: var(--nexus-gap-3);
  }

  .settings-navigation {
    padding: 1rem 0.25rem 0.75rem 0.75rem;
  }

  .settings-panel .settings-section-picker {
    display: grid;
    flex: 1 1 0;
    min-width: 0;
  }

  .settings-panel .settings-tabs,
  .settings-panel .settings-dirty-col {
    display: none;
  }

  .settings-actions {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    margin: 0 0 1rem;
    gap: 0.25rem;
  }

  .settings-actions > .v-col-auto {
    min-width: 0;
    width: 100%;
    padding: 0;
  }

  .settings-actions :deep(.v-btn) {
    width: 100%;
    min-width: 0;
    padding-inline: 0.25rem;
    font-size: 0.8125rem;
  }

  .settings-actions :deep(.v-btn__prepend) {
    margin-inline: 0 0.25rem;
  }
}

@media (max-width: 350px) {
  .settings-actions :deep(.v-btn__prepend) {
    display: none;
  }
}
</style>
