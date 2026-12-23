# Routing and regional presets

[All topics](../INSTRUCTIONS-EN.md) · [Panel settings](fields.md) · [Core options](options.md) · [Glossary](glossary.md)

When a request for `wiki.example.org` reaches the server, the core reads the rules from top to bottom. Some rules look up an address or identify a protocol. Others pick an outbound or refuse the connection. If no rule makes a final decision, `route.final` handles it. Set this explicitly so reordering outbounds won't change the default route.

## Route one site

Suppose employees need the office connection for `wiki.example.org` and want to keep their usual route for everything else.

1. Create and test an [outbound tagged `office-out`](outbounds.md#send-one-site-through-the-office).
2. Open **Network → Rules → Add rule**. Choose a simple rule and enter `wiki.example.org` in `domain`. Omit the URL scheme, path and port.
3. Choose action `route` and outbound `office-out`. Add `inbound = office-in` if only users of this inbound should take the office route. Without it the rule can match any client.
4. Save the rule and move it above broader rules for `example.org` and any rule that already picks an outbound for this inbound. Save the page.
5. Open a fresh connection to the wiki. Compare the outbounds in the log for `wiki.example.org` and `shop.example.org`. Close old connections in the app if necessary.

For names known only to the company DNS, add a [DNS rule for the office](dns.md#resolve-office-names). If the app sends an IP, the core may have no hostname to match. Check whether the DNS query reaches this server and whether Sniff can identify the name.

## Match the right requests

| What you want to match | Field and example |
| --- | --- |
| One host | `domain = shop.example.org`. Add a second name as a separate value. |
| A domain and its subdomains | `domain_suffix = example.org`. Place exceptions above this rule. |
| A word anywhere in a name | `domain_keyword = demo` matches both `demo.example.org` and `mydemo.example.net`. |
| A name pattern | `domain_regex` takes a regular expression such as `^api[0-9]+[.]example[.]org$`. Test one name that should match and one that shouldn't. |
| Destination network | `ip_cidr = 10.20.0.0/16`. For a single IP use `/32` for IPv4 or `/128` for IPv6. `ip_is_private` matches non-public addresses. |
| Source | `source_ip_cidr`, `source_port` and `source_port_range` describe the sender. Devices behind a router may share an IP. |
| Port or protocol | Try `port = 443`, `port_range = 8000:8099` or `network = udp`. `protocol` matches identified traffic such as DNS. |
| Inbound or account | `inbound` matches the tag. `auth_user` matches the authenticated name the core sees. Check the log for the exact value. `user` and `user_id` refer to operating system accounts. |
| An app on the same machine as the core | Enable `find_process` and select a process name, path, path pattern or package. The server cannot see app names on a remote phone. |
| A local network | `wifi_ssid`, `wifi_bssid` and `network_type` describe the core's network. For `source_hostname` and `source_mac_address`, check `find_neighbor` and `dhcp_lease_files`. |
| A list of names or networks | Select a `rule_set` tag. Enable `rule_set_ip_cidr_match_source` to match the listed IPs against the sender. |

A match on any value in one field usually suffices. In a simple rule, destination names and destination IPs form one group. A rule with `wiki.example.org` and `10.20.0.0/16` can therefore match **either** the name **or** the network. If you add `office-in` and port 443, the inbound and port must also match.

Use a logical rule to combine nested conditions. `and` requires all of them, `or` requires at least one and **Invert** reverses the result. Check the form's warning before converting an existing rule. Fields may be lost when switching between simple and logical rules.

### Allow just one client to open a site

First match the exact domain and the client's `auth_user` and route to the permitted outbound. Below it, match the same domain and choose `reject`. To include subdomains use `domain_suffix` in both rules. Test with two clients. This only works where the core can identify the domain.

## Choose an action

| Action | What happens |
| --- | --- |
| `route` | Sends the connection to the selected outbound. You can override the destination address and port. |
| `route-options` | Changes the connection settings and continues to the next rule. For example, shorten `udp_timeout` for one inbound before choosing an outbound. |
| `reject` | Stops processing. `default` gives a normal refusal. `drop` discards traffic silently, so the app may wait for a timeout. `reply` can answer ICMP echo. |
| `sniff` | Reads the start of the exchange to identify the protocol and, where possible, a name. Set `sniffer` and `timeout`, then match the result in later rules. |
| `resolve` | Looks up a domain using the selected DNS server. Use it before matching a destination subnet. |
| `hijack-dns` | Passes DNS traffic to the core's resolver. If you match `protocol = dns`, put the Sniff rule above it. |
| `bypass` | With automatic redirection, the OS can pass matching traffic around the core. Otherwise this acts like `route` with an outbound or skips the rule without one. |

To point a test inbound at another copy of an internal service, set `override_address` and `override_port`, for example `10.20.0.15` and `8443`. The app still checks the original TLS name. The new service needs a matching certificate.

## Add a rule set

In **Rules**, add a rule set, give it a tag and select a source. Save it, then select its tag in a rule and choose an action. A list alone has no effect on traffic.

- **Inline** stores conditions in your configuration. Use it for a short list of office domains.
- **Local** reads a file on the server. Choose `source` for JSON or `binary` for a compiled `.srs` file.
- **Remote** downloads a file from `url`. Set its format, update interval and, if needed, an [HTTP client](core.md) and a local starting file in `initial_path`. The download route must work before the file arrives.

If import fails, check the selected operation. A rules import expects conditions and actions. A rule set import expects descriptions of lists. A compiled `.srs` file cannot be pasted into a JSON editor.

## Regional presets

To set up routing and DNS for Russia or China together, open **Regional presets** from **Rules** or **DNS**.

1. Select the region and direction. **Direct** sends traffic from the machine running the core. **Proxy** sends it through the selected outbound. Check both tags.
2. Add exceptions under advanced settings if, for example, your office domain already has its own rule.
3. Choose how S-UI should download the `.srs` files. `ruleSetDownloadMode` chooses direct or an existing outbound. `ruleSetDownloadOutbound` stores that outbound's tag. Visitors' traffic follows the rules you selected in step 1.
4. Preview the changes. Check additions, replacements, removals and unchanged entries. If DNS is flagged, check which server will receive each query.
5. Apply the presets. S-UI applies routing and DNS together. Test a site inside the region, one outside and an exception.

The **AWG endpoint** preset for direct access to Russian IPs only applies to devices on the selected AmneziaWG server. Other traffic keeps its existing rules.

## Default network settings

Routing presets also control the core's choice of network interface. **Prefer Wi-Fi** falls back to mobile data. **Stable mobile** enables a fallback strategy and automatic interface detection. **Process rules** turns on process lookup. **Default** clears network preferences and process lookup. Servers without Wi-Fi or a mobile modem normally need neither preference.

If TUN captures the server's own connections, check `auto_detect_interface` or select a known external `default_interface`. Use `default_mark` only with matching system rules. `default_domain_resolver` resolves server names. `default_http_client` fetches resources. Avoid choosing a group that only appears once that resource has downloaded.
