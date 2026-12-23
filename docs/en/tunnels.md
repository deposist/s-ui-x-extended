# Endpoints and tunnels

[All topics](../INSTRUCTIONS-EN.md) · [Panel settings](fields.md) · [Core options](options.md) · [Glossary](glossary.md)

An endpoint joins the server to another network. Before you start, find out which addresses the network uses and what the other side expects. A tunnel can be connected even when no traffic has a route through it. Test one address before changing the default route.

## Give a phone an AmneziaWG profile

Suppose the phone should connect to `vpn.example.org:51820` and you have `10.77.0.0/24` available for the tunnel. Check that the range is free on both the home and office networks and that the domain points at your server.

1. Under **Proxy → Endpoints**, add a WireGuard endpoint. Give it tag `phones-wg`, address `10.77.0.1/24`, port `51820` and the server key. Enable AmneziaWG and choose a profile the phone app supports.
2. Enable the managed AWG server (`managed`). Put `vpn.example.org:51820` in `publicEndpoint`. Use the external port if the router translates it. Allow **UDP** and forward it to the listening port if necessary.
3. In `dns` enter one or more comma-separated DNS IPs the phone can reach. For internal names, include a resolver that knows them. Set the number of devices per client in `defaultDeviceLimit`. The form suggests three when you enable management.
4. Decide [which traffic to send](#all-traffic-or-just-the-office) and save the endpoint. S-UI will add devices to the managed peer list.
5. Open the client in **Proxy → Clients**. Assign the server under **AmneziaWG 3.0 servers** and save. Reopen the record and create a device under **AmneziaWG 3.0 devices**. Give it a name like “Anna's phone” and, if necessary, a future expiry date.
6. Import the QR code or downloaded `.conf` file on the phone. Turn on the tunnel, check the device status and open an office resource. Give the laptop its own device entry so you can revoke it separately.

**Lost phone?** Open its entry and revoke it. To replace the keys on a device you still have, rotate them and import the profile again. The old QR code has the old keys. After changing the public endpoint, client routes, MTU or AmneziaWG settings, distribute fresh profiles to the affected devices.

### All traffic or just the office

| Goal | Client AllowedIPs (`clientAllowedIPs`) |
| --- | --- |
| Send everything through the server | Leave it empty. The profile gets `0.0.0.0/0` and `::/0`. Test both IP families. |
| Reach only office addresses | Enter `10.20.0.0/16`. If office DNS is outside that subnet, include its address too, for example `10.30.0.53/32`. |
| Reach one host | Add its IPv4 address with `/32` or IPv6 address with `/128`. |

This decides which packets the **phone sends to the server**. The server's [routing rules](routing.md) decide what happens next. For a site with several addresses or a shared content delivery network, a list of IPs may behave differently from a domain rule.

`clientKeepalive` sends a small periodic message so the router remembers the connection. You can set 0 to 3600 seconds. In a managed profile, 0 keeps the standard 25 seconds.

### The device stays pending

Check whether the core applied the change, the client is enabled and the device has time left. Compare the public endpoint, UDP port and last handshake. The interface needs an IPv4 subnet with room for devices. For example, `10.77.0.1/24` has space and `10.77.0.1/32` has none. If the handshake succeeds but large transfers stall, try MTU 1280 on a test profile and reimport it.

### Understand the AmneziaWG profile

Keep the profile consistent at both ends. Save a working copy before using random values. Devices already provisioned may need new profiles.

| Fields | Meaning |
| --- | --- |
| `jc`, `jmin`, `jmax` | Extra packet count and size range. The minimum cannot exceed the maximum. The Mobile preset suggests three packets of 40 to 70 bytes. |
| `s1` through `s4` | Extra sizes for four packet types. The final sizes must differ. The form identifies collisions. |
| `h1` through `h4` | Packet identifiers or ranges. Use non-overlapping values starting at 5. |
| `i1` through `i5` | Additional packets sent before connecting. Keep these empty unless the agreed profile calls for them. |
| `header_protection_key` | The profile requires a 32-byte key encoded in Base64 and `s1` through `s4` of at least 12. Distribute updated profiles after a key change. |
| `content_padding_addition`, `random_trailers`, `disable_cookies` | Control padding, extra trailing data and cookie handling. Check that the device app supports them. |
| `rekey_after_time`, `reject_after_time`, `rekey_timeout`, `keepalive_timeout`, `max_handshake_attempts` | Set when session keys are replaced and retired, the wait between attempts and the maximum attempts. Time fields accept seconds or a range. |

## WireGuard with manual peers

For an existing router, create an endpoint with device management off. Set this side's tunnel address, `private_key` and listening port. Under `peers` enter the **remote** router's public key, address, port and the networks behind it in `allowed_ips`. If you use a `pre_shared_key` it must match on both sides.

For a peer at `10.77.0.2` serving `10.20.0.0/16`, put `10.77.0.2/32` and `10.20.0.0/16` in its entry. Add the return route on the second router. Test the peer first, then one host behind it. Use `persistent_keepalive_interval` if a router drops idle sessions.

### WARP

Choose WARP for a compatible profile. Check `profile` and the **remote** address and port. `listen_port` is local. To keep the acquired profile after a restart, set `store_warp_config` in the [core cache](core.md). Start with a rule for a single test domain.

## Tailscale

Select a persistent `state_directory`, a `hostname` and an authentication method. If you operate a control server, specify `control_url`. Once connected, check that the device appears on the intended network. Use `ephemeral` for a temporary device.

- `accept_routes` accepts routes offered by peers. `advertise_routes` publishes networks available through this server. The network administrator may need to approve them.
- `exit_node` selects another device as a gateway. `advertise_exit_node` offers this server as one. `exit_node_allow_lan_access` controls access to your LAN while using an exit node.
- `system_interface` creates an OS interface. Set its name and MTU separately. Check `listen_port` for incoming connections and `relay_server_port` and `relay_server_static_endpoints` for relaying.
- Enable `ssh_server` or set `taildrop_directory` only if you need remote login or file delivery. For internal names add a [Tailscale DNS server](dns.md#choose-a-resolver) and select this endpoint.

## OpenVPN

**Using an office profile?** Choose `openvpn-client`. Copy `servers`, ports and network types from the profile's `remote` entries. Supply credentials, a trusted certificate and any client certificate and key. Match `auth`, `data_ciphers` and `control_wrap`. Check the key direction for `tls_auth`. With multiple addresses, `remote_random` changes the order of attempts.

For office subnets only, check `redirect_gateway`, `route_no_pull`, `pull_filters` and `routes`. The first controls the default route, the second blocks pushed routes and the filters accept or reject specific instructions. After connecting, check your external IP, the office site and company DNS.

**Hosting your own server?** In `openvpn-server` set the address and port, TCP or UDP, tunnel addresses, mode and TLS. Review `verify_client_certificate` and the users. Set the routes and DNS to deliver under `push`. `max_clients` limits simultaneous clients and `duplicate_cn` allows reuse of a certificate name. Check address allocation on two devices.

For idle disconnects check `ping_interval` and `ping_restart`. For large packet issues check `mtu` and `mss_fix`. Copy compression, static key, renegotiation and compatibility settings from the agreed profile.

## OpenConnect

For a corporate gateway, enter its address, server `flavor`, `auth_group` and the credentials your administrator supplied. Check the `token` mode for multi-factor authentication. `form_entries` supplies extra form answers. An existing `cookie` grants access to a live session and may expire.

If it connects and drops, compare with UDP disabled via `no_udp`. Check `dpd_interval` and `reconnect_timeout`. CSD, HIP, TNCC and Fortinet checks depend on your organization's requirements. Use the settings and trusted files your administrator provides.

## The core's VPN server and client

`vpn-server` and `vpn-client` work as a pair. Give the server an IPv4 address, a list of users and an `inbounds` JSON array of complete inbound objects. Each user needs an address and UUID key. On the client, enter the matching address and `key`. In `outbound` supply one complete outbound object, including its protocol type and connection details. A tag on its own does not describe the transport. `default_gateway` sets the gateway. Test the peer address, then the network behind it. These endpoints require their own profiles.

## Test TUN on one subnet

Create TUN under **Proxy → Inbounds**. It captures traffic from the host itself. On a remote machine, keep console access available so you can reverse the change.

1. Choose an unused interface address with a prefix and set `interface_name`. When enabling `auto_route`, restrict `route_address` to a test network such as `10.20.0.0/16`. Exclude the management path and the connection server in `route_exclude_address`.
2. Check that the core's outgoing connections use the right physical interface. Review [default network settings](routing.md#default-network-settings) and add rules for this inbound.
3. Test a host inside the subnet and one outside it before extending the scope. If the panel becomes unreachable, undo the change from the console.

`auto_redirect` adds system redirection on supported platforms. `strict_route` tightens route handling. The `include_*` and `exclude_*` filters select interfaces, users, apps or devices depending on the OS. `stack` chooses the packet handler. `dns_mode` and `dns_address` control DNS interception. Change Linux marks and table numbers only if they conflict with existing system rules.
