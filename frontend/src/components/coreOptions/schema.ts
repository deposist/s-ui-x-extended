// The sing-box schema contains local references, tagged alternatives and
// combinations of a rule condition with a separately selected action.
export type Scalar = string | number | boolean
export type Value = Record<string, any>
export interface Schema {
  $ref?: string
  type?: 'string' | 'integer' | 'number' | 'object' | 'array' | 'boolean'
  properties?: Record<string, Schema>
  additionalProperties?: boolean | Schema
  propertyNames?: Schema
  items?: Schema
  enum?: Scalar[]
  const?: Scalar
  anyOf?: Schema[]
  oneOf?: Schema[]
  allOf?: Schema[]
  required?: string[]
  pattern?: string
  examples?: Scalar[]
  minimum?: number
  maximum?: number
  'x-tag-reference'?: string
}
export type Document = Schema & { $defs: Record<string, Schema> }
export type Choice = { key: string, values: Scalar[], selected: Scalar }
export type Resolved = Schema & { choices: Choice[] }
export type Scope = '' | 'Inbound' | 'Outbound' | 'Endpoint' | 'Service' | 'Provider'
  | 'InboundTLSOptions' | 'OutboundTLSOptions' | 'DNS' | 'DNSServer' | 'DNSRule' | 'Rule' | 'RuleAction' | 'DNSRuleAction' | 'RouteOptions' | 'RuleSet'
  | 'HTTPClient' | 'CertificateProvider' | 'NetworkNamespace'

const selectable = ['type', 'action', 'api_type', 'provider', 'version']
export const asObject = (value: unknown): Value =>
  value !== null && typeof value === 'object' && !Array.isArray(value) ? value : {}
export const isSet = (obj: Value, key: string) => Object.hasOwn(obj, key) && obj[key] != null
export const safeMapKey = (key: string) => key.length > 0 && !['__proto__', 'prototype', 'constructor'].includes(key)
export const kindOf = (value: unknown) => Array.isArray(value) ? 'array' : typeof value === 'number' ? 'integer' : typeof value

