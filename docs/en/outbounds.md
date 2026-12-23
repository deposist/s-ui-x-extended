# Outbounds, groups and providers

[All topics](../INSTRUCTIONS-EN.md) · [Panel settings](fields.md) · [Core options](options.md) · [Glossary](glossary.md)

An **outbound** is the next hop for a connection. A website can open from this server, through an office proxy or through a group of servers. After saving an outbound, select its tag in a [rule](routing.md) or as the final outbound. Until then, an existing route may continue to handle the traffic.

## Send one site through the office

1. In **Proxy → Outbounds**, create `office-out`. If your office gave you a SOCKS5 proxy, select SOCKS, version 5, then enter the host, port and any credentials it requires.
2. Test the outbound from the panel server. If the proxy has an internal hostname, check that the server can [resolve it](dns.md#avoid-a-lookup-loop).
3. Add a [rule for the site](routing.md#route-one-site) with action `route` and outbound `office-out`. Leave the final outbound unchanged.
4. Open the site from the client app. Find the new connection in the log and check for `office-out`. Open an unrelated site to make sure it still takes its usual route.

For two hops, select A as the `detour` on outbound B. The core will connect to B through A. Check that A can reach B and does not point back to B. Clear the detour to remove the extra hop.

## Pick a type

| What you have | What to enter |
| --- | --- |
| Internet access on this server | Give **Direct** a tag. On a server with a single route, leave the interface and source address blank. |
| Traffic to stop | **Block** stops traffic sent to this outbound. A rule with action `reject` also lets you choose how to refuse the connection. |
| An HTTP or SOCKS proxy | For HTTP, check TLS, path and headers. For SOCKS, match the version. Check the proxy's UDP support before routing calls or games through it. |
| A single connection link | Paste a compatible link into `link` in **Parser**. To enter it manually, select the protocol named in the link. Keep the link private. |
| VLESS, VMess, Trojan, Shadowsocks, Naive, AnyTLS, Hysteria, Hysteria2 or TUIC | Match the [protocol](connections.md), host, port, credentials, [TLS and transport](tls.md). For Hysteria port hopping, match `server_ports` and `hop_interval`. |
| SSH, Snell, Mieru, TrustTunnel, ShadowTLS or Sudoku | Copy the settings from a working profile. For SSH, specify a user and authentication method and verify the host key. Elsewhere, check the version and mode at both ends. |
| A MASQUE gateway | Check the profile, TLS, addresses and `allowed_ips`. `use_http2` changes HTTP mode. `system` controls use of a system interface. Start with one subnet. |
| A local Tor installation | Set `executable_path`, a separate writable `data_directory` and any required `torrc` options. Check permissions under the account that runs S-UI. |
| A network bridge | For **Bridge**, select the bridge name and interface. Choose unused rule and table numbers. Check which interface carries your own administrator session first. |
| A meeting invitation | For **Call**, select the provider, paste the room URL into `join_link` and match the [receiving side](connections.md). |
| Several routes | Choose a group below. Use a provider if the same list feeds several groups. |

## Choose a group

| Goal | How it works |
| --- | --- |
| Pick a server yourself | Add outbounds or providers to **Selector**. Set `default` for the first choice. You can change it through the [Clash API](core.md). |
| Prefer a low latency server | **URLTest** measures the same URL through each candidate. Set the interval and a `tolerance` in milliseconds. A tolerance of 50 ms avoids switches over a few milliseconds. |
| Try the next server when a connection fails | Put the outbounds in order in **Fallback**. `blacklist_timeout` sets how long to skip a failed outbound. The default is one minute. |
| Return to the preferred route after it recovers | In the panel's **Failover**, put the main outbound first and the backups in priority order. Periodic checks decide where new connections go. Existing sessions can break. |
| Recover a session between two compatible cores | **Core Failover** (`core-failover` in S-UI) requires a matching inbound on the peer. `sequential` tries paths in order, `cycle` rotates them and `delay` spaces out attempts. |
| Share traffic across several paths | Configure **Bond** at both ends. Set `count` and the `download_ratio` and `upload_ratio` weights for each member. Weights of 2 and 1 express a preference. Actual speeds also depend on each path. |

In Selector and URLTest, **Interrupt existing connections** forces apps to reconnect after a switch. Leave it off if you want a call to finish on the old path while new connections use the new one.

### The main route keeps dropping for a few seconds

Create a Failover group with `main-out` and `standby-out`. Enable automatic switching and choose a test page that both can reach. Try an interval of `30s` and two successful checks before switching back. That way, a single good response won't send everyone back to a flaky connection. The form accepts intervals of at least five seconds.

If all checks fail, `hold_current` keeps the current selection, `block` stops traffic and `direct` lets it leave from this server. Choose `block` if office traffic must stay on company routes. Check the test page itself before treating simultaneous failures as an outage across all servers.

## Use a provider's subscription

**For a main server and one backup**, add a **Subscription** outbound. Paste the URL, load the servers and select the main server and, optionally, a different backup. Set the refresh interval, for example `1h`, separately from the health checks. The shortest list refresh interval is one minute. If a selected server disappears from a refresh, S-UI keeps the previous configuration. Check the source and select a current server.

The `User-Agent` identifies the downloader to the provider. Set the HWID, device model, OS and version if the provider binds access to a device. A blank HWID is omitted. S-UI saves an automatically assigned ID. Replacing it may consume another device slot.

**For a shared list**, open **Proxy → Providers** and create a source tagged `office-list`.

| Source | What to enter |
| --- | --- |
| Inline | A JSON array of outbound objects. The example below adds one direct connection. |
| Local | A file path as seen by the server. For Docker, use the path inside the container and check read permissions. |
| Remote | Set the list URL, any required headers, `user_agent` and `update_interval`. The default refresh is once a day. Use `download_detour` to fetch the list through an existing outbound. |

```json
[
  { "type": "direct", "tag": "office-local" }
]
```

Save the provider, create a Selector or URLTest and select `office-list` under **Providers**. Choose **Use all providers** to include other lists too. In the routing rule, select the **group's tag**. The provider tag identifies the list.

- `include` and `exclude` filter names with regular expressions. For example, `^office-` keeps names beginning with `office-`. For an empty group, remove the filters temporarily and check the names after emoji removal.
- For `health_check`, specify a test URL, interval and timeout. Until the first result arrives the status may be unknown. A successful result only confirms access to that URL.
- `override_dialer_options` changes how the core connects to the list's servers. If the entire list disappears, make sure the downloader can reach it before any of its servers exist.

## Limit traffic on one route

Use a [client quota](clients.md) for a monthly allowance. An outbound limiter is useful when only part of someone's traffic should count, such as downloads through a dedicated inbound.

| Outbound | What it limits |
| --- | --- |
| `bandwidth-limiter` | `speed` limits uploads, downloads or both. All matching connections share a `global` limit. The `connection` strategy groups traffic by the selected unit. |
| `connection-limiter` | Concurrent connections. With `count = 5`, a slot must become free before another connection can go through. |
| `rate-limiter` | New requests per period. For 20 per minute, use `count = 20` and `interval = 1m`. |
| `traffic-limiter` | Data volume. This version takes quota policy from the [core manager](services.md). Use the client record for a standalone allowance. |

Choose the strategy and, where available, `connection_type`. With `source_ip`, devices behind the same router may share a limit. Use `users` for individual exceptions. The `manager` strategy takes policy from the manager. Inside `route`, set `final` to the next outbound, such as `office-out`. Save, then route the relevant traffic to the limiter. Test one matching request and one outside the rule.

## Choose a source address

`bind_interface` selects a network adapter. `inet4_bind_address` and `inet6_bind_address` select local source addresses. `connect_timeout` limits how long to wait and `domain_resolver` chooses who looks up the remote host. On supported systems, `network_strategy`, `network_type` and `fallback_network_type` set network preferences. `fallback_delay` delays the second attempt. If binding breaks a working route, check the interface's IP and its route to the server.
