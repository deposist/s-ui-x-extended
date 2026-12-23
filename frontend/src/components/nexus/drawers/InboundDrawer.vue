<template>
  <entity-drawer
    :dirty="dirty"
    :loading="loading"
    :model-value="visible"
    :save-disabled="!validate"
    :save-disabled-reason="saveBlockedReason"
    :saving="loading"
    :title="$t('actions.' + title) + ' ' + $t('objects.inbound')"
    :width="720"
    @close="closeModal"
    @save="saveChanges"
  >
    <form-section icon="lucide:zap" :title="$t('form.sections.basic')">
      <v-row>
        <v-col cols="12" sm="6">
          <v-select
            hide-details
            :items="inTypeItems"
            :label="$t('type')"
            v-model="inbound.type"
            @update:modelValue="changeType">
            <template #append-inner>
              <SettingInfo v-if="fieldHint('type')" :text="fieldHint('type')" />
            </template>
          </v-select>
        </v-col>
        <v-col cols="12" sm="6">
          <v-text-field v-model="inbound.tag" :label="$t('objects.tag')" hide-details :error="isBlankIdentity(inbound.tag)">
            <template #append-inner>
              <SettingInfo v-if="fieldHint('tag')" :text="fieldHint('tag')" />
            </template>
          </v-text-field>
        </v-col>
        <v-col cols="12" v-if="showInboundRecommendedPreset">
          <v-btn
            color="primary"
            prepend-icon="mdi-star-plus"
            variant="tonal"
            @click="applyCurrentInboundRecommendations">
            {{ $t('types.inbound.recommendedPreset') }}
          </v-btn>
        </v-col>
        <v-col cols="12" v-if="showInboundProtocolNote">
          <v-alert type="info" variant="tonal" density="compact">
            {{ fieldHint('protocol_note') }}
          </v-alert>
        </v-col>
      </v-row>
      <DomainResolver
        v-if="[inTypes.SOCKS, inTypes.HTTP, inTypes.Mixed].includes(inbound.type)"
        :data="inbound"
        field="domain_resolver"
        :label="$t('singbox.inboundDomainResolver')" />
    </form-section>

    <form-section icon="lucide:sliders-horizontal" :title="$t('form.sections.configuration')">
      <v-tabs
        v-if="HasInData.includes(inbound.type)"
        v-model="side"
        density="compact"
        fixed-tabs
        align-tabs="center"
      >
        <v-tab value="s">{{ $t('in.sSide') }}</v-tab>
        <v-tab value="c">{{ $t('in.cSide') }}</v-tab>
      </v-tabs>
      <v-window v-model="side" style="margin-top: 10px;">
        <v-window-item value="s">
          <Listen :data="inbound" :inTags="inTags" :field-hints="currentFieldHints" v-if="!noListenInboundTypes.includes(inbound.type)" />
          <Direct v-if="inbound.type == inTypes.Direct" :data="inbound" :field-hints="currentFieldHints" />
          <Socks v-if="inbound.type == inTypes.SOCKS" direction="in" :data="inbound" :field-hints="currentFieldHints" />
          <Http v-if="inbound.type == inTypes.HTTP" direction="in" :data="inbound" :field-hints="currentFieldHints" />
          <Mixed v-if="inbound.type == inTypes.Mixed" :data="inbound" :field-hints="currentFieldHints" />
          <Shadowsocks v-if="inbound.type == inTypes.Shadowsocks" direction="in" :data="inbound" :field-hints="currentFieldHints" />
          <Hysteria v-if="inbound.type == inTypes.Hysteria" direction="in" :data="inbound" :field-hints="currentFieldHints" />
          <Hysteria2 v-if="inbound.type == inTypes.Hysteria2" direction="in" :data="inbound" :field-hints="currentFieldHints" />
          <Naive v-if="inbound.type == inTypes.Naive" direction="in" :data="inbound" :field-hints="currentFieldHints" />
          <Trojan v-if="inbound.type == inTypes.Trojan" direction="in" :data="inbound" :field-hints="currentFieldHints" />
          <ShadowTls v-if="inbound.type == inTypes.ShadowTLS" direction="in" :data="inbound" :field-hints="currentFieldHints" />
          <Tuic v-if="inbound.type == inTypes.TUIC" direction="in" :data="inbound" :field-hints="currentFieldHints" />
          <Tun v-if="inbound.type == inTypes.Tun" :data="inbound" :field-hints="currentFieldHints" />
          <AnyTls v-if="inbound.type == inTypes.AnyTls" :data="inbound" direction="in" :field-hints="currentFieldHints" />
          <Redirect v-if="inbound.type == inTypes.Redirect" :data="inbound" />
          <Cloudflared v-if="inbound.type == inTypes.Cloudflared" :data="inbound" :field-hints="currentFieldHints" />
          <TProxy v-if="inbound.type == inTypes.TProxy" :inbound="inbound" :field-hints="currentFieldHints" />
          <VlessInbound v-if="inbound.type == inTypes.VLESS" :data="inbound" :mode="id == 0 ? 'create' : 'edit'" :field-hints="currentFieldHints" />
          <Vmess v-if="inbound.type == inTypes.VMess" direction="in" :data="inbound" :field-hints="currentFieldHints" />
          <Mieru v-if="inbound.type == inTypes.Mieru" direction="in" :data="inbound" :field-hints="currentFieldHints" />
          <Sudoku v-if="inbound.type == inTypes.Sudoku" direction="in" :data="inbound" :field-hints="currentFieldHints" />
          <TrustTunnel v-if="inbound.type == inTypes.TrustTunnel" direction="in" :data="inbound" :field-hints="currentFieldHints" />
          <SshInbound v-if="inbound.type == inTypes.SSH" :data="inbound" :field-hints="currentFieldHints" />
          <Snell v-if="inbound.type == inTypes.Snell" :data="inbound" inbound />
          <MTProxy v-if="inbound.type == inTypes.MTProxy" :data="inbound" :field-hints="currentFieldHints" />
          <Call v-if="inbound.type == inTypes.Call" direction="in" :data="inbound" :field-hints="currentFieldHints" />
          <BondInbound v-if="inbound.type == inTypes.Bond" :data="inbound" :inTags="inTags" />
          <CoreFailoverInbound v-if="inbound.type == inTypes.CoreFailover" :data="inbound" :inTags="inTags" />
          <Transport v-if="Object.hasOwn(inbound,'transport') && inbound.type != inTypes.Mieru" :data="inbound" :field-hints="currentFieldHints" />
          <Users v-if="hasUser" :clients="clients" :data="initUsers" :field-hints="currentFieldHints" />
          <InTls v-if="HasTls.includes(inbound.type)"  :inbound="inbound" :tlsConfigs="tlsConfigs" :tls_id="inbound.tls_id" :field-hints="currentFieldHints" :allowed-template-kinds="allowedTlsTemplateKinds" />
          <Multiplex v-if="MuxAvailable.includes(inbound.type)" direction="in" :data="inbound" :field-hints="currentFieldHints" />
          <CoreOptionsEditor v-model="inbound" scope="Inbound" />
        </v-window-item>
        <v-window-item value="c">
          <OutJsonVue v-if="inbound.out_json" :inData="inbound" :type="inbound.type" :field-hints="currentFieldHints" />
          <Multiplex v-if="Object.hasOwn(inbound,'multiplex')" direction="out" :data="inbound.out_json" :field-hints="currentFieldHints" />
          <Dial v-if="inbound.out_json" :dial="inbound.out_json" mode="client" :field-hints="currentFieldHints" />
          <v-card>
            <v-card-text>
              <v-card-subtitle class="d-flex align-center ga-1">{{ $t('in.multiDomain') }}
                <SettingInfo v-if="fieldHint('multi_domain')" :text="fieldHint('multi_domain')" />
                <v-chip color="primary" density="compact" variant="elevated" @click="add_addr"><v-icon icon="mdi-plus" /></v-chip>
              </v-card-subtitle>
              <template v-for="addr,index in inbound.addrs">
                {{ $t('in.addr') }} #{{ (index+1) }} <v-icon icon="mdi-delete" color="error" @click="inbound.addrs?.splice(index,1)" />
                <v-divider></v-divider>
                <AddrVue :addr="addr" :hasTls="HasTls.includes(inbound.type)" :field-hints="currentFieldHints" />
              </template>
            </v-card-text>
          </v-card>
        </v-window-item>
      </v-window>
    </form-section>
  </entity-drawer>
