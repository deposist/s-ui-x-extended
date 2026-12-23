# Core services

[All topics](../INSTRUCTIONS-EN.md) · [Panel settings](fields.md) · [Core options](options.md) · [Glossary](glossary.md)

Open **Proxy → Services**. Give each service a unique tag. A service that accepts connections needs a local `listen` address and a free `listen_port`. One that connects elsewhere needs a remote `server` and `server_port`. The available types depend on your platform and build.

For a first connection, set up an inbound, an account and a working route. Add a service when you know which application or device will use it. To pair two S-UI panels, start with [Nodes](nodes.md). To investigate memory usage, see [diagnostics](core.md).

## Manage core nodes

These services let you manage cores separately or connect an external application. Before creating a controller, check existing nodes. S-UI may already maintain one for them.

| Service | Purpose | What to set |
| --- | --- | --- |
| `manager` | Stores nodes, users, groups and limits. | Tag it `office-manager`. Choose `sqlite` or `postgresql` in `database.driver`. Supply a separate database in `database.dsn`. SQLite needs a writable file. Keep the panel's own database separate. |
| `node-manager-api` | Connects nodes to the controller. | As a server, select the `manager`, then set the address, port, key and TLS. As a client, supply the corresponding remote address, port and credentials. |
| `node` | Receives assignments for one node. | Enter its assigned `uuid`, the controller or `node-manager-api` client tag, then the managed inbounds and limiters. |
| `manager-api` | Gives an application HTTP or gRPC access to the controller. | Match the application's `protocol_type`. In server mode, select the controller and listening address. In client mode, enter the remote host and port. |

### Test a connection between two cores

1. On the controlling machine create a `manager` with its own database. Check that the core starts and can write to it. Register a node with the controller and save its assigned UUID.
2. Create a `node-manager-api` in the `server` role. Set `manager` to the controller tag. Give it a separate single-line `api_key` and [TLS](tls.md). Restrict the port to the nodes that need it.
3. On the remote machine create a `node-manager-api` in the `client` role. Enter the reachable controller address, matching port, key and TLS verification settings. Tag it `to-office`. Switching roles resets the address and TLS fields.
4. On the remote machine create a `node` with its assigned UUID and select `to-office` as the controller. Select one existing inbound, such as VLESS. Check that a client assigned by the controller can connect.
5. To apply [limits](outbounds.md#limit-traffic-on-one-route), select speed controls in `bandwidth_limiters`, concurrent connection limits in `connection_limiters`, request frequency limits in `rate_limiters` and volume limits in `traffic_limiters`. Each tag must identify the corresponding limiter type.

Depending on the build, `node` can manage AnyTLS, HTTP, Hysteria, Hysteria2, Mixed, MTProxy, Naive, SOCKS, Trojan, TrustTunnel, TUIC, VLESS, VMess and SSH inbounds. Select only those the controller should manage.

`keep_alive` sets the check interval on the node API server. `keep_alive_timeout` limits the wait. For regular disconnects compare these with any intermediate proxy timeout. For a browser client, configure `cors` on `manager-api`. List trusted sites in `allowed_origins`, headers the page may read in `exposed_headers` and the permission lifetime in `max_age`.

## Give an application access

**API (`api`)** accepts requests from a compatible application on its own address and port. Set a `secret` for the app to send as a Bearer token. A blank secret turns off token checks. For browser access, specify trusted sites in `access_control_allow_origin`. An empty list allows all origins for this service. `access_control_allow_private_network` extends browser access to a private network.

Leave `dashboard` off when you use S-UI. These fields belong to an optional separate API client. `path` selects its directory, `download_url` its source, `http_client` the downloader and `update_interval` the refresh frequency. They do not change S-UI's address or appearance. [Clash API and V2Ray statistics](core.md) have their own settings.

**SSM API (`ssm-api`)** lets a compatible app manage Shadowsocks users. Enable `managed` on the Shadowsocks inbound. In `servers` map a request path such as `/office` to its tag, for example `ss-office`. Configure access and TLS. `cache_path` preserves users and traffic at a normal shutdown. Check the path the app calls and decide which system owns the user list so two systems won't overwrite each other's changes.

## Network services

### DERP for Tailscale

DERP relays traffic when two devices can't connect directly. Set `config_path` to the server configuration file and configure the port and TLS. Optional STUN helps discover public addresses. Its default is UDP port 3478. Check that the devices received the new relay information.

`verify_client_endpoint` and `verify_client_url` select where the relay checks permission to connect. For linked relays, put peers in `mesh_with` and supply a shared `mesh_psk` or `mesh_psk_file`. `home` controls the home page response. For instance, `blank` leaves it empty.

### Hysteria Realm

`hysteria-realm` helps Hysteria2 peers find one another when the server is behind NAT. Supply a reachable address, TLS and an entry in `users` with a name, token and optional simultaneous registration limit in `max_realms`.

Match `server_url`, `realm_id` and credentials under `realm` on the Hysteria2 peers. Check server registration first and client connectivity second. If registration succeeds without traffic, check UDP, `stun_servers`, IP family and `port_mapping`. HTTP/2 settings on the service control stream counts, receive windows and timeouts.

### Resolved

`resolved` accepts DNS configuration from other programs over a systemd-resolved compatible D-Bus interface. Check whether the usual address `127.0.0.53` and port `53` are already in use by the system resolver. Under **DNS** add a Resolved server and select the service tag. For ordinary use of the system resolver, a Local server will usually suffice.

## Share a USB device

`usbip-server` shares a device attached to one machine and `usbip-client` attaches it on another. Both need USB/IP support and OS permissions. Restrict server access to the intended machines, for example through a private network.

1. On the server choose the `default` source and select the device in `devices`. Check its `bus_id`, `vendor_id`, `product_id` and, if available, `serial`. A serial number helps distinguish identical devices.
2. On the client enter the server address and port, normally 3240. Select the device you want. An empty client list imports **all** shared devices.
3. Check that the device appears in the client's OS. If you move it to another USB socket, check the bus ID again. With `dynamic` a compatible application supplies devices over the API at runtime.

## CPU and memory

Use **Profiler** (`profiler`) for a short measurement. Set an unused local address and port, open `/debug/pprof/` on the server and stop the service when finished. Avoid an address already taken by `experimental.debug.listen`.

**OOM Killer** (`oom-killer`) monitors memory pressure and can close connections to free resources. `memory_limit` sets the ceiling, `safety_margin` the reserve and `min_interval` and `max_interval` the bounds on the check interval. Systems without native pressure monitoring need an explicit limit. Measure normal usage under load first. A large reserve relative to the limit can interrupt healthy connections.
