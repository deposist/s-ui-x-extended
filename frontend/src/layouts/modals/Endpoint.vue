<template>
  <v-dialog transition="dialog-bottom-transition" width="800">
    <v-card class="rounded-lg">
      <v-card-title>
        {{ $t('actions.' + title) + " " + $t('objects.endpoint') }}
      </v-card-title>
      <v-divider></v-divider>
      <v-card-text style="padding: 0 16px; overflow-y: scroll;">
        <v-row>
          <v-col cols="12" sm="6" md="4">
            <v-select
            hide-details
            :disabled="endpoint.id > 0"
            :label="$t('type')"
            :items="epTypeItems"
            v-model="endpoint.type"
            @update:modelValue="changeType">
              <template #append-inner>
                <SettingInfo v-if="fieldHint('type')" :text="fieldHint('type')" />
              </template>
            </v-select>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="endpoint.tag" :label="$t('objects.tag')" hide-details>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('tag')" :text="fieldHint('tag')" />
              </template>
            </v-text-field>
          </v-col>
          <v-col cols="12" v-if="showEndpointRecommendedPreset">
            <v-btn
              color="primary"
              prepend-icon="mdi-star-plus"
              variant="tonal"
              @click="applyCurrentEndpointRecommendations">
              {{ $t('types.endpoint.recommendedPreset') }}
            </v-btn>
          </v-col>
        </v-row>
        <v-card v-if="endpoint.type == epTypes.Wireguard" border density="compact" color="background" class="mb-2">
          <v-card-subtitle style="padding-top: 8px;">
            {{ $t('types.endpoint.awg.title') }}
            <v-switch
              class="d-inline-block"
              style="vertical-align: middle; margin-left: 8px;"
              color="primary"
              hide-details
              :label="$t('types.endpoint.awg.managed')"
              v-model="awgManagedFlag">
            </v-switch>
          </v-card-subtitle>
          <v-card-text v-if="awgManagedFlag">
            <v-alert type="info" variant="tonal" density="compact" class="mb-3">
              {{ $t('types.endpoint.awg.managedHint') }}
            </v-alert>
            <v-alert v-if="amneziaParamsChanged" type="warning" variant="tonal" density="compact" class="mb-3">
              {{ $t('types.endpoint.awg.obfuscationChangedWarning') }}
            </v-alert>
            <v-row>
              <v-col cols="12" sm="6" md="5">
                <v-text-field v-model="awgPublicEndpoint" :label="$t('types.endpoint.awg.publicEndpoint')" placeholder="vpn.example.com:51820" :error-messages="awgPublicEndpointErrors" hide-details="auto" />
              </v-col>
              <v-col cols="12" sm="6" md="4">
                <v-text-field v-model="awgDns" :label="$t('types.endpoint.awg.dns')" :error-messages="awgDnsErrors" hide-details="auto" />
              </v-col>
              <v-col cols="12" sm="6" md="3">
                <v-text-field v-model.number="awgDefaultDeviceLimit" type="number" min="1" max="100" :label="$t('types.endpoint.awg.defaultDeviceLimit')" hide-details />
              </v-col>
            </v-row>
            <v-row>
              <v-col cols="12" sm="8">
                <v-text-field
                  v-model="awgClientAllowedIPs"
                  :label="$t('types.endpoint.awg.clientAllowedIPs')"
                  placeholder="0.0.0.0/0, ::/0"
                  :error-messages="awgClientAllowedIPsErrors"
                  persistent-hint
                  :hint="$t('types.endpoint.awg.clientAllowedIPsHint')" />
              </v-col>
              <v-col cols="12" sm="4">
                <v-text-field
                  v-model.number="awgClientKeepalive"
                  type="number" min="0" max="3600"
                  :label="$t('types.endpoint.awg.clientKeepalive')"
                  :error-messages="awgClientKeepaliveErrors"
                  persistent-hint
                  :hint="$t('types.endpoint.awg.clientKeepaliveHint')" />
              </v-col>
            </v-row>
            <v-alert v-if="awgClientAllowedIPs.length > 0" type="info" variant="tonal" density="compact" class="mt-1">
              {{ $t('types.endpoint.awg.clientAllowedIPsCaveat') }}
            </v-alert>
            <v-alert v-if="awgAddressErrors.length > 0" type="error" variant="tonal" density="compact" class="mt-2">
              {{ awgAddressErrors[0] }}
            </v-alert>
          </v-card-text>
        </v-card>
        <Wireguard v-if="endpoint.type == epTypes.Wireguard"
          :data="endpoint"
          :field-hints="currentFieldHints"
          :peers-managed="endpoint.awgManaged === true || awgManagedFlag"
          @getWgPubKey="getWgPubKey"
          @newWgKey="newWgKey"
          @addPeer="addWgPeer"
          @delPeer="delWgPeer"
          @refreshPeerKey="refreshWgPeerKey" />
        <Warp v-if="endpoint.type == epTypes.Warp" :data="endpoint" />
        <TailscaleVue v-if="endpoint.type == epTypes.Tailscale" :data="endpoint" />
        <VpnServer v-if="endpoint.type == epTypes.VpnServer" :data="endpoint" :field-hints="currentFieldHints" @invalid="invalidTransport = $event" />
        <VpnClient v-if="endpoint.type == epTypes.VpnClient" :data="endpoint" :field-hints="currentFieldHints" @invalid="invalidTransport = $event" />
        <OpenVPNEndpoint v-if="endpoint.type == epTypes.OpenVPNClient || endpoint.type == epTypes.OpenVPNServer" :data="endpoint" :field-hints="currentFieldHints" />
        <OpenConnect v-if="endpoint.type == epTypes.OpenConnect" :data="endpoint" :field-hints="currentFieldHints" />
        <Dial v-if="!noDial.includes(endpoint.type)" :dial="endpoint" :field-hints="currentFieldHints" />
        <CoreOptionsEditor v-model="endpoint" scope="Endpoint" :exclude="awgManagedFlag ? ['peers'] : []" />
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
          :disabled="loading || invalidTransport"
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
import { EpTypes, createEndpoint } from '@/types/endpoints'
import RandomUtil from '@/plugins/randomUtil'
import Dial from '@/components/Dial.vue'
import Wireguard from '@/components/protocols/Wireguard.vue'
import Warp from '@/components/protocols/Warp.vue'
import TailscaleVue from '@/components/protocols/Tailscale.vue'
import VpnServer from '@/components/protocols/VpnServer.vue'
import VpnClient from '@/components/protocols/VpnClient.vue'
import OpenVPNEndpoint from '@/components/protocols/OpenVPNEndpoint.vue'
import OpenConnect from '@/components/protocols/OpenConnect.vue'
import { capabilityRows, capabilityTypeItems, type CapabilityRow } from '@/utils/capabilityTypeItems'
import HttpUtils from '@/plugins/httputil'
import { push } from 'notivue'
import { i18n } from '@/locales'
import Data from '@/store/modules/data'
import SettingInfo from '@/components/SettingInfo.vue'
import { applyEndpointRecommendedValues, endpointFieldHintsForType, hasEndpointRecommendedPreset } from '@/utils/defaultRecommendations'
import { panelHostname, suggestAWGPublicEndpoint } from '@/utils/awgPublicEndpoint'
export default {
  props: ['visible', 'data', 'id', 'tags'],
  emits: ['close'],
  data() {
    return {
      endpoint: createEndpoint("wireguard",{ "tag": "" }),
      title: "add",
      tab: "t1",
      loading: false,
      typeGeneration: 0,
      invalidTransport: false,
      // Availability rows from /api/capabilities: types not compiled into this
      // binary or not implemented on this platform stay visible but disabled.
      capabilityRows: <CapabilityRow[]>[],
      // Snapshot of the amnezia options at modal open; a change means every
      // provisioned device must re-download its config / rescan the QR
      // (configs render live from endpoint options, so nothing regenerates
      // server-side - but already-installed clients keep the old values).
      originalAmnezia: "",
      // Last public endpoint value this form suggested automatically; null
      // once the admin edits the field by hand, which stops the sync.
      awgAutoPublicEndpoint: null as string | null,
      epTypes: EpTypes,
      noDial: [EpTypes.VpnServer, EpTypes.VpnClient],
    }
  },
  methods: {
    async updateData(id: number) {
      this.invalidTransport = false
      this.typeGeneration++
      // Never auto-suggest over a stored endpoint; the flag only turns on
      // again when the admin flips the managed switch in this session.
      this.awgAutoPublicEndpoint = null
      if (id > 0) {
        const newData = JSON.parse(this.$props.data)
        this.endpoint = newData
        this.title = "edit"
        this.originalAmnezia = JSON.stringify(newData.amnezia ?? null)
      }
      else {
        this.endpoint = createEndpoint("wireguard", { listen_port: RandomUtil.randomIntRange(10000, 60000), peers: [], ext: { keys: [] } })
        this.changeType()
        this.title = "add"
        this.originalAmnezia = ""
      }
      this.tab = "t1"
    },
    fieldHint(key: string): string {
      const hintKey = (this.currentFieldHints as Record<string, string>)[key]
      if (!hintKey) return ''
      const translated = this.$t(hintKey)
      return translated === hintKey ? '' : translated
    },
    applyCurrentEndpointRecommendations() {
      applyEndpointRecommendedValues(this.endpoint)
    },
    async changeType() {
      this.invalidTransport = false
      const generation = ++this.typeGeneration
      const type = this.endpoint.type
      // Tag change only in add endpoint
      const tag = type + "-" + RandomUtil.randomSeq(3)
      
      // Use previous data
      let prevConfig = {}
      switch (type) {
        case EpTypes.Wireguard:
          const wgKeys = (await this.genWgKey())
          if (generation !== this.typeGeneration || type !== this.endpoint.type) return
          const randomIPoctet = RandomUtil.randomIntRange(1, 255)
          prevConfig = {
            tag: tag,
            listen_port: this.endpoint.listen_port ?? RandomUtil.randomIntRange(10000, 60000),
            address: ['10.0.0.'+ randomIPoctet.toString() +'/32','fe80::'+ randomIPoctet.toString(16) +'/128'],
            private_key: wgKeys.private_key,
            peers: [],
            ext: {
              public_key: wgKeys.public_key,
              keys: []
            }
          }
          break
        case EpTypes.Warp:
          prevConfig = {
            tag: tag,
          }
          break
        case EpTypes.Tailscale:
          prevConfig = { tag: tag }
          break
        case EpTypes.VpnServer:
          prevConfig = {
            tag: tag,
            address: '10.0.0.1',
            users: [{ address: '10.0.0.2', key: RandomUtil.randomUUID() }],
            inbounds: [],
          }
          break
        case EpTypes.VpnClient:
          prevConfig = {
            tag: tag,
            address: '10.0.0.2',
            key: RandomUtil.randomUUID(),
            outbound: {},
          }
          break
        case EpTypes.OpenVPNClient:
          prevConfig = { tag: tag }
          break
        case EpTypes.OpenVPNServer:
          prevConfig = { tag: tag }
          break
        case EpTypes.OpenConnect:
          prevConfig = { tag: tag }
          break
      }
      this.endpoint = createEndpoint(type, prevConfig)
    },
    closeModal() {
      this.updateData(0) // reset
      this.$emit('close')
    },
    async saveChanges() {
      if (!this.$props.visible || this.loading || this.invalidTransport) return
      
      // check duplicate tag
      const isDuplicatedTag = Data().checkTag("endpoint",this.endpoint.id, this.endpoint.tag)
      if (isDuplicatedTag) return

      // Managed AWG: surface validation errors before the server rejects the save
      if (this.awgManagedFlag) {
        const awgErrors = [
          ...this.awgPublicEndpointErrors,
          ...this.awgDnsErrors,
          ...this.awgAddressErrors,
          ...this.awgClientAllowedIPsErrors,
          ...this.awgClientKeepaliveErrors,
        ]
        if (awgErrors.length > 0) {
          push.error({ message: awgErrors[0] })
          return
        }
      }

      // save data
      this.loading = true
      try {
        const success = await Data().save("endpoints", this.$props.id == 0 ? "new" : "edit", this.endpoint)
        if (success) this.closeModal()
      } finally {
        this.loading = false
      }
    },
    async genWgKey(){
      this.loading = true
      const msg = await HttpUtils.get('api/keypairs', { k: "wireguard" })
      this.loading = false
      let result = { private_key: "", public_key: "" }
      if (msg.success) {
        msg.obj.forEach((line:string) => {
          if (line.startsWith("PrivateKey")){
            result.private_key = line.substring(12)
          }
          if (line.startsWith("PublicKey")){
            result.public_key = line.substring(11)
          }
        })
      } else {
        push.error({
          message: i18n.global.t('error') + ": " + msg.obj
        })
      }
      return result
    },
    async newWgKey(){
      const endpoint = this.endpoint
      this.loading = true
      const newKeys = await this.genWgKey()
      if (this.endpoint !== endpoint || endpoint.type !== EpTypes.Wireguard) return
      this.endpoint.private_key = newKeys.private_key
      if (!this.endpoint.ext) this.endpoint.ext = {keys: []}
      this.endpoint.ext.public_key = newKeys.public_key
      this.loading = false
    },
    async getWgPubKey(private_key: string) {
      const endpoint = this.endpoint
      if (!endpoint.ext) endpoint.ext = {keys: []}
      this.loading = true
      try {
        const msg = await HttpUtils.get('api/keypairs', { k: "wireguard", o: private_key })
        if (this.endpoint === endpoint && endpoint.type === EpTypes.Wireguard && endpoint.private_key === private_key && msg.success) {
          endpoint.ext.public_key = msg.obj[0]
        }
      } finally {
        if (this.endpoint === endpoint) this.loading = false
      }
    },
    async addWgPeer(){
      if (this.endpoint.type != EpTypes.Wireguard) return
      const endpoint = this.endpoint
      this.loading = true
      const newKeys = await this.genWgKey()
      if (this.endpoint !== endpoint || endpoint.type !== EpTypes.Wireguard) return
      if (!this.endpoint.ext) this.endpoint.ext = {keys: []}
      this.endpoint.ext.keys.push(newKeys)
      this.endpoint.peers.push({
        public_key: newKeys.public_key,
        allowed_ips: [this.findFreeIP()]
      })
      this.loading = false
    },
    findFreeIP(): string{
      const peerAllowedIPs = this.endpoint.peers.map((peer: any) => peer.allowed_ips).flat()
      for (let i = 2; i < 255; i++) {
        const newIP = '10.0.1.'+ i.toString() +'/32'
        if (!peerAllowedIPs.includes(newIP)) return newIP
      }
      return '0.0.0.0/0'
    },
    delWgPeer(index: number){
      if (this.endpoint.type != EpTypes.Wireguard) return
      this.endpoint.ext.keys = this.endpoint.ext.keys.filter((key: any) => key.public_key != this.endpoint.peers[index].public_key)
      this.endpoint.peers.splice(index, 1)
    },
    async fillRandomAmneziaHeaders() {
      const endpoint = this.endpoint
      const amnezia = endpoint.amnezia
      const msg = await HttpUtils.get('api/awg/obfuscation/random')
      if (this.endpoint === endpoint && endpoint.amnezia === amnezia && msg.success && msg.obj && amnezia) {
        amnezia.h1 = msg.obj.h1
        amnezia.h2 = msg.obj.h2
        amnezia.h3 = msg.obj.h3
        amnezia.h4 = msg.obj.h4
      }
    },
    async refreshWgPeerKey(index: number) {
      const endpoint = this.endpoint
      const peer = endpoint.peers?.[index]
      this.loading = true
      const newKeys = await this.genWgKey()
      if (this.endpoint !== endpoint || endpoint.type !== EpTypes.Wireguard || !peer || endpoint.peers?.[index] !== peer) return
      if (!this.endpoint.ext) this.endpoint.ext = {keys: []}
      const indexKeys = this.endpoint.ext.keys.findIndex((key: any) => key.public_key == this.endpoint.peers[index].public_key)
      this.endpoint.ext.keys[indexKeys == -1 ? this.endpoint.ext.keys.length : indexKeys] = newKeys
      this.endpoint.peers[index].public_key = newKeys.public_key
      this.loading = false
    },
  },
  async created() {
    // Best-effort: gate types not compiled into this build. Failure (e.g. older
    // backend without the section) leaves every type available.
    const resp = await HttpUtils.get('api/capabilities')
    this.capabilityRows = capabilityRows(resp?.obj?.endpoints)
  },
  computed: {
    epTypeItems() {
      return capabilityTypeItems(this.epTypes, this.capabilityRows)
    },
    awgManagedFlag: {
      get(): boolean { return this.endpoint.ext?.managed === true },
      set(v: boolean) {
        if (!this.endpoint.ext) this.endpoint.ext = { keys: [] }
        if (v) {
          this.endpoint.ext.managed = true
          if (!this.endpoint.ext.publicEndpoint) this.endpoint.ext.publicEndpoint = ''
          // Best-effort suggestion: the panel's own hostname plus the listen
          // port. The admin confirms or replaces it; validation stays the
          // server's. Skipped for local-only panel addresses, which devices
          // could never reach.
          if (!this.endpoint.ext.publicEndpoint) {
            const suggestion = suggestAWGPublicEndpoint(panelHostname(), this.endpoint.listen_port)
            if (suggestion) {
              this.endpoint.ext.publicEndpoint = suggestion
              this.awgAutoPublicEndpoint = suggestion
            }
          }
          if (!this.endpoint.ext.dns || this.endpoint.ext.dns.length === 0) this.endpoint.ext.dns = ['1.1.1.1', '1.0.0.1']
          if (!this.endpoint.ext.defaultDeviceLimit) this.endpoint.ext.defaultDeviceLimit = 3
          // The default WireGuard address is a /32 host route; the device
          // manager needs a real subnet to allocate device IPs from. Widen
          // the generated default to /24 (only for the untouched default).
          if (Array.isArray(this.endpoint.address)) {
            this.endpoint.address = this.endpoint.address.map((a: string) => {
              const m = a.trim().match(/^(\d{1,3}(?:\.\d{1,3}){3})\/32$/)
              return m ? m[1] + '/24' : a
            })
          }
          if (!this.endpoint.amnezia) {
            // Junk/padding defaults stay static; H1-H4 come from the server
            // crypto/rand generator so every managed endpoint gets unique,
            // non-overlapping header ranges.
            this.endpoint.amnezia = { jc: 3, jmin: 10, jmax: 20, s1: 15, s2: 18, s3: 12, s4: 8, i1: '<b 0x01020304><r 8>' }
            this.fillRandomAmneziaHeaders()
          }
          this.endpoint.peers = this.endpoint.peers ?? []
        } else {
          this.endpoint.ext.managed = false
        }
      },
    },
    awgPublicEndpoint: {
      get(): string { return this.endpoint.ext?.publicEndpoint ?? '' },
      set(v: string) { if (this.endpoint.ext) this.endpoint.ext.publicEndpoint = v.trim() },
    },
    awgPublicEndpointErrors(): string[] {
      if (!this.awgManagedFlag) return []
      const v: string = this.endpoint.ext?.publicEndpoint ?? ''
      // host:port shape mirroring the server's net.SplitHostPort gate;
      // the server remains authoritative.
      const m = v.match(/^(\[[0-9a-fA-F:]+\]|[^\s:[\]]+):(\d{1,5})$/)
      const port = m ? parseInt(m[2], 10) : 0
      if (m && port >= 1 && port <= 65535) return []
      return [this.$t('types.endpoint.awg.publicEndpointError')]
    },
    awgDnsErrors(): string[] {
      if (!this.awgManagedFlag) return []
      const items: string[] = this.endpoint.ext?.dns ?? []
      if (items.length === 0) return [this.$t('types.endpoint.awg.dnsError')]
      const ipPattern = /^(\d{1,3}(\.\d{1,3}){3}|[0-9a-fA-F:]+)$/
      const invalid = items.filter((item: string) => !ipPattern.test(item))
      if (invalid.length === 0) return []
      return [this.$t('types.endpoint.awg.dnsError')]
    },
    awgAddressErrors(): string[] {
      if (!this.awgManagedFlag) return []
      const addresses: string[] = this.endpoint.address ?? []
      const first = addresses.find((a: string) => /^\d{1,3}(\.\d{1,3}){3}\/\d{1,2}$/.test(a.trim()))
      if (!first) return [this.$t('types.endpoint.awg.addressError')]
      const bits = parseInt(first.trim().split('/')[1], 10)
      if (isNaN(bits) || bits > 30) return [this.$t('types.endpoint.awg.addressError')]
      return []
    },
    awgDns: {
      get(): string { return (this.endpoint.ext?.dns ?? []).join(',') },
      set(v: string) {
        if (!this.endpoint.ext) return
        this.endpoint.ext.dns = v.split(',').map((item: string) => item.trim()).filter((item: string) => item.length > 0)
      },
    },
    awgDefaultDeviceLimit: {
      get(): number { return this.endpoint.ext?.defaultDeviceLimit ?? 3 },
      set(v: number) { if (this.endpoint.ext) this.endpoint.ext.defaultDeviceLimit = v },
    },
    awgClientAllowedIPs: {
      get(): string { return (this.endpoint.ext?.clientAllowedIPs ?? []).join(', ') },
      set(v: string) {
        if (!this.endpoint.ext) return
        const items = v.split(',').map((item: string) => item.trim()).filter((item: string) => item.length > 0)
        if (items.length === 0) {
          delete this.endpoint.ext.clientAllowedIPs
        } else {
          this.endpoint.ext.clientAllowedIPs = items
        }
      },
    },
    awgClientAllowedIPsErrors(): string[] {
      const items: string[] = this.endpoint.ext?.clientAllowedIPs ?? []
      // CIDR shape check mirroring the server's netip.ParsePrefix gate; the
      // server remains authoritative.
      const cidrPattern = /^(\d{1,3}(\.\d{1,3}){3}|[0-9a-fA-F:]+)\/\d{1,3}$/
      const invalid = items.filter((item: string) => !cidrPattern.test(item))
      if (invalid.length === 0) return []
      return [this.$t('types.endpoint.awg.clientAllowedIPsError', { values: invalid.join(', ') })]
    },
    awgClientKeepalive: {
      get(): number { return this.endpoint.ext?.clientKeepalive ?? 0 },
      set(v: number) {
        if (!this.endpoint.ext) return
        if (!v || v <= 0) {
          delete this.endpoint.ext.clientKeepalive
        } else {
          this.endpoint.ext.clientKeepalive = v
        }
      },
    },
    awgClientKeepaliveErrors(): string[] {
      const v = this.endpoint.ext?.clientKeepalive
      if (v === undefined || (Number.isInteger(v) && v >= 0 && v <= 3600)) return []
      return [this.$t('types.endpoint.awg.clientKeepaliveError')]
    },
    currentFieldHints(): Record<string, string> {
      return endpointFieldHintsForType(this.endpoint.type)
    },
    amneziaParamsChanged(): boolean {
      if (this.title !== 'edit' || this.originalAmnezia === "") return false
      return JSON.stringify(this.endpoint.amnezia ?? null) !== this.originalAmnezia
    },
    showEndpointRecommendedPreset(): boolean {
      return this.$props.id == 0 && hasEndpointRecommendedPreset(this.endpoint.type)
    },
  },
  watch: {
    visible(v) {
      if (v) {
        this.updateData(this.$props.id)
      }
    },
    'endpoint.listen_port'(port: number) {
      // Keep the suggested endpoint in sync with the listen port until the
      // admin edits the public endpoint by hand.
      if (!this.awgManagedFlag || this.awgAutoPublicEndpoint === null) return
      const suggestion = suggestAWGPublicEndpoint(panelHostname(), port)
      if (!suggestion) return
      this.endpoint.ext.publicEndpoint = suggestion
      this.awgAutoPublicEndpoint = suggestion
    },
    awgPublicEndpoint(value: string) {
      if (this.awgAutoPublicEndpoint !== null && value !== this.awgAutoPublicEndpoint) {
        this.awgAutoPublicEndpoint = null
      }
    },
  },
  components: { CoreOptionsEditor, SettingInfo, Dial, Wireguard, Warp, TailscaleVue, VpnServer, VpnClient, OpenVPNEndpoint, OpenConnect }
}
</script>
