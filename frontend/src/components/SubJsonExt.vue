<template>
  <Editor
    v-model="enableEditor"
    :data="settings.subJsonExt"
    :visible="enableEditor"
    :title="$t('editor') + ' - ' + $t('setting.jsonSub')"
    @close="enableEditor = false"
    @save="saveEditor"
    />
  <v-card variant="outlined" class="pa-4 mt-4">
    <v-row>
      <v-col cols="12" sm="6">
        <v-select
          v-model="ruleToDirect"
          :items="geoList"
          :label="$t('setting.toDirect')"
          multiple
          chips
          hide-details>
          <template #append-inner>
            <SettingInfo :text="$t('setting.hint.subJsonRouteDirect')" />
          </template>
        </v-select>
      </v-col>
      <v-col cols="12" sm="6">
        <v-select
          v-model="ruleToBlock"
          :items="geoList"
          :label="$t('setting.toBlock')"
          multiple
          chips
          hide-details>
          <template #append-inner>
            <SettingInfo :text="$t('setting.hint.subJsonRouteBlock')" />
          </template>
        </v-select>
      </v-col>
    </v-row>
    <v-row class="mt-2">
      <v-col cols="12" sm="6">
        <v-switch v-model="jsonMux" data-setting="subJsonMux" color="primary" :label="$t('setting.subJsonMux')"
          :hint="$t('setting.hint.subJsonMux')" persistent-hint />
      </v-col>
      <v-col cols="12" sm="6">
        <v-switch v-model="jsonDirectRules" data-setting="subJsonDirectRules" color="primary" :label="$t('setting.subJsonDirectRules')"
          :hint="$t('setting.hint.subJsonDirectRules')" persistent-hint />
      </v-col>
      <v-col cols="12" md="6">
        <v-textarea
          v-model="settings.subJsonFragment" data-setting="subJsonFragment"
          :error-messages="errors?.subJsonFragment"
          :label="$t('setting.subJsonFragment')"
          :hint="$t('setting.hint.subJsonFragment')"
          persistent-hint
          rows="2"
          auto-grow
          hide-details="auto"
        />
      </v-col>
      <v-col cols="12" md="6">
        <v-textarea
          v-model="settings.subJsonNoises" data-setting="subJsonNoises"
          :error-messages="errors?.subJsonNoises"
          :label="$t('setting.subJsonNoises')"
          :hint="$t('setting.hint.subJsonNoises')"
          persistent-hint
          rows="2"
          auto-grow
          hide-details="auto"
        />
      </v-col>
    </v-row>
    <v-row  v-if="enableLog">
      <v-col cols="12" sm="6" md="3" lg="2">
        <v-select
          hide-details
          :label="$t('basic.log.level')"
          :items="levels"
          v-model="subJsonExt.log.level" data-setting="subJsonExt.log.level">
          <template #append-inner>
            <SettingInfo :text="$t('setting.hint.subJsonLogLevel')" />
          </template>
        </v-select>
      </v-col>
      <v-col cols="12" sm="6" md="3" lg="2">
        <div class="d-flex align-center ga-1">
          <v-switch v-model="subJsonExt.log.timestamp" data-setting="subJsonExt.log.timestamp" color="primary" :label="$t('setting.timestamp')" hide-details />
          <SettingInfo :text="$t('setting.hint.subJsonLogTimestamp')" />
        </div>
      </v-col>
    </v-row>
    <v-row v-if="enableDns">
      <v-col cols="12" sm="6" md="3" lg="2">
        <v-select
          hide-details
          :label="$t('dns.final')"
          :items="dnsTags"
          v-model="subJsonExt.dns.final" data-setting="subJsonExt.dns.final">
          <template #append-inner>
            <SettingInfo :text="$t('setting.hint.subJsonDnsFinal')" />
          </template>
        </v-select>
      </v-col>
      <v-col cols="12" md="6">
        <SimpleDNS v-model:data="proxyDns" :label="$t('setting.globalDns')" />
      </v-col>
      <v-col cols="12" md="6">
        <SimpleDNS v-model:data="directDns" :label="$t('setting.directDns')" />
      </v-col>
    </v-row>
    <v-row v-if="enableDns">
      <v-col cols="12" sm="6" md="3" lg="2">
        <v-select
          hide-details
          :label="$t('basic.routing.defaultDns')"
          :items="dnsTags"
          clearable
          @click:clear="delete subJsonExt.default_domain_resolver"
          v-model="subJsonExt.default_domain_resolver" data-setting="subJsonExt.default_domain_resolver">
          <template #append-inner>
            <SettingInfo :text="$t('setting.hint.subJsonDefaultResolver')" />
          </template>
        </v-select>
      </v-col>
      <v-col cols="12" sm="6" md="3">
        <v-select
          v-model="dnsToDirect"
          :items="geositeList"
          :label="$t('setting.toDirectDns')"
          multiple
          chips
          hide-details>
          <template #append-inner>
            <SettingInfo :text="$t('setting.hint.subJsonDnsDirect')" />
          </template>
        </v-select>
      </v-col>
    </v-row>
    <template v-if="tunInbound">
      <v-row>
        <v-col cols="12" sm="6" md="3">
          <v-combobox
            v-model="tunInbound.address"
            :items="defaultInb[0].address"
            chips
            multiple
            hide-details
            :label="$t('in.addr')">
            <template #append-inner>
              <SettingInfo :text="$t('setting.hint.subJsonTunAddress')" />
            </template>
          </v-combobox>
        </v-col>
        <v-col cols="12" sm="6" md="3" lg="2">
          <v-text-field
            type="number"
            v-model.number="tunInbound.mtu"
            hide-details
            label="MTU">
            <template #append-inner>
              <SettingInfo :text="$t('setting.hint.subJsonTunMtu')" />
            </template>
          </v-text-field>
        </v-col>
      </v-row>
      <v-row>
        <v-col cols="12" sm="6" md="3">
          <v-combobox
            v-model="tunInbound.exclude_package"
            :items="['ir.mci.ecareapp','com.myirancell']"
            chips
            multiple
            hide-details
            :label="$t('setting.excludePkg')">
            <template #append-inner>
              <SettingInfo :text="$t('setting.hint.subJsonExcludePackage')" />
            </template>
          </v-combobox>
        </v-col>
        <v-col cols="12" sm="6" md="3" lg="2">
          <div class="d-flex align-center ga-1">
            <v-switch
              v-model="platformProxy"
              hide-details
              color="primary"
              :label="$t('setting.platformProxy')"
            ></v-switch>
            <SettingInfo :text="$t('setting.hint.subJsonPlatformProxy')" />
          </div>
        </v-col>
      </v-row>
    </template>
    <v-card-actions class="flex-wrap px-0">
      <v-spacer></v-spacer>
      <v-btn @click="openEditor" variant="outlined" hide-details>{{ $t('editor') }}</v-btn>
      <v-menu v-model="menu" :close-on-content-click="false" location="bottom end" max-width="380">
        <template v-slot:activator="{ props }">
          <div class="d-flex align-center ga-1">
            <v-btn data-setting="subJsonExt" v-bind="props" hide-details variant="tonal">{{ $t('setting.jsonSubOptions') }}</v-btn>
            <SettingInfo :text="$t('setting.hint.subJsonOptions')" />
          </div>
        </template>
        <v-card>
          <v-list>
            <v-list-item class="py-2">
              <v-switch v-model="enableLog" color="primary" :label="$t('basic.log.title')" :hint="$t('setting.hint.subJsonOptionLog')" persistent-hint />
            </v-list-item>
            <v-list-item class="py-2">
              <v-switch v-model="enableDns" color="primary" label="DNS" :hint="$t('setting.hint.subJsonOptionDns')" persistent-hint />
            </v-list-item>
            <v-list-item class="py-2">
              <v-switch v-model="enableInb" color="primary" :label="$t('objects.inbound')" :hint="$t('setting.hint.subJsonOptionInb')" persistent-hint />
            </v-list-item>
            <v-list-item class="py-2">
              <v-switch v-model="enableExp" color="primary" :label="$t('setting.experimentalTitle')" :hint="$t('setting.hint.subJsonOptionExp')" persistent-hint />
            </v-list-item>
          </v-list>
        </v-card>
      </v-menu>
    </v-card-actions>
  </v-card>