export function deref(doc: Document, schema: Schema): Schema {
  let node = schema
  const seen = new Set<string>()
  while (node?.$ref && !seen.has(node.$ref)) {
    seen.add(node.$ref)
    node = doc.$defs[node.$ref.replace(/^#\/\$defs\//, '')]
  }
  return node ?? {}
}

export function alternatives(doc: Document, schema: Schema): Schema[] {
  const node = deref(doc, schema)
  if (node.anyOf) return node.anyOf.flatMap(part => alternatives(doc, part))
  return [node]
}

function basicType(schema: Schema) {
  if (schema.oneOf || schema.allOf || schema.properties || schema.additionalProperties) return 'object'
  return schema.type ?? (schema.const === undefined ? 'string' : kindOf(schema.const))
}
export function selectedForm(doc: Document, schema: Schema, value: unknown) {
  const variants = alternatives(doc, schema)
  const index = variants.findIndex(n => basicType(n) === kindOf(value) || (n.type === 'number' && typeof value === 'number'))
  return { variants, index: Math.max(0, index), node: variants[Math.max(0, index)] }
}

function firstFields(doc: Document, schema: Schema): Record<string, Schema> {
  const node = deref(doc, schema)
  if (node.oneOf) return firstFields(doc, node.oneOf[0])
  if (node.allOf) return firstFields(doc, node.allOf[0])
  return node.properties ?? {}
}
function valuesOf(schema?: Schema): Scalar[] {
  if (schema?.const !== undefined) return [schema.const]
  return schema?.enum ?? []
}

// Resolve only the current level. Descending recursively here would expand
// nested rule groups forever, even while their editors are closed.
export function resolve(doc: Document, schema: Schema, value: unknown): Resolved {
  const { node } = selectedForm(doc, schema, value)
  if (node.oneOf?.length) {
    const fields = node.oneOf.map(option => firstFields(doc, option))
    const key = selectable.find(k => fields.every(f => valuesOf(f[k]).length) &&
      new Set(fields.map(f => valuesOf(f[k])[0])).size === fields.length)
    if (!key) throw new Error('Unsupported configuration variant')
    const actual = asObject(value)[key]
    const index = Math.max(0, fields.findIndex(field => valuesOf(field[key]).includes(actual)))
    const result = resolve(doc, node.oneOf[index], value)
    const values = fields.map(field => valuesOf(field[key])[0])
    return { ...result, choices: [{ key, values, selected: values[index] }, ...result.choices] }
  }
  if (node.allOf) {
    const parts = node.allOf.map(part => resolve(doc, part, value))
    return {
      type: 'object', properties: Object.assign({}, ...parts.map(p => p.properties ?? {})),
      required: [...new Set(parts.flatMap(p => p.required ?? []))],
      choices: parts.flatMap(p => p.choices),
    }
  }
  return { ...node, choices: [] }
}

export function initialValue(doc: Document, schema: Schema): any {
  const shape = resolve(doc, schema, undefined)
  if (shape.const !== undefined) return shape.const
  if (shape.enum?.length) return shape.enum[0]
  switch (basicType(shape)) {
    case 'object': {
      const values: Value = {}
      for (const choice of shape.choices) values[choice.key] = choice.selected
      for (const name of shape.required ?? []) {
        if (!Object.hasOwn(values, name) && shape.properties?.[name]) values[name] = name === 'x_padding_bytes' ? '100-1000' : initialValue(doc, shape.properties[name])
      }
      return values
    }
    case 'array': return []
    case 'boolean': return false
    case 'integer':
    case 'number': return Math.max(0, shape.minimum ?? 0)
    default: return shape.pattern?.includes('ns|us') ? '0s' : ''
  }
}

export function changeVariant(doc: Document, schema: Schema, value: Value, key: string, selected: Scalar) {
  const before = resolve(doc, schema, value)
  const next = { ...value, [key]: selected }
  const after = resolve(doc, schema, next)
  for (const name of Object.keys(before.properties ?? {})) {
    if (!Object.hasOwn(after.properties ?? {}, name)) delete next[name]
  }
  for (const choice of after.choices) next[choice.key] = choice.selected
  for (const name of after.required ?? []) {
    const item = after.properties?.[name]
    if (item && !isSet(next, name)) next[name] = name === 'x_padding_bytes' ? '100-1000' : initialValue(doc, item)
  }
  return next
}

export function changeForm(doc: Document, schema: Schema, value: any, index: number) {
  const target = alternatives(doc, schema)[index]
  if (target.type === 'array' && target.items && value != null &&
      alternatives(doc, target.items).some(item => basicType(item) === kindOf(value))) return [value]
  if (Array.isArray(value) && value.length && kindOf(value[0]) === basicType(target)) return value[0]
  const fields = firstFields(doc, target)
  if (typeof value === 'string' && fields.server?.['x-tag-reference']) return { server: value }
  if (target.type === 'string' && typeof value?.server === 'string') return value.server
  if (target.type === 'string' && typeof value === 'number') return String(value)
  if (target.type === 'integer' && typeof value === 'string' && value.trim() && Number.isSafeInteger(Number(value))) return Number(value)
  return initialValue(doc, target)
}

export function scalarProblem(shape: Schema, value: unknown): string {
  if (value == null) return ''
  if (shape.type === 'integer' && !Number.isSafeInteger(value)) return 'integerError'
  if (typeof value === 'number' && (!Number.isFinite(value) ||
    (shape.minimum != null && value < shape.minimum) || (shape.maximum != null && value > shape.maximum))) return 'rangeError'
  if (shape.pattern && typeof value === 'string' && !new RegExp(shape.pattern).test(value)) {
    return shape.pattern.includes('ns|us') ? 'durationError' : 'patternError'
  }
  return ''
}

export function schemaFor(doc: Document, scope: Scope, data: Value, excluded: string[] = []): Schema | undefined {
  const node = scope ? doc.$defs[scope] : doc
  if (!node) return
  const kind = data.type === 'core-failover' ? 'failover' : data.type
  const entity = ['Inbound', 'Outbound', 'Endpoint', 'Service', 'Provider'].includes(scope)
  if (scope === 'Outbound' && ['subscription', 'failover'].includes(data.type)) return
  const shape = resolve(doc, node, entity ? { ...data, type: kind } : data)
  const typeChoice = shape.choices.find(c => c.key === 'type')
  if (entity && typeChoice && !typeChoice.values.includes(kind)) return

  const hidden = new Set(excluded)
  if (!scope) {
    for (const name of ['$schema', 'inbounds', 'outbounds', 'services', 'providers', 'endpoints']) hidden.add(name)
  }
  if (entity) {
    hidden.add('tag')
    hidden.add('type')
    // The parent owns variant-specific migration, e.g. Snell v5 to v6.
    for (const choice of shape.choices) hidden.add(choice.key)
  }
  if (scope === 'Inbound') {
    hidden.add('tls')
    hidden.add('users')
    if (['bond', 'failover'].includes(kind)) hidden.add('inbounds')
  }
  if (scope === 'Service') {
    if (data.api_type !== 'client') hidden.add('tls')
    if (kind === 'node' || kind === 'manager') return
    if (kind === 'node-manager-api' || kind === 'manager-api') {
      for (const key of ['api_key', 'manager', 'protocol_type', 'server', 'server_port', 'keep_alive', 'keep_alive_timeout', 'cors']) hidden.add(key)
    }
  }
  if (scope === 'Outbound' && ['bond', 'failover'].includes(kind)) hidden.add('outbounds')
  if (scope === 'Outbound' && ['selector', 'urltest'].includes(kind)) {
    hidden.add('providers')
    hidden.add('use_all_providers')
  }
  if (scope === 'Endpoint' && data.awgManaged) hidden.add('peers')
  if (kind === 'call' && entity) {
    for (const key of ['join_link', 'cookies', 'email', 'password', 'mode', 'credentials_path', 'platform', 'read_buffer', 'max_buffered_amount']) hidden.add(key)
  }
  if (scope && !entity && !excluded.length) return node
  const properties = Object.fromEntries(Object.entries(shape.properties ?? {}).filter(([k]) => !hidden.has(k)))
  if (!Object.keys(properties).length) return
  return { type: 'object', properties, required: shape.required?.filter(k => !hidden.has(k)) }
}

export function secretPath(path: string) {
  return /(?:^|[.])(?:seed|psk|api_key|api_token|account_key|license_key|auth_str|mca_key|pin|zone_token|origin_ca_key|access_key(?:_id|_secret)?|auth_key|private_key|key|host_key|static_key|pre_shared_key|userkey|authorization|proxy-authorization|x-api-key|secret|password|token|security_token|cookies?|join_link|dsn|mesh_psk|submission_key|header_protection_key|mac_key|client_key|.*_password|.*_passphrase|.*_token)(?:[.[]|$)/i.test(path)
}

export function tagChoices(reference: string | undefined, store: Value, config: Value) {
  const tags = (items?: Value[]) => Array.isArray(items) ? items.map(v => v?.tag).filter(Boolean) : []
  switch (reference) {
    case 'inbound': return tags(store.inbounds)
    case 'outbound': return [...new Set([...tags(store.outbounds), ...tags(store.endpoints)])]
    case 'dns_server': return tags(config.dns?.servers)
    case 'rule_set': return tags(config.route?.rule_set)
    case 'network_namespace': return tags(config.network_namespaces)
    case 'certificate_provider': return tags(config.certificate_providers)
    case 'http_client': return tags(config.http_clients)
    default: return []
  }
}
