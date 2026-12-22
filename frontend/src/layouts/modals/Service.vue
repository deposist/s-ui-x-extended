<template>
  <v-dialog transition="dialog-bottom-transition" width="800">
    <v-card class="rounded-lg">
      <v-card-title>
        {{ $t('actions.' + title) + " " + $t('objects.service') }}
      </v-card-title>
      <v-divider></v-divider>
      <v-card-text style="padding: 0 16px; overflow-y: scroll;">
        <v-row>
          <v-col cols="12" sm="6" md="4">
            <v-select
            hide-details
            :label="$t('type')"
            :items="srvTypeItems"
            v-model="srv.type"
            @update:modelValue="changeType">
              <template #append-inner>
                <SettingInfo v-if="fieldHint('type')" :text="fieldHint('type')" />
              </template>
            </v-select>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="srv.tag" :label="$t('objects.tag')" hide-details>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('tag')" :text="fieldHint('tag')" />
              </template>
            </v-text-field>
          </v-col>
          <v-col cols="12" v-if="showServiceRecommendedPreset">
            <v-btn
              color="primary"
              prepend-icon="mdi-star-plus"
              variant="tonal"
              @click="applyCurrentServiceRecommendations">
              {{ $t('types.service.recommendedPreset') }}
            </v-btn>
          </v-col>
        </v-row>

        <Controller v-if="[srvTypes.Manager, srvTypes.Node, srvTypes.ManagerAPI, srvTypes.NodeManagerAPI].includes(srv.type)" :key="srv.type" :data="srv" />
        <Listen v-if="serviceListens(srv)" :data="srv" :inTags="inTags" :field-hints="currentFieldHints" />
        <Derp v-if="srv.type == srvTypes.DERP" :data="srv" :inTags="inTags" :tsTags="tsTags" :field-hints="currentFieldHints" />
        <SSMapi v-if="srv.type == srvTypes.SSMAPI" :data="srv" :ssTags="ssTags" :field-hints="currentFieldHints" />
        <OomKiller v-if="srv.type == srvTypes.OOMKiller" :data="srv" :field-hints="currentFieldHints" />
        <ServiceAPI v-if="srv.type == srvTypes.API" :data="srv" :field-hints="currentFieldHints" />
        <HysteriaRealm v-if="srv.type == srvTypes.HysteriaRealm" :data="srv" :field-hints="currentFieldHints" />
      <UsbipServer v-if="srv.type == srvTypes.USBIPServer" :data="srv" :field-hints="currentFieldHints" />
      <UsbipClient v-if="srv.type == srvTypes.USBIPClient" :data="srv" :field-hints="currentFieldHints" />
        <InTLS v-if="serviceListens(srv) && HasTls.includes(srv.type)"  :inbound="srv" :tlsConfigs="tlsConfigs" :tls_id="srv.tls_id" :field-hints="currentFieldHints" />
        <CoreOptionsEditor v-model="srv" scope="Service" />
        <v-alert v-if="controlErrorMessage" density="compact" variant="tonal" color="warning" class="mt-3">{{ controlErrorMessage }}</v-alert>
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
          :disabled="loading || !!controlErrorMessage"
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
import Controller from '@/components/services/Controller.vue'
import { SrvTypes, createSrv, serviceListens, controlError, isControlAPI } from '@/types/services'
import RandomUtil from '@/plugins/randomUtil'
import Listen from '@/components/Listen.vue'
import Derp from '@/components/services/Derp.vue'
import OomKiller from '@/components/services/OomKiller.vue'
import InTLS from '@/components/tls/InTLS.vue'
import SSMapi from '@/components/services/SSMAPI.vue'
import ServiceAPI from '@/components/services/API.vue'
import HysteriaRealm from '@/components/services/HysteriaRealm.vue'
import UsbipServer from '@/components/services/UsbipServer.vue'
import UsbipClient from '@/components/services/UsbipClient.vue'
import Data from '@/store/modules/data'
import { capabilityRows, capabilityTypeItems, unavailableReason, type CapabilityRow } from '@/utils/capabilityTypeItems'
import HttpUtils from '@/plugins/httputil'
import SettingInfo from '@/components/SettingInfo.vue'
import { applyServiceRecommendedValues, hasServiceRecommendedPreset, serviceFieldHintsForType } from '@/utils/defaultRecommendations'
export default {
  props: ['visible', 'data', 'id', 'inTags', 'tsTags', 'ssTags', 'tlsConfigs'],
  emits: ['close'],
  data() {
    return {
      srv: createSrv("derp",{ "tag": "" }),
      title: "add",
      tab: "t1",
      loading: false,
      capabilityRows: <CapabilityRow[]>[],
      srvTypes: SrvTypes,
      HasTls: [SrvTypes.ManagerAPI, SrvTypes.NodeManagerAPI, SrvTypes.DERP, SrvTypes.SSMAPI, SrvTypes.API, SrvTypes.HysteriaRealm],
      serviceListens,
    }
  },
  methods: {
    async updateData(id: number) {
      if (id > 0) {
        const newData = JSON.parse(this.$props.data)
        this.srv = isControlAPI(newData.type) && newData.api_type === 'client'
          ? createSrv(newData.type, newData) : newData
        this.title = "edit"
      }
      else {
        const port = RandomUtil.randomIntRange(10000, 60000)
        const type = unavailableReason(this.capabilityRows, SrvTypes.DERP) ? SrvTypes.API : SrvTypes.DERP
        this.srv = createSrv(type, {
          tag: type + '-' + RandomUtil.randomSeq(3),
          listen: '127.0.0.1',
          listen_port: port,
        })
        this.title = "add"
      }
      this.tab = "t1"
    },
    fieldHint(key: string): string {
      const hintKey = (this.currentFieldHints as Record<string, string>)[key]
      if (!hintKey) return ''
      const translated = this.$t(hintKey)
      return translated === hintKey ? '' : translated
    },
    applyCurrentServiceRecommendations() {
      applyServiceRecommendedValues(this.srv)
    },
    changeType() {
      // Tag change only in add service
      const tag = this.$props.id > 0 ? this.srv.tag : this.srv.type + "-" + RandomUtil.randomSeq(3)
      // Use previous data. The USB/IP server keeps its own loopback default
      // instead of inheriting a previous type's listen address.
      const listenHost = 'listen' in this.srv ? this.srv.listen : undefined
      const listenPortValue = 'listen_port' in this.srv ? this.srv.listen_port : undefined
      const keepListen = listenHost != undefined && ![SrvTypes.USBIPServer, SrvTypes.Profiler, SrvTypes.API, SrvTypes.ManagerAPI, SrvTypes.NodeManagerAPI].includes(this.srv.type as any)
      const prevConfig = !serviceListens(createSrv(this.srv.type))
        ? { id: this.srv.id, tag: tag }
        : { id: this.srv.id, tag: tag, ...(keepListen ? { listen: listenHost, listen_port: listenPortValue } : {}) }
      this.srv = createSrv(this.srv.type, prevConfig)
    },
    closeModal() {
      this.updateData(0) // reset
      this.$emit('close')
    },
    async saveChanges() {
      // Guard against double-submit (button is also :disabled while loading).
      if (!this.$props.visible || this.loading || this.controlErrorMessage) return

      // check duplicate tag
      const isDuplicatedTag = Data().checkTag("service",this.srv.id, this.srv.tag)
      if (isDuplicatedTag) return

      // save data
      this.loading = true
      try {
        const success = await Data().save("services", this.$props.id == 0 ? "new" : "edit", this.srv)
        if (success) this.closeModal()
      } finally {
        this.loading = false
      }
    },
  },
  async created() {
    // Best-effort: gate types not compiled into this build. Failure (e.g. older
    // backend without the section) leaves every type available.
    const resp = await HttpUtils.get('api/capabilities')
    this.capabilityRows = capabilityRows(resp?.obj?.services)
    if (this.$props.visible && !this.$props.id && this.srv.type === SrvTypes.DERP &&
        unavailableReason(this.capabilityRows, this.srv.type)) this.updateData(0)
  },
  computed: {
    controlErrorMessage(): string {
      const unavailable = unavailableReason(this.capabilityRows, this.srv.type)
      if (unavailable) return unavailable
      const error = controlError(this.srv)
      return error ? this.$t('types.control.' + error) : ''
    },
    srvTypeItems() {
      return capabilityTypeItems(this.srvTypes, this.capabilityRows)
    },
    currentFieldHints(): Record<string, string> {
      return serviceFieldHintsForType(this.srv.type)
    },
    showServiceRecommendedPreset(): boolean {
      return this.$props.id == 0 && hasServiceRecommendedPreset(this.srv.type)
    },
  },
  watch: {
    visible(v) {
      if (v) {
        this.updateData(this.$props.id)
      }
    },
  },
  components: { CoreOptionsEditor, Controller, SettingInfo, Listen, InTLS, Derp, OomKiller, SSMapi, ServiceAPI, HysteriaRealm, UsbipServer, UsbipClient },
}
</script>
