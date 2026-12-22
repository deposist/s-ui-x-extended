import { Dial } from './dial'
import { Listen } from "./inbounds"
import { iTls, oTls } from "./tls"

export const SrvTypes = {
  DERP: 'derp',
  Manager: 'manager',
  ManagerAPI: 'manager-api',
  Node: 'node',
  NodeManagerAPI: 'node-manager-api',
  Resolved: 'resolved',
  SSMAPI: 'ssm-api',
  OOMKiller: 'oom-killer',
  Profiler: 'profiler',
  API: 'api',
  HysteriaRealm: 'hysteria-realm',
  USBIPServer: 'usbip-server',
  USBIPClient: 'usbip-client',
}

type SrvType = typeof SrvTypes[keyof typeof SrvTypes]

interface SrvBasics extends Listen {
  id: number
  type: SrvType
  tag: string
  tls_id: number
}

// A service that only dials out has no listener, so it must not inherit the
// Listen fields (domain_resolver is a string on the listen side and an object on
// the dial side - extending both would make the type contradictory).
interface SrvClientBasics {
  id: number
  type: SrvType
  tag: string
  tls_id: number
}

export interface ManagerDatabase {
  driver: 'sqlite' | 'postgresql'
  dsn: string
}

export interface Manager extends SrvClientBasics {
  database: ManagerDatabase
}

export interface Node extends SrvClientBasics {
  uuid: string
  manager: string
  inbounds?: string[]
  connection_limiters?: string[]
  bandwidth_limiters?: string[]
  traffic_limiters?: string[]
  rate_limiters?: string[]
}

export interface ManagerAPICORS {
  allowed_origins?: string[]
  exposed_headers?: string[]
  max_age?: number
}

export interface ManagerAPI {
  api_type: 'client' | 'server'
  protocol_type: 'http' | 'grpc'
}

export interface NodeManagerAPI {
  api_type: 'client' | 'server'
}

export interface ManagerAPIServer extends SrvBasics, ManagerAPI {
  api_type: 'server'
  api_key: string
  manager: string
  tls?: iTls
  cors?: ManagerAPICORS
}

export interface ManagerAPIClient extends SrvClientBasics, Dial, ManagerAPI {
  api_type: 'client'
  api_key: string
  server: string
  server_port: number
  tls?: oTls
}

export interface NodeManagerAPIServer extends SrvBasics, NodeManagerAPI {
  api_type: 'server'
  api_key: string
  manager: string
  tls?: iTls
  keep_alive?: string
  keep_alive_timeout?: string
}

export interface NodeManagerAPIClient extends SrvClientBasics, Dial, NodeManagerAPI {
  api_type: 'client'
  api_key: string
  server: string
  server_port: number
  tls?: oTls
}

export interface DERP extends SrvBasics {
  tls: iTls
  config_path: string
  verify_client_endpoint?: string[]
  verify_client_url?: any[]
  home?: string
  mesh_with?: any[]
  mesh_psk?: string
  mesh_psk_file?: string
  stun?: any
}

export interface Resolved extends SrvBasics {}

export interface SSMAPI extends SrvBasics {
  servers: any
  cache_path?: string
  tls?: iTls
}

export interface OOMKiller extends SrvBasics {
  memory_limit?: string | number
  safety_margin?: string | number
  min_interval?: string
  max_interval?: string
}

export interface Profiler extends SrvBasics {}

export interface APIDashboard {
  enabled?: boolean
  path?: string
  download_url?: string
  http_client?: string
  update_interval?: string
}

export interface API extends SrvBasics {
  secret?: string
  access_control_allow_origin?: string[]
  access_control_allow_private_network?: boolean
  dashboard?: APIDashboard
  tls?: iTls
}

export interface HysteriaRealmUser {
  name: string
  token: string
  max_realms?: number
}

export interface HysteriaRealm extends SrvBasics {
  users: HysteriaRealmUser[]
  idle_timeout?: string
  keep_alive_period?: string
  stream_receive_window?: string | number
  connection_receive_window?: string | number
  max_concurrent_streams?: number
  tls?: iTls
}

// USBIPServerServiceOptions: listen plus the device provider. `default` serves the
// devices listed here; `dynamic` lets the server pick devices at runtime.
export interface USBIPDeviceMatch {
  bus_id?: string
  vendor_id?: number
  product_id?: number
  serial?: string
}

export interface USBIPServer extends SrvBasics {
  provider?: '' | 'default' | 'dynamic'
  devices?: USBIPDeviceMatch[]
}

// USBIPClientServiceOptions: dial the remote USB/IP server and re-export the
// selected devices locally.
export interface USBIPClient extends SrvClientBasics, Dial {
  server: string
  server_port: number
  devices?: USBIPDeviceMatch[]
}