</template>

<script lang="ts">
import CoreOptionsEditor from '@/components/CoreOptionsEditor.vue'
import { xhttpError } from '@/components/transports/xhttp'
import { callError } from '@/utils/callOptions'
import { InTypes, createInbound, Addr, ShadowTLS } from '@/types/inbounds'
import {inboundAssignable, HasInData, HasTls, MuxAvailable, OnlyTLS, noListenInboundTypes } from '@/types/capabilities'
import RandomUtil from '@/plugins/randomUtil'
import Dial from '@/components/Dial.vue'
import DomainResolver from '@/components/DomainResolver.vue'
import Listen from '@/components/Listen.vue'
import Direct from '@/components/protocols/Direct.vue'
import Users from '@/components/Users.vue'
import Shadowsocks from '@/components/protocols/Shadowsocks.vue'
import Hysteria from '@/components/protocols/Hysteria.vue'
import Hysteria2 from '@/components/protocols/Hysteria2.vue'
import Naive from '@/components/protocols/Naive.vue'
import ShadowTls from '@/components/protocols/ShadowTls.vue'
import Tuic from '@/components/protocols/Tuic.vue'
import Tun from '@/components/protocols/Tun.vue'
import Trojan from '@/components/protocols/Trojan.vue'
import AnyTls from '@/components/protocols/AnyTls.vue'
import VlessInbound from '@/components/protocols/VlessInbound.vue'
import Mieru from '@/components/protocols/Mieru.vue'
import Sudoku from '@/components/protocols/Sudoku.vue'
import TrustTunnel from '@/components/protocols/TrustTunnel.vue'
import SshInbound from '@/components/protocols/SshInbound.vue'
import Snell from '@/components/protocols/Snell.vue'
import MTProxy from '@/components/protocols/MTProxy.vue'
import Call from '@/components/protocols/Call.vue'
import BondInbound from '@/components/protocols/BondInbound.vue'
import CoreFailoverInbound from '@/components/protocols/CoreFailoverInbound.vue'
import Vmess from '@/components/protocols/Vmess.vue'
import Socks from '@/components/protocols/Socks.vue'
import Http from '@/components/protocols/Http.vue'
import Mixed from '@/components/protocols/Mixed.vue'
import Redirect from '@/components/protocols/Redirect.vue'
import Cloudflared from '@/components/protocols/Cloudflared.vue'
import InTls from '@/components/tls/InTLS.vue'
import TProxy from '@/components/protocols/TProxy.vue'
import Multiplex from '@/components/Multiplex.vue'
import Transport from '@/components/Transport.vue'
import AddrVue from '@/components/Addr.vue'
import OutJsonVue from '@/components/OutJson.vue'
import HttpUtils from '@/plugins/httputil'
import { capabilityRows, capabilityTypeItems, type CapabilityRow } from '@/utils/capabilityTypeItems'
import Data from '@/store/modules/data'
import { push } from 'notivue'
import EntityDrawer from './EntityDrawer.vue'
import FormSection from './FormSection.vue'
import SettingInfo from '@/components/SettingInfo.vue'
import { applyInboundRecommendedValues, hasInboundRecommendedPreset, inboundFieldHintsForType } from '@/utils/defaultRecommendations'
import { inboundAllowedTlsTemplateKinds, isInboundTlsTemplateCompatible } from '@/utils/tlsCompatibility'
import { isBlankIdentity } from '@/utils/entityIdentity'
export default {
  // The drawer is driven explicitly by the `visible` prop (the parent passes it
  // alongside v-model); inheritAttrs:false stops the v-model's modelValue from
  // also falling through onto the EntityDrawer root and double-binding it.
  inheritAttrs: false,
  props: ['visible', 'id', 'inTags', 'tlsConfigs', 'initialProtocol'],
  emits: ['close'],
  data() {
    return {
      inbound: createInbound("direct",{ id:0, "tag": "" }),
      title: "add",
      loading: false,
      loadGeneration: 0,
      loadFailed: false,
      // Availability rows from /api/capabilities: types not compiled into this
      // binary or not implemented on this platform stay visible but disabled.
      capabilityRows: <CapabilityRow[]>[],
      side: "s",
      snapshot: "",
      snapshotInitUsers: "",
      inTypes: InTypes,
      // Capability lists are generated from core/capabilities/protocols.json by
      // scripts/gen-capabilities.cjs (shared source of truth with the Go backend).
      inboundAssignable,
      initUsers: {
        model: 'none',
        values: <any>[],
      },
      HasInData,
      // Inbound types whose options carry no ListenOptions (manifest-derived).
      noListenInboundTypes,
      HasTls,
      MuxAvailable,
      OnlyTLS,
      editHadOutJson: true,
    }
  },
  methods: {
    // Exposed so the tag field's error state uses the same blank rule as Save.
    isBlankIdentity,
    async loadData(id: number) {
      const generation = ++this.loadGeneration
      this.loading = true
      this.loadFailed = false
      try {
        const inboundArray = await Data().loadInbounds([id])
        if (generation !== this.loadGeneration) return
        if (!inboundArray[0]) {
          this.loadFailed = true
          push.error({ message: this.$t('error.invalidData') })
          return
        }
        this.inbound = inboundArray[0]
        this.editHadOutJson = this.inbound.out_json != null
        this.snapshot = JSON.stringify(this.inbound); this.snapshotInitUsers = JSON.stringify(this.initUsers)
      } finally {
        if (generation === this.loadGeneration) this.loading = false
      }
    },
    updateData(id: number) {
      this.loadGeneration++
      this.loadFailed = false
      if (id > 0) {
        this.loadData(id)
        this.title = "edit"
      }
      else {
        const port = RandomUtil.randomIntRange(10000, 60000)
        const protocol = this.initialProtocol === 'vless' ? 'vless' : 'direct'
        this.inbound = createInbound(protocol, { id: 0, tag: protocol + "-" + port, listen: "::", listen_port: port })
        if (this.HasInData.includes(this.inbound.type)){
          this.inbound.addrs = []
          this.inbound.out_json = {}
        } else {
          delete this.inbound.addrs
          delete this.inbound.out_json
        }
        this.title = "add"
        this.loading = false
        this.snapshot = JSON.stringify(this.inbound); this.snapshotInitUsers = JSON.stringify(this.initUsers)
      }
      this.side = "s"
      this.initUsers = {
        model: 'none',
        values: [],
      }
    },
    fieldHint(key: string): string {
      const hintKey = (this.currentFieldHints as Record<string, string>)[key]
      if (!hintKey) return ''
      const translated = this.$t(hintKey)
      return translated === hintKey ? '' : translated
    },
    applyCurrentInboundRecommendations() {
      applyInboundRecommendedValues(this.inbound)
    },
    changeType() {
      const listenPort = this.inbound.listen_port || RandomUtil.randomIntRange(10000, 60000)
      // Tag change only in add inbound
      const tag = this.$props.id > 0 ? this.inbound.tag : this.inbound.type + "-" + listenPort
      // Use previous data, except the inbound types that have no listener fields
      // (manifest-driven: call/cloudflared/tun options carry no ListenOptions).
      const prevConfig: any = { id: this.inbound.id, tag: tag }
      const hasListen = !noListenInboundTypes.includes(this.inbound.type)
      if (hasListen) {
        prevConfig.listen_port = listenPort
        if (this.inbound.listen != null) prevConfig.listen = this.inbound.listen
        else if (this.$props.id == 0) prevConfig.listen = "::"
      }
      this.inbound = createInbound(this.inbound.type, prevConfig)
      if (this.HasInData.includes(this.inbound.type)){
        this.inbound.addrs = []
        this.inbound.out_json = {}
      } else {
        delete this.inbound.addrs
        delete this.inbound.out_json
      }
      this.side = "s"
    },
    add_addr() {
      this.inbound.addrs?.push(<Addr>{ server: location.hostname, server_port: this.inbound.listen_port })
    },
    closeModal() {
      this.updateData(0) // reset
      this.$emit('close')
    },
    async saveChanges() {
      // Guard against double-submit (button is also :disabled while loading).
      if (!this.$props.visible || this.loading || this.loadFailed) return
      // check duplicate tag
      const isDuplicatedTag = Data().checkTag("inbound", this.inbound.id, this.inbound.tag)
      if (isDuplicatedTag) return

      // save data
      this.loading = true
      try {
        let clientIds = []
        if (this.hasUser) {
          switch (this.initUsers.model) {
            case 'all':
              clientIds = this.clients.map((c:any) => c.id)
              break
            case 'group':
              clientIds = this.clients.filter((c:any) => this.initUsers.values.includes(c.group)).map((c:any) => c.id)
              break
            case 'client':
              clientIds = this.initUsers.values
          }
        }
        const saveData = JSON.parse(JSON.stringify(this.inbound))
        if (this.$props.id > 0 && !this.editHadOutJson && saveData.out_json && Object.keys(saveData.out_json).length === 0) delete saveData.out_json
        const success = await Data().save("inbounds", this.$props.id == 0 ? "new" : "edit", saveData, clientIds)
        if (success) this.closeModal()
      } finally {
        this.loading = false
      }
    },
  },
  async created() {
    // Best-effort: gate types this build cannot run. Failure (e.g. older backend
    // without the section) leaves every type available.
    try {
      const resp = await HttpUtils.get('api/capabilities')
      this.capabilityRows = capabilityRows(resp?.obj?.inbounds)
    } catch { /* capabilities endpoint optional */ }
  },
  computed: {
    inTypeItems() {
      return capabilityTypeItems(this.inTypes, this.capabilityRows)
    },
    dirty(): boolean {
      return this.snapshot !== "" && (JSON.stringify(this.inbound) !== this.snapshot || JSON.stringify(this.initUsers) !== this.snapshotInitUsers)
    },
    // Single source of truth for "why can't I save?": validate() is derived from
    // it so the footer message can never drift out of sync with the disabled
    // button. Empty string means the form is valid.
    saveBlockedReason(): string {
      if (this.loadFailed) return this.$t('error.invalidData')
      if (this.inbound == undefined) return this.$t('error.invalidData')
      const transportIssue = xhttpError((this.inbound as Record<string, any>).transport)
      if (transportIssue) return this.$t('transport.' + transportIssue)
      if (this.inbound.type === InTypes.Call) {
        const issue = callError(this.inbound as Record<string, any>, 'in')
        if (issue) return this.$t('types.call.' + issue)
      }
      if (isBlankIdentity(this.inbound.tag)) return this.$t('form.cannotSave.tagRequired')
      // Tun has no listen_port; only range-check when the field is in use.
      if (this.inbound.listen_port != null && (this.inbound.listen_port > 65535 || this.inbound.listen_port < 1)) {
        return this.$t('form.cannotSave.portRange')
      }
      if (this.OnlyTLS.includes(this.inbound.type) && !this.inbound.tls_id) return this.$t('form.cannotSave.tlsRequired')
      if (!this.selectedTlsTemplateCompatible) return this.$t('form.cannotSave.tlsIncompatible')
      return ''
    },
    validate(): boolean {
      return this.saveBlockedReason === ''
    },
    clients() {
      return Data().clients?? []
    },
    allowedTlsTemplateKinds() {
      return inboundAllowedTlsTemplateKinds(this.inbound.type)
    },
    currentFieldHints(): Record<string, string> {
      return inboundFieldHintsForType(this.inbound.type)
    },
    showInboundRecommendedPreset(): boolean {
      return this.$props.id == 0 && hasInboundRecommendedPreset(this.inbound.type)
    },
    showInboundProtocolNote(): boolean {
      return this.$props.id == 0 && this.inbound.type !== InTypes.VLESS && !hasInboundRecommendedPreset(this.inbound.type) && Boolean(this.fieldHint('protocol_note'))
    },
    selectedTlsTemplateCompatible(): boolean {
      if (!this.inbound?.tls_id) return true
      const selected = (this.$props.tlsConfigs ?? []).find((tlsConfig: any) => tlsConfig.id === this.inbound.tls_id)
      return selected == null || isInboundTlsTemplateCompatible(this.inbound.type, selected)
    },
    hasUser() {
      if (this.inbound.type === InTypes.Snell && (this.inbound as any).snell_psk_only) return false
      if (this.$props.id > 0) return false
      if (!this.inboundAssignable.includes(this.inbound.type)) return false
      if (this.inbound.type == InTypes.ShadowTLS && (<ShadowTLS>this.inbound).version < 3 ) return false
      if ((<any>this.inbound).managed) return false
      return true
    },
  },
  watch: {
    visible: {
      immediate: true,
      handler(newValue) {
        if (newValue) {
          this.loading = true
          this.updateData(this.$props.id)
        }
      },
    },
  },
  components: { CoreOptionsEditor,
    EntityDrawer, FormSection, SettingInfo,
    Listen, InTls, Hysteria2, Naive, Direct, Shadowsocks,
    Users, Hysteria, ShadowTls, TProxy, Multiplex, Tuic, Tun,
    Trojan, AnyTls, Transport, AddrVue, OutJsonVue, Dial, DomainResolver,
    VlessInbound, Mieru, Sudoku, TrustTunnel, SshInbound, Snell, MTProxy, Call, BondInbound, CoreFailoverInbound,
    Vmess, Socks, Http, Mixed, Redirect, Cloudflared }
}
</script>
