import { afterEach, describe, expect, it } from 'vitest'
import { createRenderer, nextTick, ssrContextKey, type App } from 'vue'
import SubJsonExt from './SubJsonExt.vue'

const renderer = createRenderer({
  insert: () => {}, remove: () => {},
  createElement: () => ({}), createText: () => ({}), createComment: () => ({}),
  setText: () => {}, setElementText: () => {}, patchProp: () => {},
  parentNode: () => null, nextSibling: () => null,
})
const apps: App[] = []

afterEach(() => {
  for (const app of apps.splice(0)) app.unmount()
})

const mountEditor = (config: Record<string, unknown> | string = {}) => {
  const app = renderer.createApp({ ...SubJsonExt, render: () => null }, {
    settings: { subJsonExt: typeof config === 'string' ? config : JSON.stringify(config) },
  })
  app.provide(ssrContextKey, { modules: new Set() })
  apps.push(app)
  return app.mount({}) as any
}

describe('JSON subscription rules', () => {
  it('keeps the original text on load and when all changes are undone', async () => {
    const raw = '{ "log": { "level": "error" } }'
    const editor = mountEditor(raw)
    await nextTick()
    expect(editor.settings.subJsonExt).toBe(raw)
    editor.subJsonExt.log.level = 'info'
    await nextTick()
    expect(JSON.parse(editor.settings.subJsonExt).log.level).toBe('info')
    editor.subJsonExt.log.level = 'error'
    await nextTick()
    expect(editor.settings.subJsonExt).toBe(raw)
  })

  it.each(['null', '[]', '{', ''])('does not rewrite unrecognized stored text %s', async (raw) => {
    const editor = mountEditor(raw)
    await nextTick()
    expect(editor.subJsonExt).toEqual({})
    expect(editor.settings.subJsonExt).toBe(raw)
  })

  it('persists missing DNS servers as soon as they are edited', () => {
    const editor = mountEditor({ dns: {} })
    editor.proxyDns = { type: 'local' }
    editor.directDns = { type: 'tcp', server: 'dns.example.org', server_port: 53 }
    editor.proxyDns = { type: 'local' }
    expect(editor.dns.servers).toEqual([
      { type: 'local', tag: 'proxy-dns' },
      { type: 'tcp', tag: 'direct-dns', server: 'dns.example.org', server_port: 53 },
    ])
  })

  it('edits TUN only, keeping other inbounds and platform settings', () => {
    expect(mountEditor({ inbounds: [] }).enableInb).toBe(false)
    const editor = mountEditor({ inbounds: [
      { type: 'mixed', listen_port: 8080 },
      { type: 'tun', platform: { http_proxy: { enabled: false, server_port: 8080 } } },
    ] })
    expect(editor.platformProxy).toBe(false)
    editor.platformProxy = true
    expect(editor.subJsonExt.inbounds[0]).toEqual({ type: 'mixed', listen_port: 8080 })
    expect(editor.tunInbound.platform.http_proxy).toEqual({ enabled: true, server_port: 8080 })
  })

  it('preserves custom rule sets, including overrides of built-in tags', () => {
    const custom = [{ tag: 'local-only', type: 'local', path: 'custom.srs' },
      { tag: 'geoip-cn', type: 'local', path: 'custom-cn.srs' }]
    const editor = mountEditor({ rule_set: custom, rules: [{ outbound: 'direct', rule_set: 'geoip-cn' }] })
    expect(editor.ruleToDirect).toEqual(['geoip-cn'])
    editor.ruleToBlock = ['geosite-ads']
    expect(editor.subJsonExt.rule_set.slice(0, 2)).toEqual(custom)
    editor.ruleToBlock = []
    expect(editor.subJsonExt.rule_set).toEqual(custom)
  })

  for (const field of ['ruleToDirect', 'ruleToBlock']) {
    it(`clears ${field} when routing rules are absent`, () => {
      const editor = mountEditor()
      expect(() => { editor[field] = [] }).not.toThrow()
      expect(editor.subJsonExt).toEqual({})
    })
  }

  it('creates DNS rules without requiring routing rules', () => {
    const editor = mountEditor({ dns: { servers: [{ tag: 'direct-dns', type: 'local' }] } })
    expect(() => { editor.dnsToDirect = ['geosite-private'] }).not.toThrow()
    expect(editor.subJsonExt.dns.rules).toEqual([
      { rule_set: ['geosite-private'], action: 'route', server: 'direct-dns' },
    ])
    expect(editor.subJsonExt.rule_set.map((rule: any) => rule.tag)).toEqual(['geosite-private'])
    expect(editor.subJsonExt.rules).toBeUndefined()
  })

  it('clears DNS categories when the DNS rules section is absent', () => {
    const editor = mountEditor({ dns: { servers: [] } })
    expect(() => { editor.dnsToDirect = [] }).not.toThrow()
    expect(editor.subJsonExt).toEqual({ dns: { servers: [] } })
  })

  it('updates DNS categories when routing rules are absent', () => {
    const editor = mountEditor({
      dns: { rules: [{ rule_set: ['geosite-private'], action: 'route', server: 'direct-dns' }] },
    })
    expect(() => { editor.dnsToDirect = ['geosite-cn'] }).not.toThrow()
    expect(editor.subJsonExt.dns.rules[0].rule_set).toEqual(['geosite-cn'])
    expect(editor.subJsonExt.rule_set.map((rule: any) => rule.tag)).toEqual(['geosite-cn'])
  })

  it('retains DNS rule sets when the last routing category is removed', () => {
    const editor = mountEditor({
      dns: { rules: [{ rule_set: ['geosite-private'], action: 'route', server: 'direct-dns' }] },
      rules: [{ rule_set: ['geoip-cn'], action: 'route', outbound: 'direct' }],
    })
    editor.ruleToDirect = []
    expect(editor.subJsonExt.rules).toBeUndefined()
    expect(editor.subJsonExt.rule_set.map((rule: any) => rule.tag)).toEqual(['geosite-private'])
  })
})