</template>

<script lang="ts">
import Editor from './Editor.vue'
import SimpleDNS from './SimpleDNS.vue'
import SettingInfo from '@/components/SettingInfo.vue'
import { push } from 'notivue'
import { i18n } from '@/locales'

const isObject = (value: unknown): value is Record<string, any> =>
  !!value && typeof value === 'object' && !Array.isArray(value)

function ruleTags(rule: any): string[] {
  const tags = rule?.rule_set
  return Array.isArray(tags) ? tags : typeof tags === 'string' ? [tags] : []
}

export default {
  props: ['settings', 'errors'],
  data() {
    return {
      menu: false,
      originalJSON: '',
      originalText: '',
      enableEditor: false,
      subJsonExt: <any>{},
      levels: ["trace", "debug", "info", "warn", "error", "fatal", "panic"],
      defaultLog: {
        "level": "info",
        "timestamp": true
      },
      defaultInb: [
        {
          "type": "tun",
          "address": [
            "172.19.0.1/30",
            "fdfe:dcba:9876::1/126"
          ],
          "mtu": 9000,
          "auto_route": true,
          "strict_route": false,

          "stack": "mixed",
          "exclude_package": [],
          "platform": {
            "http_proxy": {
              "enabled": true,
              "server": "127.0.0.1",
              "server_port": 2080
            }
          }
        },
        {
          "type": "mixed",
          "listen": "127.0.0.1",
          "listen_port": 2080,
          "users": []
        }
      ],
      defaultExp: {
        "clash_api": {
          "external_controller": "127.0.0.1:9090",
          "external_ui": "ui",
          "secret": "",
          "external_ui_download_url": "https://mirror.ghproxy.com/https://github.com/MetaCubeX/Yacd-meta/archive/gh-pages.zip",
          "external_ui_download_detour": "direct",
          "default_mode": "rule"
        },
        "cache_file": {
          "enabled": true,
          "store_fakeip": false
        }
      },
      defaultDns: {
        "servers": [
          {
            "type": "tcp",
            "tag": "proxy-dns",
            "server": "8.8.8.8",
            "server_port": 53,
            "detour": "proxy",
            "domain_resolver": "local-dns",
          },
          { 
            "tag": "direct-dns",
            "type": "local",
          },
          {
            "tag": "local-dns",
            "type": "local",
          }
        ],
        "rules": [
          {
            "clash_mode": "Global",
            "source_ip_cidr": [
              "172.19.0.0/30",
              "fdfe:dcba:9876::1/126"
            ],
            "action": "route",
            "server": "proxy-dns"
          },
          {
            "clash_mode": "Direct",
            "action": "route",
            "server": "direct-dns"
          },
          {
            "source_ip_cidr": [
              "172.19.0.0/30",
              "fdfe:dcba:9876::1/126"
            ],
            "action": "route",
            "server": "proxy-dns"
          },
        ],
        "final": "local-dns",
        "strategy": "prefer_ipv4"
      },
      geositeList: [
        { title: "Private", value: "geosite-private" },
        { title: "Ads", value: "geosite-ads" },
        { title: "🇮🇷 Iran", value: "geosite-ir" },
        { title: "🇨🇳 China", value: "geosite-cn" },
        { title: "🇻🇳 Vietnam", value: "geosite-vn" },
      ],
      geoList: [
        { title: "IP-Private", value: "geoip-private" },
        { title: "Site-Private", value: "geosite-private" },
        { title: "Site-Ads", value: "geosite-ads" },
        { title: "🇮🇷 Site-Iran", value: "geosite-ir" },
        { title: "🇮🇷 IP-Iran", value: "geoip-ir" },
        { title: "🇨🇳 Site-China", value: "geosite-cn" },
        { title: "🇨🇳 IP-China", value: "geoip-cn" },
        { title: "🇻🇳 Site-Vietnam", value: "geosite-vn" },
        { title: "🇻🇳 IP-Vietnam", value: "geoip-vn" },
      ],
      geo: [
        {
          tag: "geosite-ads",
          type: "remote",
          format: "binary",
          url: "https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@sing/geo/geosite/category-ads-all.srs",
          http_client: { detour: "direct" }
        },
        {
          tag: "geosite-private",
          type: "remote",
          format: "binary",
          url: "https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@sing/geo/geosite/private.srs",
          http_client: { detour: "direct" }
        },
        {
          tag: "geosite-ir",
          type: "remote",
          format: "binary",
          url: "https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@sing/geo/geosite/category-ir.srs",
          http_client: { detour: "direct" }
        },
        {
          tag: "geosite-cn",
          type: "remote",
          format: "binary",
          url: "https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@sing/geo/geosite/cn.srs",
          http_client: { detour: "direct" }
        },
        {
          tag: "geosite-vn",
          type: "remote",
          format: "binary",
          url: "https://github.com/Thaomtam/Geosite-vn/raw/rule-set/Geosite-vn.srs",
          http_client: { detour: "direct" }
        },
        {
          tag: "geoip-private",
          type: "remote",
          format: "binary",
          url: "https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@sing/geo/geoip/private.srs",
          http_client: { detour: "direct" }
        },
        {
          tag: "geoip-ir",
          type: "remote",
          format: "binary",
          url: "https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@sing/geo/geoip/ir.srs",
          http_client: { detour: "direct" }
        },
        {
          tag: "geoip-cn",
          type: "remote",
          format: "binary",
          url: "https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@sing/geo/geoip/cn.srs",
          http_client: { detour: "direct" }
        },
        {
          tag: "geoip-vn",
          type: "remote",
          format: "binary",
          url: "https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@sing/geo/geoip/vn.srs",
          http_client: { detour: "direct" }
        }
      ],
    }
  },
  computed: {
    jsonMux: {
      get() :boolean { return this.$props.settings.subJsonMux === 'true' },
      set(v:boolean) { this.$props.settings.subJsonMux = v ? 'true' : 'false' }
    },
    jsonDirectRules: {
      get() :boolean { return this.$props.settings.subJsonDirectRules === 'true' },
      set(v:boolean) { this.$props.settings.subJsonDirectRules = v ? 'true' : 'false' }
    },
    enableLog: {
      get() :boolean { return isObject(this.subJsonExt.log) },
      set(v:boolean) { v ? this.subJsonExt.log = { ...this.defaultLog } : delete this.subJsonExt.log }
    },
    enableDns: {
      get() :boolean { return isObject(this.subJsonExt.dns) },
      set(v:boolean) {
        if (v) {
          this.subJsonExt.dns = JSON.parse(JSON.stringify(this.defaultDns))
          if (this.rules == undefined) this.subJsonExt.rules = [{ action: 'sniff' }]
          if (!this.rules.some((r: any) => r?.protocol === 'dns' && r?.action === 'hijack-dns')) {
            this.subJsonExt.rules.unshift({ protocol: "dns", action: "hijack-dns" })
          }
        } else {
          if (this.dnsTags.includes(this.subJsonExt.default_domain_resolver)) delete this.subJsonExt.default_domain_resolver
          delete this.subJsonExt.dns
          const rules = this.rules?.filter((r:any) => r?.protocol !== 'dns' || r?.action !== 'hijack-dns') ?? []
          if (rules.length) this.subJsonExt.rules = rules
          else delete this.subJsonExt.rules
        }
      }
    },
    enableInb: {
      get() :boolean { return Array.isArray(this.subJsonExt.inbounds) && this.subJsonExt.inbounds.length > 0 },
      set(v:boolean) { v ? this.subJsonExt.inbounds = JSON.parse(JSON.stringify(this.defaultInb)) : delete this.subJsonExt.inbounds }
    },
    enableExp: {
      get() :boolean { return this.subJsonExt?.experimental != undefined },
      set(v:boolean) { v ? this.subJsonExt.experimental = JSON.parse(JSON.stringify(this.defaultExp)) : delete this.subJsonExt.experimental }
    },
    dns():any { return this.subJsonExt?.dns?? undefined },
    dnsServers(): any[] { return Array.isArray(this.dns?.servers) ? this.dns.servers : [] },
    proxyDns: {
      get(): any { return this.dnsServers.find((d: any) => d?.tag === 'proxy-dns') ?? {} },
      set(value: any) { this.setDnsServer('proxy-dns', value) },
    },
    directDns: {
      get(): any { return this.dnsServers.find((d: any) => d?.tag === 'direct-dns') ?? {} },
      set(value: any) { this.setDnsServer('direct-dns', value) },
    },
    dnsTags(): string[] { return this.dnsServers.map(d => d?.tag).filter(Boolean) },
    dnsToDirect: {
      get() :string[] {
        const ruleIndex = this.dns?.rules?.findIndex?.((r:any) => r?.server === 'direct-dns' && Object.hasOwn(r,'rule_set'))
        return ruleIndex >= 0 ? ruleTags(this.dns.rules[ruleIndex]) : []
      },
      set(v:string[]) {
        const ruleIndex = this.dns?.rules?.findIndex?.((r:any) => r?.server === 'direct-dns' && Object.hasOwn(r,'rule_set'))
        if (v.length>0) {
          if (ruleIndex >= 0){
            this.dns.rules[ruleIndex].rule_set = v
          } else {
            if (!Array.isArray(this.dns.rules)) this.dns.rules = []
            this.dns.rules.push({ rule_set: v, action: "route", server: "direct-dns" })
          }
        } else {
          if (ruleIndex >= 0) this.dns.rules.splice(ruleIndex,1)
        }
        this.updateRuleSets()
      }
    },
    tunInbound(): any {
      return this.enableInb ? this.subJsonExt.inbounds.find((inbound: any) => inbound?.type === 'tun') : undefined
    },
    platformProxy: {
      get(): boolean { return this.tunInbound?.platform?.http_proxy?.enabled === true },
      set(enabled: boolean) {
        if (!this.tunInbound) return
        const platform = this.tunInbound.platform ??= {}
        const proxy = platform.http_proxy ??= { ...this.defaultInb[0].platform?.http_proxy }
        proxy.enabled = enabled
      },
    },
    rules(): any { return Array.isArray(this.subJsonExt.rules) ? this.subJsonExt.rules : undefined },
    ruleToDirect: {
      get() :string[] {
        const ruleIndex = this.rules?.findIndex((r:any) => r?.outbound == "direct" && Object.hasOwn(r,'rule_set'))
        return ruleIndex >= 0 ? ruleTags(this.rules[ruleIndex]) : []
      },
      set(v:string[]) {
        const ruleIndex = this.rules?.findIndex((r:any) => r?.outbound == "direct" && Object.hasOwn(r,'rule_set'))
        if (v.length>0) {
          if (ruleIndex >= 0){
            this.rules[ruleIndex].rule_set = v
          } else {
            if (this.rules == undefined) this.subJsonExt.rules = []
            this.rules.push({ rule_set: v, action: "route", outbound: "direct" })
          }
        } else {
          if (ruleIndex >= 0) this.rules.splice(ruleIndex,1)
        }
        this.updateRuleSets()
      }
    },
    ruleToBlock: {
      get() :string[] {
        const ruleIndex = this.rules?.findIndex((r:any) => r?.action == "reject" && Object.hasOwn(r,'rule_set'))
        return ruleIndex >= 0 ? ruleTags(this.rules[ruleIndex]) : []
      },
      set(v:string[]) {
        const ruleIndex = this.rules?.findIndex((r:any) => r?.action == "reject" && Object.hasOwn(r,'rule_set'))
        if (v.length>0) {
          if (ruleIndex >= 0){
            this.rules[ruleIndex].rule_set = v
          } else {
            if (this.rules == undefined) this.subJsonExt.rules = []
            this.rules.push({ rule_set: v, action: "reject" })
          }
        } else {
          if (ruleIndex >= 0) this.rules.splice(ruleIndex,1)
        }
        this.updateRuleSets()
      }
    }
  },
  methods: {
    loadData() {
      const stored = this.$props.settings?.subJsonExt
      if (typeof stored !== 'string' || stored.length === 0) {
        this.subJsonExt = <any>{}
        return
      }
      try {
        const parsed = JSON.parse(stored)
        this.subJsonExt = parsed !== null && typeof parsed === 'object' && !Array.isArray(parsed) ? parsed : <any>{}
      } catch {
        this.subJsonExt = <any>{}
      }
    },
    setDnsServer(tag: string, value: Record<string, unknown>) {
      if (!this.dns) return
      if (!Array.isArray(this.dns.servers)) this.dns.servers = []
      const index = this.dns.servers.findIndex((server: any) => server?.tag === tag)
      const server = { ...value, tag }
      if (index < 0) this.dns.servers.push(server)
      else this.dns.servers[index] = server
    },
    updateRuleSets() {
      const dnsRules = Array.isArray(this.dns?.rules) ? this.dns.rules : []
      const tags = new Set([...dnsRules, ...(this.rules ?? [])].flatMap(ruleTags))
      const existing: any[] = Array.isArray(this.subJsonExt.rule_set) ? this.subJsonExt.rule_set : []
      // Only remove unused definitions that exactly match a built-in preset.
      const kept = existing.filter(entry => tags.has(entry?.tag) ||
        !this.geo.some(preset => JSON.stringify(preset) === JSON.stringify(entry)))
      const known = new Set(kept.map(entry => entry?.tag))
      const added = this.geo.filter(preset => tags.has(preset.tag) && !known.has(preset.tag))
      if (kept.length || added.length) this.subJsonExt.rule_set = [...kept, ...added]
      else delete this.subJsonExt.rule_set
      if (this.rules?.length === 0) delete this.subJsonExt.rules
    },
    openEditor() {
      this.enableEditor = true
    },
    saveEditor(data:string) {
      try {
        const parsed = JSON.parse(data)
        if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) throw new Error('invalid data')
        this.subJsonExt = parsed
      } catch (e) {
        push.error({
          message: i18n.global.t('failed') + ": " + i18n.global.t('error.invalidData'),
          duration: 5000,
        })
        return
      }
      this.enableEditor = false
    }
  },
  watch: {
    settings: {
      immediate: true,
      handler() {
        this.originalText = this.settings?.subJsonExt ?? ''
        this.loadData()
        this.originalJSON = JSON.stringify(this.subJsonExt)
      },
    },
    subJsonExt:{
      handler(v) {
        this.$props.settings.subJsonExt = JSON.stringify(v) === this.originalJSON
          ? this.originalText
          : Object.keys(v).length > 0 ? JSON.stringify(v, null, 2) : ''
      },
      deep: true
    },
  },
  components: { Editor, SimpleDNS, SettingInfo }
}
</script>
