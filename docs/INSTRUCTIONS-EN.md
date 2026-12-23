# How to set up S-UI-X Extended

**Need a link for your phone?** Start with [your first connection](#your-first-connection). For other tasks, choose a topic below.

**Already looking at a form?** Find the label or key, such as `webPort`, in the [panel settings reference](en/fields.md). Look up core options [by connection type](en/options.md) or [by key](en/parameters.md). The [glossary](en/glossary.md) explains terms you may see in a form or an error message.

This guide covers S-UI-X Extended with core `v1.14.10-extended-2.7.12`. Menu paths use the English Nexus layout. Classic mode lists some pages together. Your operating system and build determine which protocols are available.

## Choose a task

| I want to… | Where to start |
| --- | --- |
| Use a domain, restrict sign-in, set up HTTPS or give a colleague access | [Panel, sign-in and administrators](en/panel.md) |
| Give someone a month of access, set a quota or check who is using a link | [Clients, limits and devices](en/clients.md) |
| Give a client one link for all their connections, including JSON or Clash profiles | [Subscriptions and app profiles](en/subscriptions.md) |
| Choose a protocol and set the address and port a phone will connect to | [Inbounds and protocols](en/connections.md) |
| Install a certificate or set up TLS, REALITY or WebSocket | [TLS and transports](en/tls.md) |
| Use a second server, add a provider or switch to a backup automatically | [Outbounds, groups and providers](en/outbounds.md) |
| Route a site through the office, block a domain or use a rule set | [Routing and regional presets](en/routing.md) |
| Resolve internal names, select a DNS server or clear up a caching problem | [DNS and DNS rules](en/dns.md) |
| Add an AmneziaWG device or connect WireGuard, Tailscale, WARP or a corporate VPN | [Endpoints and tunnels](en/tunnels.md) |
| Set the clock, logging, trusted certificates, HTTP clients, caching or APIs | [General core settings](en/core.md) |
| Decide whether to run DERP, USB/IP, a profiler or a core manager | [Services](en/services.md) |
| Pair two panels and manage access to both servers from one client record | [Nodes, Master and Slave](en/nodes.md) |
| Receive reports, incident alerts or encrypted backups in a chat | [Telegram for administrators](en/telegram.md) |
| Offer a trial, sell a plan or handle a refund | [Client bot and paid subscriptions](en/billing.md) |
| Move a database, update the panel, check a configuration or recover access | [Maintenance and troubleshooting](en/maintenance.md) |
| Run a container, tell S-UI which proxies to trust or move encryption keys | [Server startup settings](en/server.md) |

## Your first connection

Suppose you have a server and want to use it from your phone. You need an inbound that accepts the connection, a client account and a route to the internet. If a suitable inbound already exists, start at step 3.

1. Check which protocols the app supports. This example uses VLESS with regular TLS. Point a domain at the server and have its certificate chain and private key ready. In **Network → TLS Settings**, create a [server profile](en/tls.md#install-a-certificate-for-an-inbound) called `phone-tls`.
2. Open **Proxy → Inbounds**. Add a `vless` inbound tagged `phone-in`. On the server side, select a reachable local address, a free TCP port such as `8443` and the `phone-tls` profile. On the client side, check the public domain and port. Allow that port through the server firewall, then save.
3. Open **Proxy → Clients**. Create an enabled client called `anna`, assign `phone-in` and save. S-UI prepares the connection details. Give each person a separate account if you want separate expiry dates and usage counters.
4. Check the final route under **Network → Rules**. To reach the internet directly from this server, create a `direct` outbound under **Proxy → Outbounds** and select its tag as the final outbound. On a shared server, check the existing policy first. Changing that default affects other clients.
5. Copy the [subscription URL](en/subscriptions.md#which-link-to-send) in a format Anna's app understands. Add it as a subscription, refresh it, select the connection and open a website. Check that Anna's traffic counter increases.

If the app downloads the profile but the website fails to load, you have already confirmed that the subscription server works. Compare the address, port, TLS name and credentials in the profile with the inbound. The [troubleshooting table](en/maintenance.md#find-the-cause-of-a-failure) will help you choose the next check.

## How the settings fit together

One machine can serve three different addresses. Replace the example domains and ports with your own.

| Who uses it | Example | What happens |
| --- | --- | --- |
| Administrator | `https://panel.example.org/app/` | Opens S-UI to change settings. |
| App refreshing its profiles | `https://profiles.example.org/sub/…` | Downloads the connection list. The end of the URL contains a personal secret. |
| App opening a website | `vpn.example.org:8443` | Connects to `phone-in`. The core checks the client and selects an outbound according to the rules. |

A **tag** is the short name other forms use to refer to a record. An outbound of type `direct` could have the tag `office-net`. Choose `office-net` in the rule. Check references before renaming or deleting it.

DNS answers “What address does this site use?” A routing rule decides how to reach that address. If the phone app applies its own rules and sends a request directly, the server never sees it.

## Find a field and save a change

- In **System → Settings**, click the magnifying glass. Search for `webPort`, “session” or “IP history”. The search uses labels, descriptions and keys. For a disabled feature, it may take you to the switch that enables it.
- In a protocol form, expand **Additional core options**. In **Find or add an option**, enter a name such as `connect_timeout`. A check mark means the option already has a value. Click **Show** to find it or **Add** to create it. Expand the parent block to reach nested settings.
- Durations can look like `250ms`, `10s`, `5m` or `1h30m`. Where the form shows a unit, enter just the number. Session length uses minutes and traffic history uses days.
- Remove an optional field to restore the core's default. Zero, off and absent can mean different things. For instance, `rewrite_ttl = 0` explicitly gives a DNS record a lifetime of zero.
- In **Rules** and **DNS**, save the editor first, then click **Save** on the page. Refresh the app after changing a subscription. If S-UI asks for a restart, record the new sign-in address first.

> **Settings saved, but the core could not apply them** means the database already contains the record. Check the core status and error log, correct the record and restart the core. Creating it again can cause a port or tag conflict.

[Download a backup](en/maintenance.md#save-a-backup) before changing the sign-in address, default route, certificate or node assignments. Keep the server console available in case you lose web access.
