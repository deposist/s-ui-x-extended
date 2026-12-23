# Inbounds and protocols

[All topics](../INSTRUCTIONS-EN.md) · [Panel settings](fields.md) · [Core options](options.md) · [Glossary](glossary.md)

An inbound is where the server accepts a connection. A public subscription URL gives an app its settings. The host and port inside that profile are where the app actually connects. You can run both services on the same machine with different listeners.

## Open an inbound

1. In **Proxy → Inbounds**, add the protocol supported by the receiving app. Give the inbound a unique tag, for example `phone-in`. Rules, clients and other records refer to this tag.
2. On the server side, choose a local address and unused port. `127.0.0.1` accepts connections only from the same host. A public address behind NAT may belong to the router, so bind the local address and arrange forwarding on the router.
3. On the client side, enter the domain or IP and port reachable from the device. If a router maps public port 443 to local port 8443, publish 443. Open the correct TCP or UDP port.
4. Attach the [TLS profile and transport](tls.md) the protocol needs. Save, check that the core is running, then [assign a client](clients.md). Refresh the subscription and try one request over the new connection.

An inbound can exist without granting access to a particular client. Check the assignment, credentials and limit on the client record. Use a separate test account so you can recognize its traffic.

## Choose a protocol

| Protocol | What to match on both ends |
| --- | --- |
| VLESS | UUID, flow, TLS and transport. If you use VLESS encryption, pair the server’s `decryption` with the client’s `encryption`. |
| VMess | UUID, `alter_id`, security mode and time. Check the imported port and whether the app verifies the certificate. |
| Trojan | Password and TLS. `fallback` and `fallback_for_alpn` send other eligible connections to a different service on that port. |
| Shadowsocks | Encryption method and key. For a multi-user setup check both the server key and the individual user credentials. For external user management see [SSM API](services.md#give-an-application-access). |
| AnyTLS | Password, certificate and server name. Start with the standard padding and idle-session settings. |
| Hysteria or Hysteria2 | Choose the same generation. Check UDP, TLS, authentication, bandwidth units and any obfuscation password. A port range must reach the listener on every selected port. |
| TUIC | Match the version, user credentials, TLS and QUIC settings. Confirm UDP reachability before changing congestion control. |
| Naive | Match authentication and the supported HTTP transport. Verify that the chosen build offers the direction you need. |
| SOCKS, HTTP or Mixed | Use for an application with proxy settings. Mixed accepts both families. Restrict the listener to the intended machines and set credentials before sharing access. |
| SSH | Supply the account and matching password or key. Verify the server host key. A private authentication key stays with its owner. |
| Mieru | Match the transport, port or port ranges, account and traffic settings. Use the controls in the Mieru form. |
| Snell | Match version, PSK, mode and obfuscation. Version 6 needs a PSK of 12–255 bytes. Give each assigned client a distinct user key of 1–255 bytes. Shared-key mode cannot be combined with assigned clients. |
| Sudoku | Match protocol keys and the HTTP masking configuration. Treat keys as credentials. Use an app that understands the selected profile. |
| TrustTunnel | Match the account, TLS name and network settings. Test before disabling path MTU discovery. |
| MTProxy | Use a Telegram-compatible profile and secret. For a rejected authentication attempt, temporarily look at debug logs. |
| ShadowTLS | Pair the same version and handshake destination. Check how the protected connection reaches the next inbound. |

Use the [type index](options.md) to see optional fields for each direction. Check [format support](subscriptions.md#which-link-to-send) before promising a QR code or a Clash profile.

### A proxy for one app on this server

Create a Mixed inbound on `127.0.0.1` and a free port such as `1080`. In the app select SOCKS5 or HTTP and enter that address and port. Open a site and check the connection log. Inside a different container, `127.0.0.1` points to the container itself. Use a shared private network between the two containers.

### Hysteria2 works on Wi-Fi but fails on mobile data

Test with the same phone profile and one port. If all traffic stops when you change networks, check whether UDP reaches the server. If the connection opens but large responses fail, compare the path MTU on both networks. For a profile that rotates ports, check the whole port range and any forwarding rules before enabling rotation again.

## Special inbounds

**Call** connects through a room. Select a provider supported on both ends. A hosting inbound can leave the room link blank when the provider can create one. The core logs the room link. A joining outbound needs a link. Bitrix can only join. For Dion, supply both email and password for reauthentication or leave both empty. For Blink, enter a local JSON file name or the required session values. WB Stream needs the hosting account’s access cookie. Use only your own account and protect the room link, log and credentials.

**Direct** can forward connections to a specific address or port. **Bond** combines channels and **Core Failover** works with its matching peer. Check the tags of the component inbounds and the settings on [the other side](outbounds.md#choose-a-group). **Cloudflared** uses a tunnel token and separate connection settings for control and tunnel traffic.

**TUN**, **redirect** and **TProxy** intercept traffic from the host or a gateway. They need matching operating system routes and permissions. Begin with a [small test subnet](tunnels.md#test-tun-on-one-subnet) and keep a way to reach the server outside that route.

## When to change socket options

| Symptom | Where to look |
| --- | --- |
| Port already in use | Find the listener on that address, including the panel, subscriptions and other inbounds. A reuse flag cannot resolve an accidental conflict between different services. |
| Works on the server only | Check `listen`, `listen_port`, the public profile, firewall and port forwarding. |
| Idle connections disappear | Compare TCP keepalive and `udp_timeout` with the proxy or router timeout. TCP and UDP use different controls. |
| Large packets fail | Check MTU and fragmentation along the actual path. Start with one connection before changing `udp_fragment`. |
| Traffic arrives on the wrong interface | Review `bind_interface`, `routing_mark` and `netns` against the host’s routing policy. |
| Another inbound should process a request | Use `detour` only with compatible inbounds. Ensure the chain does not point back to itself. |

Use **Additional core options** for fields such as TCP Fast Open or multipath TCP. Their effect depends on operating system and peer support. Verify both a new connection and the intended application after changing them.
