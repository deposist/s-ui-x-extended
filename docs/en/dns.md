# DNS and DNS rules

[All topics](../INSTRUCTIONS-EN.md) · [Panel settings](fields.md) · [Core options](options.md) · [Glossary](glossary.md)

DNS turns a name into an address. To reach `wiki.example.org`, a client needs the right answer and a route to that address. If the answer is correct but the site won't open, check the [route](routing.md), port and server.

These settings affect queries handled by the core. A browser with its own resolver may send the core only an IP address. Changing the panel's DNS won't change that browser's answer.

## Resolve office names

Suppose `corp.example.org` belongs to the company network and only its DNS server at `10.20.0.53` knows the internal names.

1. Check that S-UI's server can reach that address, perhaps over an [office VPN](tunnels.md). Record the current final DNS server.
2. Open **Network → DNS → Add DNS server**. Select UDP, tag it `office-dns`, enter `10.20.0.53` and port `53`. If you need a particular outbound to reach it, select it in `detour`. Save the entry.
3. Add a DNS rule for domain suffix `corp.example.org`. Select action `route` and server `office-dns`. Save and move it above any broader rule.
4. Check the final DNS server for other names. If the list was empty and the system resolver works for everything else, add a Local server tagged `system-dns` and select it as final. Without an explicit choice, the core uses the first server.
5. Save the page. From a connected client, look up an internal and an external name. Check that connections to the returned internal addresses also take the office route.

## Choose a resolver

| Type | When to use it | What to check |
| --- | --- | --- |
| Local | The system resolver already works. | `prefer_go` selects the built-in resolver. `neighbor_domain` sets local suffixes such as `.local`. |
| Hosts | You know the addresses in advance. | Set `path` to a file on the server or enter names and addresses in `predefined`. |
| UDP or TCP | You have a conventional DNS server's IP. | Enter `server` and `server_port`, usually 53. Try TCP if UDP queries fail. |
| TLS | The provider offers DNS over TLS. | The usual port is 853. Check `tls.server_name`, especially when connecting by IP. |
| HTTPS | You have a URL such as `https://dns.example.org/dns-query`. | Enter `dns.example.org`, `443` and `/dns-query` separately. Check the method and any headers. |
| H3 or QUIC | The provider supports HTTP/3 or DNS over QUIC. | Both need UDP. Check the TLS name and port, plus the path for H3. |
| SDNS | You have a DNS stamp. | Paste the complete string in `stamp`. Check the encoded server and protocol. |
| DHCP | Use the resolver assigned by a network. | Select the interface that receives its settings over DHCP. |
| mDNS | Find devices on a LAN. | Check the interface and local domain. Multicast must reach that segment. |
| Resolved | You use the [Resolved service](services.md#resolved). | Select its tag in `service` and decide whether to accept its default resolvers. |
| Tailscale, OpenVPN or OpenConnect | A VPN has its own names. | Select the `endpoint`. `accept_default_resolvers` accepts its default DNS servers. `accept_search_domain` accepts search domains. |
| Fallback | Another resolver should answer if the first fails. | List tags under `servers`. `sequential` tries them in order. `parallel` sends the query to several servers at once. |
| FakeIP | A connection must keep its domain association, often with TUN. | Use separate `inet4_range` and `inet6_range` outside your networks. Traffic to the assigned addresses has to come back to this core. |

## Avoid a lookup loop

To connect to `dns.example.org` over HTTPS, the core needs its IP. If that very server is supposed to supply the IP, the first lookup stalls.

Add an already reachable resolver, such as Local, and select its tag as the HTTPS server's `domain_resolver`. Alternatively, put the provider's known IP in `server` and keep its certificate name in `tls.server_name`. The outbound used to reach DNS must also start without this lookup. `route.default_domain_resolver` sets the general resolver for outbound hostnames.

## Match queries and choose an answer

In addition to the [usual conditions](routing.md#match-the-right-requests), DNS rules can match `query_type`. An `A` query asks for IPv4, `AAAA` for IPv6 and `TXT` for text. `query_dnssec` checks whether the client requested DNSSEC. `query_client_subnet` checks a subnet supplied in the query.

| Action | What happens |
| --- | --- |
| `route` | Ask the selected resolver and use its answer. |
| `route-options` | Change processing, for example by disabling the cache for one test domain, then continue. |
| `reject` | Refuse the query. With `drop`, the app may keep trying until it times out. |
| `predefined` | Return a fixed reply. Choose `NXDOMAIN` for a missing name, or set `answer` to a record such as `printer.corp.example.org. IN A 10.20.0.15`. |
| `evaluate` | Ask a resolver and save the answer for another rule to inspect. Give the answer a tag if needed. |
| `respond` | Return an answer that a previous `evaluate` obtained for this query. |

### Check the first answer before using it

1. For a test domain, create an `evaluate` rule with `office-dns` and response tag `from-office`.
2. In the next rule for the same domain, set `match_response = from-office`, `ip_cidr = 10.20.0.0/16` and action `respond`.
3. Decide what to do with other answers for the domain. For private names, choose a second internal resolver to avoid sending them outside the company. Test a known name and a missing one.

Use `response_rcode` to check the result code and `response_answer`, `response_ns` or `response_extra` for individual sections. `ip_accept_any` requires at least one address. `match_response = true` examines the last untagged answer.

Start with normal ordering. `race` lets matching response rules act as results arrive. `speculative` sends the next query while earlier replies are still being evaluated. Another resolver may see the name. You can't enable both modes in the same rule.

## When an address will not change

After moving a site, compare the authoritative answer with the one your app receives. The app, OS, core and upstream resolver can all keep a copy. The record's TTL is its lifetime in seconds.

- Try `disable_cache` temporarily for one test domain. `cache_capacity` limits the number of entries. The core ignores values below 1024.
- `disable_expire` keeps records beyond their TTL. Leave expiration enabled for changing addresses.
- `optimistic` returns a recently expired answer while refreshing it in the background. With `true` the age limit is three days. For another limit set `enabled` and `timeout` in an object. This mode conflicts with `disable_cache` and `disable_expire`. Use `disable_optimistic_cache` for an exception in a rule.
- `rewrite_ttl` overrides the TTL in seconds. Zero explicitly sets a zero lifetime. Remove the field to keep the original. A server or query `timeout` limits how long to wait for an answer.
- `reverse_mapping` remembers names for IPs in the core's replies. Several sites can share one IP. For FakeIP, [save the mappings](core.md) to keep them across restarts.

## Some sites fail over IPv6

`prefer_ipv4` and `prefer_ipv6` express a preference. `ipv4_only` and `ipv6_only` exclude the other family. If IPv6 is unreliable, compare results with `prefer_ipv4` and check the route. A strict setting can make a site with only the other address family unreachable.

`client_subnet` supplies a subnet to help a resolver select a nearby server. The resolver will see that subnet. `remove_client_subnet` removes it for matching queries.