type InterfaceMap = {
  manager: Manager
  node: Node
  'manager-api': ManagerAPIClient | ManagerAPIServer
  'node-manager-api': NodeManagerAPIClient | NodeManagerAPIServer
  derp: DERP
  resolved: Resolved
  'ssm-api': SSMAPI
  'oom-killer': OOMKiller
  profiler: Profiler
  api: API
  'hysteria-realm': HysteriaRealm
  'usbip-server': USBIPServer
  'usbip-client': USBIPClient
}

export type Srv = InterfaceMap[keyof InterfaceMap]

const defaultValues: Record<SrvType, Srv> = {
  manager: { type: 'manager', id: 0, tag: '', tls_id: 0, database: { driver: 'sqlite', dsn: 'fleet.db' } },
  node: { type: 'node', id: 0, tag: '', tls_id: 0, manager: '', uuid: '' },
  'manager-api': { type: 'manager-api', id: 0, tag: '', tls_id: 0, api_type: 'server', protocol_type: 'http', listen: '127.0.0.1', listen_port: 9091, api_key: '', manager: '' },
  'node-manager-api': { type: 'node-manager-api', id: 0, tag: '', tls_id: 0, api_type: 'server', listen: '127.0.0.1', listen_port: 9093, api_key: '', manager: '' },
  derp: <DERP>{ type: 'derp', config_path: '', tls_id:0 },
  resolved: <Resolved>{ type: 'resolved', listen: '::', listen_port: 53 },
  'ssm-api': <SSMAPI>{ type: 'ssm-api', tls_id: 0, servers: {} },
  'oom-killer': { type: 'oom-killer', id: 0, tag: '', min_interval: '30s', max_interval: '5m' } as OOMKiller,
  profiler: { type: 'profiler', id: 0, tag: '', listen: '127.0.0.1', listen_port: 8964 } as Profiler,
  api: { type: 'api', id: 0, tag: '', listen: '127.0.0.1', listen_port: 9090, tls_id: 0 } as API,
  'hysteria-realm': { type: 'hysteria-realm', id: 0, tag: '', listen: '::', listen_port: 0, tls_id: 0, users: [] } as HysteriaRealm,
  // USB/IP is a local device server, so it defaults to the loopback address: an
  // operator who wants it reachable has to widen `listen` deliberately.
  'usbip-server': <USBIPServer>{ type: SrvTypes.USBIPServer, id: 0, tag: '', tls_id: 0, listen: '127.0.0.1', listen_port: 3240, provider: 'default', devices: [] },
  'usbip-client': <USBIPClient>{ type: SrvTypes.USBIPClient, id: 0, tag: '', tls_id: 0, server: '', server_port: 3240, devices: [] },
}

export function createSrv<T extends Srv>(type: string, json?: Partial<T>): Srv {
  // The partial is spread over the type's own defaults. Services do not share one
  // shape (listen vs dial only), so the spread cannot be proven assignable to the
  // Srv union here; each type's default above is the type-level guarantee.
  const base = structuredClone(defaultValues[type] ?? {})
  if (isControlAPI(type) && json && 'api_type' in json && json.api_type === 'client') {
    return { type, id: 0, tag: '', tls_id: 0, api_key: '', server: '', server_port: ('listen_port' in base ? base.listen_port : 0),
      ...(type === SrvTypes.ManagerAPI ? { protocol_type: 'http' } : {}), tls: {}, ...json } as Srv
  }
  return { ...base, ...(json || {}) } as Srv
}

export function isControlAPI(type: string) {
  return type === SrvTypes.ManagerAPI || type === SrvTypes.NodeManagerAPI
}

export function serviceListens(service: Srv): boolean {
  return ![SrvTypes.Manager, SrvTypes.Node, SrvTypes.OOMKiller, SrvTypes.USBIPClient].includes(service.type)
    && !('api_type' in service && service.api_type === 'client')
}

export function switchAPIRole(service: Record<string, any>, role: 'client' | 'server') {
  if (!isControlAPI(service.type) || role === service.api_type) return
  const common = {
    id: service.id, tag: service.tag, api_key: service.api_key, api_type: role,
    ...(service.protocol_type ? { protocol_type: service.protocol_type } : {}),
  }
  const next = createSrv(service.type, common)
  for (const key of Object.keys(service)) delete service[key]
  Object.assign(service, next)
}

export function controlError(data: Record<string, any>): string {
  if (data.type === SrvTypes.Manager && (!data.database?.dsn?.trim() || !['sqlite', 'postgresql'].includes(data.database?.driver))) return 'databaseRequired'
  if (data.type === SrvTypes.Node && !data.uuid?.trim()) return 'idRequired'
  if (isControlAPI(data.type)) {
    if (!data.api_key?.trim() || /[\r\n]/.test(data.api_key)) return 'keyRequired'
    if (data.api_type === 'client' && (!data.server?.trim() || !Number.isInteger(data.server_port) || data.server_port < 1 || data.server_port > 65535)) return 'serverRequired'
  }
  if ((data.type === SrvTypes.Node || data.api_type === 'server') && !data.manager?.trim()) return 'managerRequired'
  return ''
}
