import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import {
  alternatives, changeForm, changeVariant, initialValue, resolve, safeMapKey, scalarProblem, schemaFor,
  secretPath, selectedForm, tagChoices, type Document, type Schema,
} from './schema'
import { fieldText } from './helpText'

const port: Schema = { type: 'integer', minimum: 1, maximum: 65535 }
const text: Schema = { type: 'string' }
const reference: Schema = { 'x-tag-reference': 'dns_server', type: 'string' }
const action: Schema = { oneOf: [
  { type: 'object', properties: { action: { const: 'route' }, outbound: text } },
  { type: 'object', properties: { action: { const: 'resolve' }, server: reference, rewrite_ttl: port } },
] }
const condition: Schema = { type: 'object', properties: { type: { enum: ['default', ''] }, domain: text } }
const doc: Document = {
  type: 'object', properties: { inbounds: {}, outbounds: {}, providers: {}, services: {}, endpoints: {}, log: {}, route: {} },
  $defs: {
    RuleAction: action,
    Rule: { oneOf: [
      { allOf: [condition, { $ref: '#/$defs/RuleAction' }] },
      { allOf: [{ type: 'object', properties: {
        type: { const: 'logical' }, rules: { type: 'array', items: { $ref: '#/$defs/Rule' } },
      } }, action] },
    ] },
    Inbound: { oneOf: [
      { type: 'object', properties: { type: { const: 'http' }, tag: text, tls: {}, users: {}, listen_port: port } },
      { type: 'object', properties: { type: { const: 'call' }, tag: text, platform: text, cookies: {}, connect_timeout: text } },
    ] },
    DomainResolver: { anyOf: [reference, { type: 'object', properties: { server: reference, timeout: text } }] },
  },
}

describe('core option editor', () => {
  it('combines rule conditions with the selected action and preserves unedited values', () => {
    const input = { domain: 'site.example', action: 'route', outbound: 'direct', other: false }
    const rule = doc.$defs.Rule
    const next = changeVariant(doc, rule, input, 'action', 'resolve')
    expect(next).toEqual({ type: 'default', domain: 'site.example', action: 'resolve', other: false })
    expect(input.outbound).toBe('direct')
    const nested = changeVariant(doc, rule, { ...next, rewrite_ttl: 0 }, 'type', 'logical')
    expect(nested).toMatchObject({ action: 'resolve', rewrite_ttl: 0, type: 'logical' })
    expect(nested).not.toHaveProperty('domain')
    expect(initialValue(doc, resolve(doc, rule, nested).properties!.rules)).toEqual([])
  })

  it('retains a server tag when switching from a reference to detailed options and back', () => {
    const resolver = doc.$defs.DomainResolver
    const details = changeForm(doc, resolver, 'local', 1)
    expect(details).toEqual({ server: 'local' })
    expect(changeForm(doc, resolver, details, 0)).toEqual('local')
    const list: Schema = { anyOf: [text, { type: 'array', items: text }] }
    expect(changeForm(doc, list, 'one', 1)).toEqual(['one'])
    expect(changeForm(doc, list, ['one'], 0)).toBe('one')
  })

  it('keeps managed records, credentials and template links out of duplicate editors', () => {
    expect(Object.keys(schemaFor(doc, '', {})!.properties!)).toEqual(['log', 'route'])
    expect(Object.keys(schemaFor(doc, 'Inbound', { type: 'http' })!.properties!)).toEqual(['listen_port'])
    expect(Object.keys(schemaFor(doc, 'Inbound', { type: 'call' })!.properties!)).toEqual(['connect_timeout'])
    expect(schemaFor(doc, 'Inbound', { type: 'unknown' })).toBeUndefined()
  })

  it('validates numeric boundaries and rejects unsafe map keys', () => {
    expect(initialValue(doc, port)).toBe(1)
    expect(scalarProblem(port, 65535)).toBe('')
    expect(scalarProblem(port, 65536)).toBe('rangeError')
    expect(scalarProblem(port, 0.1)).toBe('integerError')
    expect(scalarProblem(port, '12')).toBe('integerError')
    for (const name of ['__proto__', 'prototype', 'constructor', '']) expect(safeMapKey(name)).toBe(false)
  })

  it('masks credentials in nested forms, lists and headers', () => {
    for (const path of ['tls.key[0]', 'Service.api_key', 'headers.Authorization', 'headers.X-API-Key',
      'config.certificate_providers[0].account_key', 'Inbound.cookies[0].value', 'tls.mca_key', 'ssh.private_key_passphrase',
      'Endpoint.token.secret', 'manager.database.dsn', 'config.http_clients[0].headers.Proxy-Authorization[0]']) {
      expect(secretPath(path), path).toBe(true)
    }
    for (const path of ['tls.public_key', 'key_type', 'authentication', 'Endpoint.public_key']) expect(secretPath(path), path).toBe(false)
  })

  it('uses entity tags for references and presents translated explanations', () => {
    expect(tagChoices('outbound', { outbounds: [{ tag: 'direct' }], endpoints: [{ tag: 'wg' }] }, {})).toEqual(['direct', 'wg'])
    expect(tagChoices('dns_server', {}, { dns: { servers: [{ tag: 'local' }] } })).toEqual(['local'])
    expect(fieldText('server_port', 'config.servers[2].server_port', 'ru').label).toBe('Порт сервера')
    expect(fieldText('rewrite_ttl', 'DNSRule.rewrite_ttl', 'en').hint).toContain('Zero')
  })
})

// A release build can exercise the full registry without checking a generated
// copy of the schema into the frontend.
const schemaFile = process.env.CORE_SCHEMA_PATH
it.skipIf(!schemaFile)('resolves every option and discriminated variant in the bundled core', () => {
  const live = JSON.parse(readFileSync(schemaFile!, 'utf8')) as Document
  const walk = (node: Schema) => {
    for (const variant of alternatives(live, node)) {
      const value = initialValue(live, variant)
      const resolved = resolve(live, variant, value)
      expect(selectedForm(live, variant, value).node).toBe(variant)
      if (variant.oneOf) {
        const choice = resolved.choices[0]
        expect(choice.values.length).toBe(variant.oneOf.length)
        for (const option of choice.values) {
          const next = changeVariant(live, variant, value, choice.key, option)
          expect(resolve(live, variant, next).choices[0].selected).toBe(option)
        }
      }
    }
    for (const item of [...(node.allOf ?? []), ...(node.oneOf ?? []), ...(node.anyOf ?? []),
      ...Object.values(node.properties ?? {})]) walk(item)
    if (node.items) walk(node.items)
    if (typeof node.additionalProperties === 'object') walk(node.additionalProperties)
  }
  walk(live)
  for (const definition of Object.values(live.$defs)) walk(definition)
})
