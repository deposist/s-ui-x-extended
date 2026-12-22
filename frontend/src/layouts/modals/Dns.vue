<template>
  <v-dialog transition="dialog-bottom-transition" width="800">
    <v-card class="rounded-lg">
      <v-card-title>
        {{ $t('actions.' + title) + " " + $t('objects.dnsserver') }}
      </v-card-title>
      <v-divider></v-divider>
      <v-card-text>
        <v-row>
          <v-col cols="12" sm="6" md="4">
            <v-select
              v-model="dnsServer.type"
              :items="dnsTypes"
              :label="$t('type')"
              @update:modelValue="changeType"
              hide-details>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('type')" :text="fieldHint('type')" />
              </template>
            </v-select>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="dnsServer.tag" :label="$t('objects.tag')" hide-details>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('tag')" :text="fieldHint('tag')" />
              </template>
            </v-text-field>
          </v-col>
          <v-col cols="12" v-if="showDnsServerRecommendedPreset">
            <v-btn
              color="primary"
              prepend-icon="mdi-star-plus"
              variant="tonal"
              @click="applyCurrentDnsServerRecommendations">
              {{ $t('types.dns.recommendedPreset') }}
            </v-btn>
          </v-col>
        </v-row>
        <v-row v-if="HasServer.includes(dnsServer.type)">
          <v-col cols="12" sm="6" md="4">
            <v-combobox v-model="dnsServer.server" :items="dnsResolvers" :label="$t('in.addr')" hide-details>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('server')" :text="fieldHint('server')" />
              </template>
            </v-combobox>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model.number="dnsServer.server_port" type="number" min="0" :label="$t('in.port')" hide-details>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('server_port')" :text="fieldHint('server_port')" />
              </template>
            </v-text-field>
          </v-col>
        </v-row>
        <v-row v-if="HasHeaders.includes(dnsServer.type)">
          <v-col cols="12" sm="8">
            <v-combobox v-model="dnsServer.path" :items="dohPaths" :label="$t('transport.path')" hide-details>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('path')" :text="fieldHint('path')" />
              </template>
            </v-combobox>
          </v-col>
        </v-row>
        <DialVue :dial="dnsServer" v-if="!WithoutDial.includes(dnsServer.type)" :field-hints="currentFieldHints" />
        <oTlsVue :outbound="dnsServer" v-if="HasTls.includes(dnsServer.type)" :field-hints="currentFieldHints" />
        <Headers :data="dnsServer" v-if="HasHeaders.includes(dnsServer.type)" />
        <template v-if="dnsServer.type == 'hosts'">
          <v-row>
            <v-col cols="12" sm="6">
              <v-text-field v-model="hostsPath" :label="$t('transport.path') + $t('commaSeparated')" hide-details>
                <template #append-inner>
                  <SettingInfo v-if="fieldHint('hosts_path')" :text="fieldHint('hosts_path')" />
                </template>
              </v-text-field>
            </v-col>
          </v-row>
          <v-card>
            <v-card-subtitle>Predefined
              <v-chip color="primary" density="compact" variant="elevated" @click="addHostsPredefined"><v-icon icon="mdi-plus" /></v-chip>
            </v-card-subtitle>
            <v-row v-for="(pd, index) in hostsPredefined">
              <v-col cols="12" sm="6" md="4">
                <v-text-field v-model="pd.name" :label="$t('setting.domain')" @input="update_pds_key(index,$event.target.value)" hide-details></v-text-field>
              </v-col>
              <v-col cols="12" sm="6">
                <v-text-field
                  v-model="pd.value"
                  :label="$t('types.tun.addr') + $t('commaSeparated')"
                  @input="update_pds_value(index,$event.target.value)"
                  hide-details>
                  <template #append-inner>
                    <SettingInfo v-if="fieldHint('predefined')" :text="fieldHint('predefined')" />
                  </template>
                  <template v-slot:append>
                    <v-icon @click="delHostsPredefined(index)" color="error" icon="mdi-delete" />
                  </template>
                </v-text-field>
              </v-col>
            </v-row>
          </v-card>
        </template>
        <v-row v-if="dnsServer.type == 'local'">
          <v-col cols="12" sm="6" md="4">
            <div class="d-flex align-center ga-1">
              <v-switch v-model="dnsServer.prefer_go" color="primary" :label="$t('dns.local.preferGo')" hide-details></v-switch>
              <SettingInfo v-if="fieldHint('prefer_go')" :text="fieldHint('prefer_go')" />
            </div>
          </v-col>
          <v-col cols="12" sm="6">
            <v-combobox
              v-model="neighborDomains"
              :label="$t('dns.local.neighborDomain')"
              :hint="$t('dns.local.neighborDomainHint')"
              persistent-hint
              multiple
              chips
              clearable>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('neighbor_domain')" :text="fieldHint('neighbor_domain')" />
              </template>
            </v-combobox>
          </v-col>
        </v-row>
        <v-row v-if="dnsServer.type == 'dhcp'">
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="dnsServer.interface" :label="$t('types.tun.ifName')" hide-details>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('dhcp_interface')" :text="fieldHint('dhcp_interface')" />
              </template>
            </v-text-field>
          </v-col>
        </v-row>
        <v-row v-if="dnsServer.type == 'mdns'">
          <v-col cols="12" sm="6">
            <v-combobox
              v-model="mdnsInterfaces"
              :label="$t('types.tun.ifName')"
              multiple
              chips
              clearable
              hide-details>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('mdns_interface')" :text="fieldHint('mdns_interface')" />
              </template>
            </v-combobox>
          </v-col>
        </v-row>
        <v-row v-if="dnsServer.type == 'fakeip'">
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="dnsServer.inet4_range" :label="$t('dns.rule.inet4Range')" hide-details>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('fakeip_range')" :text="fieldHint('fakeip_range')" />
              </template>
            </v-text-field>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-text-field v-model="dnsServer.inet6_range" :label="$t('dns.rule.inet6Range')" hide-details>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('fakeip_range')" :text="fieldHint('fakeip_range')" />
              </template>
            </v-text-field>
          </v-col>
        </v-row>
        <v-row v-if="dnsServer.type == 'sdns'">
          <v-col cols="12">
            <v-text-field v-model="dnsServer.stamp" :label="$t('types.sdns.stamp')" :hint="$t('types.sdns.stampHint')" persistent-hint>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('sdns_stamp')" :text="fieldHint('sdns_stamp')" />
              </template>
            </v-text-field>
          </v-col>
        </v-row>
        <template v-if="dnsServer.type == 'fallback'">
          <v-row>
            <v-col cols="12">
              <v-combobox
                v-model="dnsServer.servers"
                :label="$t('types.fallback.servers')"
                :hint="$t('types.fallback.serversHint')"
                persistent-hint
                multiple
                chips
                clearable
              >
                <template #append-inner>
                  <SettingInfo v-if="fieldHint('fallback_servers')" :text="fieldHint('fallback_servers')" />
                </template>
              </v-combobox>
            </v-col>
            <v-col cols="12" sm="6" md="4">
              <v-select
                v-model="dnsServer.strategy"
                :items="['sequential', 'parallel']"
                :label="$t('types.fallback.strategy')"
                hide-details>
                <template #append-inner>
                  <SettingInfo v-if="fieldHint('fallback_strategy')" :text="fieldHint('fallback_strategy')" />
                </template>
              </v-select>
            </v-col>
          </v-row>
        </template>
        <v-row v-if="['tailscale', 'resolved', 'openvpn', 'openconnect'].includes(dnsServer.type)">
          <v-col cols="12" sm="6" md="4" v-if="dnsServer.type == 'tailscale'">
            <v-select v-model="dnsServer.endpoint" :label="$t('objects.endpoint')" :items="tsTags" hide-details>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('endpoint')" :text="fieldHint('endpoint')" />
              </template>
            </v-select>
          </v-col>
          <v-col cols="12" sm="6" md="4" v-if="dnsServer.type == 'openvpn'">
            <v-select v-model="dnsServer.endpoint" :label="$t('objects.endpoint')" :items="ovpnTags" hide-details>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('endpoint')" :text="fieldHint('endpoint')" />
              </template>
            </v-select>
          </v-col>
          <v-col cols="12" sm="6" md="4" v-if="dnsServer.type == 'openconnect'">
            <v-select v-model="dnsServer.endpoint" :label="$t('objects.endpoint')" :items="ocTags" hide-details>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('endpoint')" :text="fieldHint('endpoint')" />
              </template>
            </v-select>
          </v-col>
          <v-col cols="12" sm="6" md="4" v-if="dnsServer.type == 'resolved'">
            <v-select v-model="dnsServer.service" :label="$t('objects.service')" :items="rslvdTags" hide-details>
              <template #append-inner>
                <SettingInfo v-if="fieldHint('service')" :text="fieldHint('service')" />
              </template>
            </v-select>
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <div class="d-flex align-center ga-1">
              <v-switch v-model="dnsServer.accept_default_resolvers" :label="$t('dns.rule.acceptDefault')" hide-details></v-switch>
              <SettingInfo v-if="fieldHint('accept_default_resolvers')" :text="fieldHint('accept_default_resolvers')" />
            </div>
          </v-col>
          <v-col cols="12" sm="6" md="4" v-if="dnsServer.type != 'resolved'">
            <div class="d-flex align-center ga-1">
              <v-switch v-model="dnsServer.accept_search_domain" :label="$t('dns.rule.acceptSearch')" hide-details></v-switch>
              <SettingInfo v-if="fieldHint('accept_search_domain')" :text="fieldHint('accept_search_domain')" />
            </div>
          </v-col>
        </v-row>
        <CoreOptionsEditor v-model="dnsServer" scope="DNSServer" :exclude="['type', 'tag']" />
      </v-card-text>
      <v-card-actions>
        <v-spacer></v-spacer>
        <v-btn color="blue-darken-1" variant="outlined" @click="close">{{ $t('actions.close') }}</v-btn>
        <v-btn color="blue-darken-1" variant="tonal" @click="save">{{ $t('actions.save') }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script lang="ts">
import { loadSchema } from '@/components/coreOptions/catalog'
import { resolve } from '@/components/coreOptions/schema'
import CoreOptionsEditor from '@/components/CoreOptionsEditor.vue'
import DialVue from '@/components/Dial.vue' 
import oTlsVue from '@/components/tls/OutTLS.vue'
import Headers from '@/components/Headers.vue'
import RandomUtil from '@/plugins/randomUtil'
import { DnsTypes, createDnsServer } from '@/types/dns'
import { dnsResolvers, dohPaths } from '@/types/recommended'
import SettingInfo from '@/components/SettingInfo.vue'
import { applyDnsServerRecommendedValues, dnsServerFieldHintsForType, hasDnsServerRecommendedPreset } from '@/utils/defaultRecommendations'
export default {
  props: ['visible', 'data', 'index', 'tsTags', 'rslvdTags', 'ovpnTags', 'ocTags'],
  emits: ['close', 'save'],
  data() {
    return {
      title: "add",
      dnsServer: createDnsServer("local",{tag: "dns-" + RandomUtil.randomSeq(3)}),
      dnsTypes: Object.keys(DnsTypes).map((key,index) => ({title: key, value: Object.values(DnsTypes)[index]})),
      HasServer: [DnsTypes.TCP, DnsTypes.UDP, DnsTypes.TLS, DnsTypes.QUIC, DnsTypes.HTTPS, DnsTypes.HTTP3],
      HasHeaders: [DnsTypes.HTTPS, DnsTypes.HTTP3],
      HasTls: [DnsTypes.TLS, DnsTypes.QUIC, DnsTypes.HTTPS, DnsTypes.HTTP3],
      WithoutDial: [DnsTypes.Hosts, DnsTypes.Tailscale, DnsTypes.FakeIP, DnsTypes.Resolved, DnsTypes.Fallback, DnsTypes.SDNS, DnsTypes.DHCP, DnsTypes.MDNS, DnsTypes.OpenVPN, DnsTypes.OpenConnect],
      dnsResolvers,
      dohPaths,
    }
  },
  async created() {
    try {
      const doc = await loadSchema()
      const types = resolve(doc, doc.$defs.DNSServer, {}).choices.find(item => item.key === 'type')?.values
      if (types) this.dnsTypes = this.dnsTypes.filter(item => types.includes(item.value))
    } catch {
      // Older panels have no schema endpoint. Keep the built-in list.
    }
  },
  methods: {
    updateData() {
      if (this.$props.index != -1) {
        this.dnsServer = JSON.parse(this.$props.data)
        this.title = 'edit'
      }
      else {
        this.dnsServer = createDnsServer("local",{tag: "dns-" + RandomUtil.randomSeq(3)})
        this.title = 'add'
      }
    },
    fieldHint(key: string): string {
      const hintKey = (this.currentFieldHints as Record<string, string>)[key]
      if (!hintKey) return ''
      const translated = this.$t(hintKey)
      return translated === hintKey ? '' : translated
    },
    applyCurrentDnsServerRecommendations() {
      applyDnsServerRecommendedValues(this.dnsServer)
    },
    changeType(dnsType: string) {
      this.dnsServer = createDnsServer(dnsType,{tag: this.dnsServer.tag})
    },
    close() {
      this.$emit('close')
    },
    save() {
      this.$emit('save', this.dnsServer)
    },
    addHostsPredefined() {
      const newPredefined = { name:'localhost', value: '127.0.0.1,::1' }
      this.hostsPredefined = [...this.hostsPredefined, newPredefined]
    },
    delHostsPredefined(i:number) {
      let pds = this.hostsPredefined
      pds.splice(i,1)
      this.hostsPredefined = pds
    },
    update_pds_key(i:number,k:string) {
      let pds = this.hostsPredefined
      pds[i].name = k
      this.hostsPredefined = pds
    },
    update_pds_value(i:number,v:string) {
      let pds = this.hostsPredefined
      pds[i].value = v
      this.hostsPredefined = pds
    },
  },
  computed:{
    currentFieldHints(): Record<string, string> {
      return dnsServerFieldHintsForType(this.dnsServer.type)
    },
    showDnsServerRecommendedPreset(): boolean {
      return this.$props.index == -1 && hasDnsServerRecommendedPreset(this.dnsServer.type)
    },
    hostsPath: {
      get() { return this.dnsServer.path },
      set(v: string) {
        this.dnsServer.path = v.length > 0 ? v.split(',').map((item: string) => item.trim()) : undefined
      }
    },
    hostsPredefined: {
      get() :any[] {
        let pds :any[] = []
        const h = this.dnsServer.predefined
        if (h) {
          Object.keys(h).forEach(key => {
            if (Array.isArray(h[key])){
              pds.push({ name: key, value: h[key].join(',') })
            } else {
              pds.push({ name: key, value: h[key] })
            }
          })
        }
        return pds
       },
      set(v: any[]) {
        if (v.length>0) {
          let pds:any = {}
          v.forEach((pd:any) => {
            pds[pd.name] = pd.value.split(',').map((item: string) => item.trim())
          })
          this.dnsServer.predefined = pds
        } else {
          this.dnsServer.predefined = undefined
        }
      }
    },
    // Listable core fields accept either a single string or an array; the
    // editor always writes an array and drops the key when the list is empty.
    mdnsInterfaces: {
      get(): string[] {
        const v = this.dnsServer.interface
        if (v == undefined || v === '') return []
        return Array.isArray(v) ? v : [v]
      },
      set(v: string[] | undefined) {
        if (Array.isArray(v) && v.length > 0) this.dnsServer.interface = v
        else delete this.dnsServer.interface
      },
    },
    neighborDomains: {
      get(): string[] {
        const v = this.dnsServer.neighbor_domain
        if (v == undefined || v === '') return []
        return Array.isArray(v) ? v : [v]
      },
      set(v: string[] | undefined) {
        if (Array.isArray(v) && v.length > 0) this.dnsServer.neighbor_domain = v
        else delete this.dnsServer.neighbor_domain
      },
    },
  },
  watch: {
    visible(v) {
      if (v) {
        this.updateData()
      }
    },
  },
  components: { CoreOptionsEditor, SettingInfo, DialVue, oTlsVue, Headers }
}
</script>
