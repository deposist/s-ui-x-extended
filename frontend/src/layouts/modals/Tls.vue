<template>
  <v-dialog transition="dialog-bottom-transition" width="800">
    <v-card class="rounded-lg">
      <v-card-title>
        {{ $t('actions.' + title) + " " + $t('objects.tls') }}
      </v-card-title>
      <v-divider></v-divider>
      <v-card-text style="padding: 0 16px; overflow-y: scroll;">
        <v-card class="rounded-lg">
          <v-row>
            <v-col cols="12" sm="6" md="4">
              <v-text-field
                :label="$t('client.name')"
                hide-details
                v-model="tls.name">
                <template #append-inner>
                  <SettingInfo v-if="fieldHint('name')" :text="fieldHint('name')" />
                </template>
              </v-text-field>
            </v-col>
            <v-col align="end">
              <div class="d-flex align-center ga-1 justify-end">
                <v-btn-toggle v-model="tlsType"
                class="rounded-xl"
                density="compact"
                variant="outlined"
                @update:model-value="changeTlsType"
                shaped
                mandatory>
                  <v-btn>TLS</v-btn>
                  <v-btn>Reality</v-btn>
                </v-btn-toggle>
                <SettingInfo v-if="fieldHint('tls_type')" :text="fieldHint('tls_type')" />
              </div>
            </v-col>
          </v-row>
          <v-row v-if="showTlsRecommendedPreset">
            <v-col cols="12">
              <v-btn
                color="primary"
                prepend-icon="mdi-star-plus"
                variant="tonal"
                @click="applyCurrentTlsRecommendations">
                {{ $t('types.tls.recommendedPreset') }}
              </v-btn>
            </v-col>
          </v-row>
          <v-row>
            <v-col cols="12" sm="6" md="4" v-if="inTls.server_name != undefined">
              <v-text-field
                label="SNI"
                hide-details
                v-model="inTls.server_name">
                <template #append-inner>
                  <SettingInfo v-if="fieldHint('server_name')" :text="fieldHint('server_name')" />
                </template>
              </v-text-field>
            </v-col>
            <template v-if="tlsType == 0">
              <v-col cols="12" sm="6" md="4" v-if="inTls.min_version">
                <v-select
                  hide-details
                  :label="$t('tls.minVer')"
                  :items="tlsVersions"
                  v-model="inTls.min_version">
                  <template #append-inner>
                    <SettingInfo v-if="fieldHint('min_version')" :text="fieldHint('min_version')" />
                  </template>
                </v-select>
              </v-col>
              <v-col cols="12" sm="6" md="4" v-if="inTls.max_version">
                <v-select
                  hide-details
                  :label="$t('tls.maxVer')"
                  :items="tlsVersions"
                  v-model="inTls.max_version">
                  <template #append-inner>
                    <SettingInfo v-if="fieldHint('max_version')" :text="fieldHint('max_version')" />
                  </template>
                </v-select>
              </v-col>
              <v-col cols="12" sm="6" md="4" v-if="inTls.alpn">
                <v-select
                  hide-details
                  label="ALPN"
                  multiple
                  :items="alpn"
                  v-model="inTls.alpn">
                  <template #append-inner>
                    <SettingInfo v-if="fieldHint('alpn')" :text="fieldHint('alpn')" />
                  </template>
                </v-select>
              </v-col>
              <v-col cols="12" md="8" v-if="inTls.cipher_suites != undefined">
                <v-select
                  hide-details
                  :label="$t('tls.cs')"
                  multiple
                  :items="cipher_suites"
                  v-model="inTls.cipher_suites">
                  <template #append-inner>
                    <SettingInfo v-if="fieldHint('cipher_suites')" :text="fieldHint('cipher_suites')" />
                  </template>
                </v-select>
              </v-col>
              <v-col cols="12" md="8" v-if="inTls.curve_preferences != undefined">
                <v-select
                  hide-details
                  :label="$t('tls.curves')"
                  multiple
                  chips
                  :items="curvePreferences"
                  v-model="inTls.curve_preferences">
                </v-select>
              </v-col>
            </template>
          </v-row>
          <template v-if="tlsType == 0">
            <v-row>
              <v-col>
                <v-btn-toggle v-model="usePath"
                class="rounded-xl"
                density="compact"
                variant="outlined"
                shaped
                mandatory>
                  <v-btn
                    @click="inTls.key=undefined; inTls.certificate=undefined"
                  >{{ $t('tls.usePath') }}</v-btn>
                  <v-btn
                    @click="inTls.key_path=undefined; inTls.certificate_path=undefined"
                  >{{ $t('tls.useText') }}</v-btn>
                </v-btn-toggle>
              </v-col>
              <v-spacer></v-spacer>
              <v-col cols="auto">
                <v-btn
                  variant="tonal"
                  density="compact"
                  icon="mdi-key-star"
                  @click="genSelfSigned"
                  :loading="loading">
                  <v-icon />
                  <v-tooltip activator="parent" location="top">
                    {{ $t('actions.generate') }}
                  </v-tooltip>
                </v-btn>
              </v-col>
            </v-row>
            <v-row v-if="usePath == 0">
              <v-col cols="12" sm="6">
                <v-text-field
                  :label="$t('tls.certPath')"
                  hide-details
                  v-model="inTls.certificate_path">
                  <template #append-inner>
                    <SettingInfo v-if="fieldHint('certificate_path')" :text="fieldHint('certificate_path')" />
                  </template>
                </v-text-field>
              </v-col>
              <v-col cols="12" sm="6">
                <v-text-field
                  :label="$t('tls.keyPath')"
                  hide-details
                  v-model="inTls.key_path">
                  <template #append-inner>
                    <SettingInfo v-if="fieldHint('key_path')" :text="fieldHint('key_path')" />
                  </template>
                </v-text-field>
              </v-col>
            </v-row>
            <v-row v-else>
              <v-col cols="12">
                <v-textarea
                  :label="$t('tls.cert')"
                  hide-details
                  v-model="certText">
                </v-textarea>
              </v-col>
              <v-col cols="12">
                <v-textarea
                  :label="$t('tls.key')"
                  hide-details
                  v-model="keyText">
                </v-textarea>
              </v-col>
            </v-row>
            <v-row>
              <v-col cols="12" sm="6" md="4">
                <div class="d-flex align-center ga-1">
                  <v-switch color="primary" :label="$t('tls.disableSni')" v-model="disableSni" hide-details></v-switch>
                  <SettingInfo v-if="fieldHint('disable_sni')" :text="fieldHint('disable_sni')" />
                </div>
              </v-col>
              <v-col cols="12" sm="6" md="4">
                <div class="d-flex align-center ga-1">
                  <v-switch color="primary" :label="$t('tls.insecure')" v-model="insecure" hide-details></v-switch>
                  <SettingInfo v-if="fieldHint('insecure')" :text="fieldHint('insecure')" />
                </div>
              </v-col>
            </v-row>
            <template v-if="optionClientAuth">
              <v-row>
                <v-col cols="12" sm="6" md="4">
                  <v-select
                    hide-details
                    :label="$t('tls.clientAuthentication')"
                    :items="clientAuthTypes"
                    v-model="inTls.client_authentication">
                  </v-select>
                </v-col>
                <v-col cols="12" sm="6">
                  <v-textarea
                    :label="$t('tls.clientCertPubKeySha256')"
                    rows="2"
                    no-resize
                    hide-details
                    v-model="clientCertificatePublicKeySha256">
                  </v-textarea>
                </v-col>
                <v-col cols="12" sm="6">
                  <v-text-field
                    :label="$t('tls.clientCertPath')"
                    hide-details
                    v-model="clientCertificatePath">
                  </v-text-field>
                </v-col>
                <v-col cols="12">
                  <v-textarea
                    :label="$t('tls.clientCert')"
                    rows="3"
                    no-resize
                    hide-details
                    v-model="clientCertificateText">
                  </v-textarea>
                </v-col>
              </v-row>
            </template>
          </template>
          <template v-if="outTls.reality && inTls.reality">
            <v-row>
              <v-col cols="12" sm="6" md="4">
                <v-text-field
                :label="$t('types.shdwTls.hs')"
                hide-details
                v-model="inTls.reality.handshake.server">
                  <template #append-inner>
                    <SettingInfo v-if="fieldHint('reality_handshake_server')" :text="fieldHint('reality_handshake_server')" />
                  </template>
                </v-text-field>
              </v-col>
              <v-col cols="12" sm="6" md="4">
                <v-text-field
                :label="$t('out.port')"
                type="number"
                min="0"
                hide-details
                v-model="server_port">
                  <template #append-inner>
                    <SettingInfo v-if="fieldHint('reality_handshake_port')" :text="fieldHint('reality_handshake_port')" />
                  </template>
                </v-text-field>
              </v-col>
              <v-spacer></v-spacer>
              <v-col cols="auto">
                <v-btn
                  variant="tonal"
                  density="compact"
                  icon="mdi-key-star"
                  @click="genRealityKey"
                  :loading="loading">
                  <v-icon />
                  <v-tooltip activator="parent" location="top">
                    {{ $t('actions.generate') }}
                  </v-tooltip>
                </v-btn>
              </v-col>
            </v-row>
            <v-row>
              <v-col cols="12">
                <v-text-field
                  :label="$t('tls.privKey')"
                  hide-details
                  v-model="inTls.reality.private_key">
                  <template #append-inner>
                    <SettingInfo v-if="fieldHint('reality_private_key')" :text="fieldHint('reality_private_key')" />
                  </template>
                </v-text-field>
              </v-col>
              <v-col cols="12">
                <v-text-field
                  :label="$t('tls.pubKey')"
                  hide-details
                  v-model="outTls.reality.public_key">
                  <template #append-inner>
                    <SettingInfo v-if="fieldHint('reality_public_key')" :text="fieldHint('reality_public_key')" />
                  </template>
                </v-text-field>
              </v-col>
              <v-col cols="12">
                <v-text-field
                  label="Short IDs"
                  hide-details
                  append-icon="mdi-refresh"
                  @click:append="randomSID"
                  v-model="short_id">
                  <template #append-inner>
                    <SettingInfo v-if="fieldHint('reality_short_id')" :text="fieldHint('reality_short_id')" />
                  </template>
                </v-text-field>
              </v-col>
              <v-col cols="12" sm="6" md="4" v-if="optionTime">
                <v-text-field
                label="Max Time Diference"
                type="number"
                min="1"
                :suffix="$t('date.m')"
                hide-details
                v-model="max_time">
                </v-text-field>
              </v-col>
            </v-row>
          </template>
          <v-row v-if="optionStore || optionKtls || optionHandshakeTimeout">
            <v-col cols="12" sm="6" md="4" v-if="optionStore">
              <v-select
                hide-details
                :label="$t('tls.store')"
                :items="storeItems"
                v-model="inTls.store">
              </v-select>
            </v-col>
            <template v-if="optionKtls">
              <v-col cols="12" sm="6" md="4">
                <v-switch color="primary" :label="$t('tls.kernelTx')" v-model="inTls.kernel_tx" hide-details></v-switch>
              </v-col>
              <v-col cols="12" sm="6" md="4">
                <v-switch color="primary" :label="$t('tls.kernelRx')" v-model="inTls.kernel_rx" hide-details></v-switch>
              </v-col>
            </template>
            <v-col cols="12" sm="6" md="4" v-if="optionHandshakeTimeout">
              <v-text-field :label="$t('tls.handshakeTimeout')" hide-details clearable @click:clear="delete inTls.handshake_timeout" v-model="inTls.handshake_timeout">
                <template #append-inner>
                  <SettingInfo v-if="fieldHint('handshake_timeout')" :text="fieldHint('handshake_timeout')" />
                </template>
              </v-text-field>
            </v-col>
          </v-row>
          <v-row v-if="outTls.utls != undefined">
            <v-col cols="12" sm="6" md="4">
              <v-select
                hide-details
                label="Fingerprint"
                :items="fingerprints"
                v-model="outTls.utls.fingerprint">
                <template #append-inner>
                  <SettingInfo v-if="fieldHint('utls')" :text="fieldHint('utls')" />
                </template>
              </v-select>
            </v-col>
          </v-row>
          <v-card-actions>
            <v-spacer></v-spacer>
            <v-menu v-model="menu" :close-on-content-click="false" location="start">
              <template v-slot:activator="{ props }">
                <v-btn v-bind="props" hide-details variant="tonal">{{ $t('tls.options') }}</v-btn>
              </template>
              <v-card>
                <v-list>
                  <template v-if="tlsType == 0">
                    <v-list-item>
                      <v-switch v-model="optionSNI" color="primary" label="SNI" hide-details></v-switch>
                    </v-list-item>
                    <v-list-item>
                      <v-switch v-model="optionALPN" color="primary" label="ALPN" hide-details></v-switch>
                    </v-list-item>
                    <v-list-item>
                      <v-switch v-model="optionMinV" color="primary" :label="$t('tls.minVer')" hide-details></v-switch>
                    </v-list-item>
                    <v-list-item>
                      <v-switch v-model="optionMaxV" color="primary" :label="$t('tls.maxVer')" hide-details></v-switch>
                    </v-list-item>
                    <v-list-item>
                      <v-switch v-model="optionCS" color="primary" :label="$t('tls.cs')" hide-details></v-switch>
                    </v-list-item>
                    <v-list-item>
                      <v-switch v-model="optionCurve" color="primary" :label="$t('tls.curves')" hide-details></v-switch>
                    </v-list-item>
                    <v-list-item>
                      <v-switch v-model="optionClientAuth" color="primary" :label="$t('tls.clientAuthentication')" hide-details></v-switch>
                    </v-list-item>
                    <v-list-item>
                      <v-switch v-model="optionFP" color="primary" label="UTLS" hide-details></v-switch>
                    </v-list-item>
                    <v-list-item>
                      <v-switch v-model="optionStore" color="primary" :label="$t('tls.store')" hide-details></v-switch>
                    </v-list-item>
                    <v-list-item>
                      <v-switch v-model="optionKtls" color="primary" :label="$t('tls.ktls')" hide-details></v-switch>
                      <v-switch v-model="optionHandshakeTimeout" color="primary" :label="$t('tls.handshakeTimeout')" hide-details></v-switch>
                    </v-list-item>
                  </template>
                  <template v-else>
                    <v-list-item>
                      <v-switch v-model="optionTime" color="primary" label="Max Time Difference" hide-details></v-switch>
                    </v-list-item>
                  </template>
                </v-list>
              </v-card>
            </v-menu>
          </v-card-actions>
        </v-card>
        <AcmeVue :tls="inTls" />
        <EchVue :iTls="inTls" :oTls="outTls" />
        <CoreOptionsEditor v-model="tls.server" scope="InboundTLSOptions" :title="$t('types.coreOptions.serverTLS')" />
        <CoreOptionsEditor v-model="tls.client" scope="OutboundTLSOptions" :title="$t('types.coreOptions.clientTLS')" />
      </v-card-text>
      <v-card-actions>
        <v-spacer></v-spacer>
        <v-btn
          color="primary"
          variant="outlined"
          @click="closeModal"
        >
          {{ $t('actions.close') }}
        </v-btn>
        <v-btn
          color="primary"
          variant="tonal"
          :loading="loading"
          @click="saveChanges"
        >
          {{ $t('actions.save') }}
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script lang="ts">
import CoreOptionsEditor from '@/components/CoreOptionsEditor.vue'
import { tls, iTls, defaultInTls, oTls, defaultOutTls } from '@/types/tls'
import AcmeVue from '@/components/tls/Acme.vue'
import EchVue from '@/components/tls/Ech.vue'
import HttpUtils from '@/plugins/httputil'
import { push } from 'notivue'
import { i18n } from '@/locales'
import RandomUtil from '@/plugins/randomUtil'
import SettingInfo from '@/components/SettingInfo.vue'
import { applyTlsRecommendedValues, hasTlsRecommendedPreset, tlsFieldHintsForType } from '@/utils/defaultRecommendations'
export default {
  props: ['visible', 'data', 'id'],
  emits: ['close', 'save'],
  data() {
    return {
      tls: <tls>{ id: 0, name: '', server: <iTls>{ enabled: true }, client: <oTls>{} },
      title: "add",
      loading: false,
      menu: false,
      tlsType: 0,
      usePath: 0,
      alpn: [
        { title: "H3", value: 'h3' },
        { title: "H2", value: 'h2' },
        { title: "Http/1.1", value: 'http/1.1' },
      ],
      tlsVersions: [ '1.0', '1.1', '1.2', '1.3' ],
      cipher_suites: [
        { title: "RSA-AES128-CBC-SHA", value: "TLS_RSA_WITH_AES_128_CBC_SHA" },
        { title: "RSA-AES256-CBC-SHA", value: "TLS_RSA_WITH_AES_256_CBC_SHA" },
        { title: "RSA-AES128-GCM-SHA256", value: "TLS_RSA_WITH_AES_128_GCM_SHA256" },
        { title: "RSA-AES256-GCM-SHA384", value: "TLS_RSA_WITH_AES_256_GCM_SHA384" },
        { title: "AES128-GCM-SHA256", value: "TLS_AES_128_GCM_SHA256" },
        { title: "AES256-GCM-SHA384", value: "TLS_AES_256_GCM_SHA384" },
        { title: "CHACHA20-POLY1305-SHA256", value: "TLS_CHACHA20_POLY1305_SHA256" },
        { title: "ECDHE-ECDSA-AES128-CBC-SHA", value: "TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA" },
        { title: "ECDHE-ECDSA-AES256-CBC-SHA", value: "TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA" },
        { title: "ECDHE-RSA-AES128-CBC-SHA", value: "TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA" },
        { title: "ECDHE-RSA-AES256-CBC-SHA", value: "TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA" },
        { title: "ECDHE-ECDSA-AES128-GCM-SHA256", value: "TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256" },
        { title: "ECDHE-ECDSA-AES256-GCM-SHA384", value: "TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384" },
        { title: "ECDHE-RSA-AES128-GCM-SHA256", value: "TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256" },
        { title: "ECDHE-RSA-AES256-GCM-SHA384", value: "TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384" },
        { title: "ECDHE-ECDSA-CHACHA20-POLY1305-SHA256", value: "TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256" },
        { title: "ECDHE-RSA-CHACHA20-POLY1305-SHA256", value: "TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256" }
      ],
      curvePreferences: ['P256', 'P384', 'P521', 'X25519', 'X25519MLKEM768'],
      clientAuthTypes: [
        { title: 'No client certificate', value: 'no' },
        { title: 'Request client certificate', value: 'request' },
        { title: 'Require any client certificate', value: 'require-any' },
        { title: 'Verify if given', value: 'verify-if-given' },
        { title: 'Require and verify', value: 'require-and-verify' },
      ],
      storeItems: [
        { title: "Mozilla", value: "mozilla" },
        { title: "Chrome", value: "chrome" },
      ],
      fingerprints: [
        { title: "Chrome", value: "chrome" },
        { title: "Firefox", value: "firefox" },
        { title: "Microsoft Edge", value: "edge" },
        { title: "Apple Safari", value: "safari" },
        { title: "360", value: "360" },
        { title: "QQ", value: "qq" },
        { title: "Apple IOS", value: "ios" },
        { title: "Android", value: "android" },
        { title: "Random", value: "random" },
        { title: "Randomized", value: "randomized" },
      ],
      editHadServer: true,
      editHadClient: true,
    }
  },
  methods: {
    fieldHint(key: string): string {
      const hintKey = (this.currentFieldHints as Record<string, string>)[key]
      if (!hintKey) return ''
      const translated = this.$t(hintKey)
      return translated === hintKey ? '' : translated
    },
    applyCurrentTlsRecommendations() {
      applyTlsRecommendedValues(this.tls as any)
    },
    updateData(id: number) {
      if (id > 0) {
        const newData = <tls>JSON.parse(this.$props.data)
        this.editHadServer = newData.server != null
        this.editHadClient = newData.client != null
        this.tls = newData
        if (this.tls.server == null) this.tls.server = <iTls>{}
        if (this.tls.client == null) this.tls.client = <oTls>{}
        this.tlsType = newData.server?.reality == undefined ? 0 : 1
        this.usePath = newData.server?.key == undefined ? 0 : 1
        this.title = "edit"
      }
      else {
        this.editHadServer = true
        this.editHadClient = true
        this.tls = <tls>{ id: 0, name: '', server: {enabled: true}, client: {} }
        this.tlsType = 0
        this.usePath = 0
        this.title = "add"
      }
    },
    changeTlsType(){
      if (this.tlsType) {
        this.tls.server = <iTls>{
          enabled: true,
          reality: { enabled: true, handshake: { server_port: 443 }, short_id: RandomUtil.randomShortId() },
          server_name: ""
        }
        this.tls.client = <oTls>{ reality: { public_key: "" }, utls: structuredClone(defaultOutTls.utls) }
      } else {
        this.tls.server = <iTls>{ enabled: true }
        this.tls.client = <oTls>{}
      }
    },
    closeModal() {
      this.updateData(0) // reset
      this.$emit('close')
    },
    saveChanges() {
      this.loading = true
      const saveData = JSON.parse(JSON.stringify(this.tls))
      if (this.$props.id > 0 && !this.editHadServer && saveData.server && Object.keys(saveData.server).length === 0) delete saveData.server
      if (this.$props.id > 0 && !this.editHadClient && saveData.client && Object.keys(saveData.client).length === 0) delete saveData.client
      this.$emit('save', saveData)
      this.loading = false
    },
    async genSelfSigned(){
      this.loading = true
      const msg = await HttpUtils.get('api/keypairs', { k: "tls", o: this.inTls.server_name?? "''" })
      this.loading = false
      if (msg.success) {
        this.inTls.key_path=undefined
        this.inTls.certificate_path=undefined
        this.usePath = 1
        if (msg.obj.length>0){
          let privateKey = <string[]>[]
          let publicKey = <string[]>[]
          let isPrivateKey = false
          let isPublicKey = false

          msg.obj.forEach((line:string) => {
              if (line === "-----BEGIN PRIVATE KEY-----") {
                  isPrivateKey = true
                  isPublicKey = false
                  privateKey.push(line)
              } else if (line === "-----END PRIVATE KEY-----") {
                  isPrivateKey = false
                  privateKey.push(line)
              } else if (line === "-----BEGIN CERTIFICATE-----") {
                  isPublicKey = true
                  isPrivateKey = false
                  publicKey.push(line)
              } else if (line === "-----END CERTIFICATE-----") {
                  isPublicKey = false
                  publicKey.push(line)
              } else if (isPrivateKey) {
                  privateKey.push(line)
              } else if (isPublicKey) {
                  publicKey.push(line)
              }
          })
          this.inTls.key = privateKey?? undefined
          this.inTls.certificate = publicKey?? undefined

        } else {
          push.error({
            message: i18n.global.t('error') + ": " + msg.obj
          })
        }
      }
    },
    async genRealityKey(){
      this.loading = true
      const msg = await HttpUtils.get('api/keypairs', { k: "reality" })
      this.loading = false
      if (msg.success) {
        msg.obj.forEach((line:string) => {
          if (this.inTls.reality && this.outTls.reality){
            if (line.startsWith("PrivateKey")){
              this.inTls.reality.private_key = line.substring(12)
            }
            if (line.startsWith("PublicKey")){
              this.outTls.reality.public_key = line.substring(11)
            }
          }
        })
      } else {
        push.error({
          message: i18n.global.t('error') + ": " + msg.obj
        })
      }
    },
    randomSID(){
      this.short_id = RandomUtil.randomShortId().join(',')
    }
  },
  computed: {
    inTls(): iTls {
      return this.tls.server
    },
    outTls(): oTls {
      return this.tls.client
    },
    currentFieldHints(): Record<string, string> {
      return tlsFieldHintsForType(this.tlsType ? 'reality' : 'tls')
    },
    showTlsRecommendedPreset(): boolean {
      return this.$props.id == 0 && hasTlsRecommendedPreset(this.tlsType ? 'reality' : 'tls')
    },
    certText: {
      get(): string { return this.inTls.certificate ? this.inTls.certificate.join('\n') : '' },
      set(v:string) { this.inTls.certificate = v.split('\n') }
    },
    keyText: {
      get(): string { return this.inTls.key ? this.inTls.key.join('\n') : '' },
      set(v:string) { this.inTls.key = v.split('\n') }
    },
    disableSni: {
      get() { return this.outTls.disable_sni ?? false },
      set(v: boolean) { this.tls.client.disable_sni = v ? true : undefined }
    },
    insecure: {
      get() { return this.outTls.insecure ?? false },
      set(v: boolean) { this.tls.client.insecure = v ? true : undefined }
    },
    server_port: {
      get() { return this.inTls.reality?.handshake?.server_port ? this.inTls.reality.handshake.server_port : 443 },
      set(v: any) {
        if (this.inTls.reality){
          this.inTls.reality.handshake.server_port = v.length == 0 || v == 0 ? 443 : parseInt(v)
        }
      }
    },
    short_id: {
      get() { return this.inTls.reality?.short_id ? this.inTls.reality.short_id.join(',') : undefined },
      set(v: string) {
        if (this.inTls.reality){
          this.inTls.reality.short_id = v.length > 0 ? v.split(',') : []
        }
      }
    },
    max_time: {
      get() { return this.inTls?.reality?.max_time_difference ? this.inTls.reality.max_time_difference.replace('m','') : 1 },
      set(v: number) {
        if (this.inTls.reality){
          this.inTls.reality.max_time_difference = v > 0 ? v + 'm' : '1m'
        }
      }
    },
    optionSNI: {
      get(): boolean { return this.inTls.server_name != undefined },
      set(v:boolean) { this.inTls.server_name = v ? '' : undefined }
    },
    optionALPN: {
      get(): boolean { return this.inTls.alpn != undefined },
      set(v:boolean) { this.inTls.alpn = v ? structuredClone(defaultInTls.alpn) : undefined }
    },
    optionMinV: {
      get(): boolean { return this.inTls.min_version != undefined },
      set(v:boolean) { this.inTls.min_version = v ? defaultInTls.min_version : undefined }
    },
    optionMaxV: {
      get(): boolean { return this.inTls.max_version != undefined },
      set(v:boolean) { this.inTls.max_version = v ? defaultInTls.max_version : undefined }
    },
    optionCS: {
      get(): boolean { return this.inTls.cipher_suites != undefined },
      set(v:boolean) { this.inTls.cipher_suites = v ? structuredClone(defaultInTls.cipher_suites) : undefined }
    },
    optionCurve: {
      get(): boolean { return this.inTls.curve_preferences != undefined },
      set(v:boolean) { this.inTls.curve_preferences = v ? [] : undefined }
    },
    optionClientAuth: {
      get(): boolean {
        return this.inTls.client_authentication != undefined ||
               this.inTls.client_certificate != undefined ||
               this.inTls.client_certificate_path != undefined ||
               this.inTls.client_certificate_public_key_sha256 != undefined
      },
      set(v:boolean) {
        if (v) {
          this.inTls.client_authentication = 'no'
          this.inTls.client_certificate = []
          this.inTls.client_certificate_path = []
          this.inTls.client_certificate_public_key_sha256 = []
        } else {
          delete this.inTls.client_authentication
          delete this.inTls.client_certificate
          delete this.inTls.client_certificate_path
          delete this.inTls.client_certificate_public_key_sha256
        }
      }
    },
    optionFP: {
      get(): boolean { return this.outTls.utls != undefined },
      set(v:boolean) { this.outTls.utls = v ? structuredClone(defaultOutTls.utls) : undefined }
    },
    optionStore: {
      get(): boolean { return this.inTls.store != undefined },
      set(v:boolean) { this.inTls.store = v ? 'mozilla' : undefined }
    },
    optionHandshakeTimeout: {
      get(): boolean { return this.inTls.handshake_timeout != undefined },
      set(v:boolean) { this.inTls.handshake_timeout = v ? '10s' : undefined }
    },
    optionKtls: {
      get(): boolean { return this.inTls.kernel_tx != undefined || this.inTls.kernel_rx != undefined },
      set(v:boolean) {
        if (v) {
          this.inTls.kernel_tx = false
          this.inTls.kernel_rx = false
        } else {
          delete this.inTls.kernel_tx
          delete this.inTls.kernel_rx
        }
      }
    },
    optionEch: {
      get(): boolean { return this.outTls.ech != undefined },
      set(v:boolean) { this.outTls.ech = v ? structuredClone(defaultOutTls.ech) : undefined }
    },
    optionTime: {
      get(): boolean { return this.inTls?.reality?.max_time_difference != undefined },
      set(v:boolean) { if (this.inTls.reality) this.inTls.reality.max_time_difference = v ? "1m" : undefined }
    },
    clientCertificateText: {
      get(): string { return this.inTls.client_certificate ? this.inTls.client_certificate.join('\n') : '' },
      set(v:string) { this.inTls.client_certificate = v.length > 0 ? v.split('\n') : [] }
    },
    clientCertificatePath: {
      get(): string { return this.inTls.client_certificate_path?.join('\n') ?? '' },
      set(v:string) { this.inTls.client_certificate_path = v.split(/[\n,]/).map((s:string) => s.trim()).filter((s:string) => s.length > 0) }
    },
    clientCertificatePublicKeySha256: {
      get(): string { return this.inTls.client_certificate_public_key_sha256?.join('\n') ?? '' },
      set(v:string) { this.inTls.client_certificate_public_key_sha256 = v.split(/[\n,]/).map((s:string) => s.trim()).filter((s:string) => s.length > 0) }
    }
  },
  watch: {
    visible(v) {
      if (v) {
        this.updateData(this.$props.id)
      }
    },
  },
  components: { CoreOptionsEditor, SettingInfo, AcmeVue, EchVue }
}
</script>
