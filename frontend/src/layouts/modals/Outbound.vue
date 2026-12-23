<template>
  <v-dialog transition="dialog-bottom-transition" width="800">
    <v-card class="rounded-lg">
      <v-card-title>
        {{ $t('actions.' + title) + " " + $t('objects.outbound') }}
      </v-card-title>
      <v-divider></v-divider>
      <v-card-text style="padding: 0 16px; overflow-y: scroll;">
        <v-container style="padding: 0;">
          <v-tabs
            v-model="tab"
            align-tabs="center"
          >
            <v-tab value="t1">{{ $t('client.basics') }}</v-tab>
            <v-tab value="t2">{{ $t('client.external') }}</v-tab>
          </v-tabs>
          <v-window v-model="tab">
            <v-window-item value="t1">
              <v-row>
                <v-col cols="12" sm="6" md="4">
                  <v-select
                  hide-details
                  :label="$t('type')"
                  :items="outTypeItems"
                  v-model="outbound.type"
                  @update:modelValue="changeType">
                    <template #append-inner>
                      <SettingInfo v-if="fieldHint('type')" :text="fieldHint('type')" />
                    </template>
                  </v-select>
                </v-col>
                <v-col cols="12" sm="6" md="4">
                  <v-text-field v-model="outbound.tag" :label="$t('objects.tag')" hide-details>
                    <template #append-inner>
                      <SettingInfo v-if="fieldHint('tag')" :text="fieldHint('tag')" />
                    </template>
                  </v-text-field>
                </v-col>
                <v-col cols="12" v-if="showOutboundRecommendedPreset">
                  <v-btn
                    color="primary"
                    prepend-icon="mdi-star-plus"
                    variant="tonal"
                    @click="applyCurrentOutboundRecommendations">
                    {{ $t('types.outbound.recommendedPreset') }}
                  </v-btn>
                </v-col>
              </v-row>
              <v-row v-if="!NoServer.includes(outbound.type)">
                <v-col cols="12" sm="6" md="4">
                  <v-text-field
                  :label="$t('out.addr')"
                  hide-details
                  v-model="outbound.server">
                    <template #append-inner>
                      <SettingInfo v-if="fieldHint('server')" :text="fieldHint('server')" />
                    </template>
                  </v-text-field>
                </v-col>
                <v-col cols="12" sm="6" md="4">
                  <v-text-field
                  :label="$t('out.port')"
                  type="number"
                  min="0"
                  hide-details
                  v-model.number="outbound.server_port">
                    <template #append-inner>
                      <SettingInfo v-if="fieldHint('server_port')" :text="fieldHint('server_port')" />
                    </template>
                  </v-text-field>
                </v-col>
              </v-row>
              <Socks v-if="outbound.type == outTypes.SOCKS" :data="outbound" />
              <Http v-if="outbound.type == outTypes.HTTP" :data="outbound" />
              <Shadowsocks v-if="outbound.type == outTypes.Shadowsocks" direction="out" :data="outbound" :field-hints="currentFieldHints" />
              <Vmess v-if="outbound.type == outTypes.VMess" :data="outbound" :field-hints="currentFieldHints" />
              <Trojan v-if="outbound.type == outTypes.Trojan" direction="out" :data="outbound" :field-hints="currentFieldHints" />
              <Hysteria v-if="outbound.type == outTypes.Hysteria" direction="out" :data="outbound" :field-hints="currentFieldHints" />
              <Naive v-if="outbound.type == outTypes.Naive" direction="out" :data="outbound" :field-hints="currentFieldHints" />
              <ShadowTls v-if="outbound.type == outTypes.ShadowTLS" :data="outbound" :field-hints="currentFieldHints" />
              <Vless v-if="outbound.type == outTypes.VLESS" :data="outbound" :field-hints="currentFieldHints" />
              <Tuic v-if="outbound.type == outTypes.TUIC" direction="out" :data="outbound" :field-hints="currentFieldHints" />
              <Hysteria2 v-if="outbound.type == outTypes.Hysteria2" direction="out" :data="outbound" :field-hints="currentFieldHints" />
              <AnyTls v-if="outbound.type == outTypes.AnyTls" :data="outbound" direction="out" :field-hints="currentFieldHints" />
              <Tor v-if="outbound.type == outTypes.Tor" :data="outbound" />
              <Ssh v-if="outbound.type == outTypes.SSH" :data="outbound" :field-hints="currentFieldHints" />
              <Mieru v-if="outbound.type == outTypes.Mieru" direction="out" :data="outbound" :field-hints="currentFieldHints" />
              <Sudoku v-if="outbound.type == outTypes.Sudoku" direction="out" :data="outbound" :field-hints="currentFieldHints" />
              <TrustTunnel v-if="outbound.type == outTypes.TrustTunnel" direction="out" :data="outbound" :field-hints="currentFieldHints" />
              <Call v-if="outbound.type == outTypes.Call" direction="out" :data="outbound" :field-hints="currentFieldHints" />
              <Masque v-if="outbound.type == outTypes.MASQUE" :data="outbound" />
              <Snell v-if="outbound.type == outTypes.Snell" :data="outbound" />
              <Bridge v-if="outbound.type == outTypes.Bridge" :data="outbound" />
              <Parser v-if="outbound.type == outTypes.Parser" :data="outbound" />
              <Selector v-if="outbound.type == outTypes.Selector" :data="outbound" :tags="tags" />
              <UrlTest v-if="outbound.type == outTypes.URLTest" :data="outbound" :tags="tags" />
              <Bond v-if="outbound.type == outTypes.Bond" :data="outbound" />
              <Failover v-if="outbound.type == outTypes.Failover" :data="outbound" />
              <Subscription v-if="outbound.type == outTypes.Subscription" :data="outbound" @validity="subscriptionValid = $event" />
              <Block v-if="outbound.type == outTypes.Block" :data="outbound" />
              <CoreFailover v-if="outbound.type == outTypes.CoreFailover" :data="outbound" :tags="tags" />
              <Fallback v-if="outbound.type == outTypes.Fallback" :data="outbound" :tags="tags" />
              <BandwidthLimiter v-if="outbound.type == outTypes.BandwidthLimiter" :data="outbound" :tags="tags" />
              <ConnectionLimiter v-if="outbound.type == outTypes.ConnectionLimiter" :data="outbound" :tags="tags" />
              <TrafficLimiter v-if="outbound.type == outTypes.TrafficLimiter" :data="outbound" :tags="tags" />
              <RateLimiter v-if="outbound.type == outTypes.RateLimiter" :data="outbound" :tags="tags" />

              <Transport v-if="Object.hasOwn(outbound,'transport') && outbound.type != outTypes.Mieru" :data="outbound" :field-hints="currentFieldHints" />
              <OutTLS v-if="Object.hasOwn(outbound,'tls') && ![outTypes.MASQUE].includes(outbound.type)" :outbound="outbound" :field-hints="currentFieldHints" />
              <Multiplex v-if="Object.hasOwn(outbound,'multiplex') && outbound.type != outTypes.TrustTunnel" direction="out" :data="outbound" :field-hints="currentFieldHints" />
              <Dial v-if="!NoDial.includes(outbound.type)" :dial="outbound" :field-hints="currentFieldHints" />
              <CoreOptionsEditor v-model="outbound" scope="Outbound" />
            </v-window-item>
            <v-window-item value="t2">
              <v-row>
                <v-col cols="12">
                  <v-text-field v-model="link" :label="$t('client.external')" hide-details />
                </v-col>
                <v-col cols="12" align="center">
                  <v-btn hide-details variant="tonal" :loading="loading" @click="linkConvert">{{ $t('submit') }}</v-btn>
                </v-col>
              </v-row>
            </v-window-item>
          </v-window>
        </v-container>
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
          :disabled="loading || invalidTransport || invalidCall || (outbound.type === outTypes.Subscription && !subscriptionValid)"
          @click="saveChanges"
        >
          {{ $t('actions.save') }}
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script lang="ts">
import { xhttpError } from '@/components/transports/xhttp'
import { callError } from '@/utils/callOptions'
import { OutTypes, createOutbound } from '@/types/outbounds'
import RandomUtil from '@/plugins/randomUtil'
import CoreOptionsEditor from '@/components/CoreOptionsEditor.vue'
import Dial from '@/components/Dial.vue'
import Multiplex from '@/components/Multiplex.vue'
import Transport from '@/components/Transport.vue'
import OutTLS from '@/components/tls/OutTLS.vue'
import Direct from '@/components/protocols/Direct.vue'
import Socks from '@/components/protocols/Socks.vue'
import Http from '@/components/protocols/Http.vue'
import Shadowsocks from '@/components/protocols/Shadowsocks.vue'
import Vmess from '@/components/protocols/Vmess.vue'
import Trojan from '@/components/protocols/Trojan.vue'
import Wireguard from '@/components/protocols/Wireguard.vue'
import Hysteria from '@/components/protocols/Hysteria.vue'
import Naive from '@/components/protocols/Naive.vue'
import ShadowTls from '@/components/protocols/OutShadowTls.vue'
import Vless from '@/components/protocols/Vless.vue'
import Tuic from '@/components/protocols/Tuic.vue'
import Hysteria2 from '@/components/protocols/Hysteria2.vue'
import Tor from '@/components/protocols/Tor.vue'
import Ssh from '@/components/protocols/Ssh.vue'
import Mieru from '@/components/protocols/Mieru.vue'
import Sudoku from '@/components/protocols/Sudoku.vue'
import TrustTunnel from '@/components/protocols/TrustTunnel.vue'
import Masque from '@/components/protocols/Masque.vue'
import Call from '@/components/protocols/Call.vue'
import Parser from '@/components/protocols/Parser.vue'
import Snell from '@/components/protocols/Snell.vue'
import Bridge from '@/components/protocols/Bridge.vue'
import Selector from '@/components/protocols/Selector.vue'
import UrlTest from '@/components/protocols/UrlTest.vue'
import Bond from '@/components/protocols/Bond.vue'
import Failover from '@/components/protocols/Failover.vue'
import Subscription from '@/components/protocols/Subscription.vue'
import Block from '@/components/protocols/Block.vue'
import CoreFailover from '@/components/protocols/CoreFailover.vue'
import Fallback from '@/components/protocols/Fallback.vue'
import BandwidthLimiter from '@/components/protocols/BandwidthLimiter.vue'
import ConnectionLimiter from '@/components/protocols/ConnectionLimiter.vue'
import TrafficLimiter from '@/components/protocols/TrafficLimiter.vue'
import RateLimiter from '@/components/protocols/RateLimiter.vue'
import { capabilityRows, capabilityTypeItems, unavailableReason, type CapabilityRow } from '@/utils/capabilityTypeItems'
import HttpUtils from '@/plugins/httputil'
import AnyTls from '@/components/protocols/AnyTls.vue'
import Data from '@/store/modules/data'
import SettingInfo from '@/components/SettingInfo.vue'
import { applyOutboundRecommendedValues, hasOutboundRecommendedPreset, outboundFieldHintsForType } from '@/utils/defaultRecommendations'
export default {
  props: ['visible', 'data', 'id', 'tags'],
  emits: ['close'],
  data() {
    return {
      outbound: createOutbound("direct",{ "tag": "" }),
      title: "add",
      tab: "t1",
      link: "",
      loading: false,
      subscriptionValid: false,
      outTypes: OutTypes,
      capabilityRows: <CapabilityRow[]>[],
      NoDial: [OutTypes.Subscription, OutTypes.Selector, OutTypes.URLTest, OutTypes.Bond, OutTypes.Failover, OutTypes.Block, OutTypes.CoreFailover, OutTypes.Fallback, OutTypes.BandwidthLimiter, OutTypes.ConnectionLimiter, OutTypes.TrafficLimiter, OutTypes.RateLimiter, OutTypes.Bridge],
      // Call has no server/server_port in the core schema (it joins a room via
      // join_link); the generic fields poisoned saved configs with an unknown
      // "server" key that the core rejects, leaving it crash-looping. Bridge is
      // a local interface bridge with no remote endpoint either.
      NoServer: [OutTypes.Subscription, OutTypes.Direct, OutTypes.Selector, OutTypes.URLTest, OutTypes.Tor, OutTypes.MASQUE, OutTypes.Parser, OutTypes.Bond, OutTypes.Failover, OutTypes.Block, OutTypes.CoreFailover, OutTypes.Fallback, OutTypes.BandwidthLimiter, OutTypes.ConnectionLimiter, OutTypes.TrafficLimiter, OutTypes.RateLimiter, OutTypes.Call, OutTypes.Bridge],
    }
  },
  async mounted() {
    // Query the capabilities API for unavailable outbound types (build-tag
    // not compiled into this binary). A missing or older endpoint (no
    // outbounds field) leaves every type available.
    try {
      const resp = await HttpUtils.get('api/capabilities')
      if (resp.success) {
        this.capabilityRows = capabilityRows(resp.obj?.outbounds)
      }
    } catch { /* capabilities endpoint optional */ }
  },
  methods: {
    updateData(id: number) {
      if (id > 0) {
        const newData = JSON.parse(this.$props.data)
        this.outbound = newData
        this.title = "edit"
      }
      else {
        this.outbound = createOutbound("direct",{ tag: "direct-" + RandomUtil.randomSeq(3) })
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
    applyCurrentOutboundRecommendations() {
      applyOutboundRecommendedValues(this.outbound)
    },
    changeType() {
      // Tag change only in add outbound
      const tag = this.$props.id > 0 ? this.outbound.tag : this.outbound.type + "-" + RandomUtil.randomSeq(3)
      // Use previous data
      const prevConfig = { id: this.outbound.id, tag }
      this.outbound = createOutbound(this.outbound.type, prevConfig)
    },
    closeModal() {
      this.updateData(0) // reset
      this.$emit('close')
    },
    async saveChanges() {
      // Guard against double-submit (button is also :disabled while loading).
      if (!this.$props.visible || this.loading) return
      if (this.invalidTransport || this.invalidCall || (this.outbound.type === OutTypes.Subscription && !this.subscriptionValid)) return
      // check duplicate tag
      const isDuplicatedTag = Data().checkTag("outbound",this.$props.id, this.outbound.tag)
      if (isDuplicatedTag) return

      // save data
      this.loading = true
      try {
        const success = await Data().save("outbounds", this.$props.id == 0 ? "new" : "edit", this.outbound)
        if (success) this.closeModal()
      } finally {
        this.loading = false
      }
    },
    async linkConvert() {
      if (this.link.length>0){
        this.loading = true
        const msg = await HttpUtils.post('api/linkConvert', { link: this.link })
        this.loading = false
        if (msg.success) {
          this.outbound = msg.obj
          if (this.$props.id > 0) this.outbound.id = this.$props.id
          this.tab = "t1"
          this.link = ""
        }
      }
    }
  },
  computed: {
    invalidTransport(): boolean {
      return !!xhttpError((this.outbound as Record<string, any>).transport)
    },
    invalidCall(): boolean {
      return this.outbound.type === OutTypes.Call && !!callError(this.outbound as Record<string, any>, 'out')
    },
    outTypeItems() {
      return capabilityTypeItems(this.outTypes, this.capabilityRows).map(item => item.value === OutTypes.Subscription ? { ...item, title: this.$t('subscriptionOutbound.name') } : item)
    },
    currentFieldHints(): Record<string, string> {
      return outboundFieldHintsForType(this.outbound.type)
    },
    showOutboundRecommendedPreset(): boolean {
      return this.$props.id == 0 && hasOutboundRecommendedPreset(this.outbound.type) && !unavailableReason(this.capabilityRows, this.outbound.type)
    },
  },
  watch: {
    visible(newValue) {
      if (newValue) {
        this.updateData(this.$props.id)
      }
    },
  },
  components: { CoreOptionsEditor, Subscription, SettingInfo, Dial, Multiplex, Transport, OutTLS,
    Direct, Socks, Http, Shadowsocks, Vmess, Trojan,
    Wireguard, Hysteria, Naive, ShadowTls, Vless, Tuic,
    Hysteria2, AnyTls, Tor, Ssh, Mieru, Sudoku, TrustTunnel, Call, Masque, Parser, Selector, UrlTest, Bond, Failover, Block, CoreFailover, Fallback,
    BandwidthLimiter, ConnectionLimiter, TrafficLimiter, RateLimiter, Snell, Bridge }
}
</script>
