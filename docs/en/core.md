# General core settings

[All topics](../INSTRUCTIONS-EN.md) · [Panel settings](fields.md) · [Core options](options.md) · [Glossary](glossary.md)

The embedded core accepts connections, resolves names and applies routes. Its log and APIs are separate from the [panel sign-in page](panel.md) and [service environment](server.md). Start with a working connection and change one setting at a time.

## Logging and time

Use `log.level` at `info` for everyday operation. To understand why one request fails, enable `log.timestamp`, temporarily use `debug` and reproduce the problem once. Look for the client, inbound and selected outbound in the same time window. Return to your previous log level afterwards. `log.disabled` suppresses core logs. `log.output` sends them to a file the process must be able to write. For a container, choose a persistent directory and plan for rotation.

Logs may contain addresses, names and destinations. Remove personal information before sharing an excerpt. Use the audit history for administrator actions. Routine MTProxy authentication failures only appear at debug level.

### Clock synchronization

A time zone changes how times are displayed. It cannot correct a clock that is several minutes slow. Check the server, client and any paired node if certificates or time-sensitive logins fail unexpectedly.

Use `ntp.enabled` for synchronization by the core. Set `ntp.server` to a reachable name or address and `ntp.server_port` to the NTP port, normally `123`. The form proposes `time.apple.com`. Enter `ntp.interval` in minutes. For example, `30` in the form becomes `30m`. Only enable `ntp.write_to_system` if the service should change the host clock and has permission to do so.

## Which certificates to trust

The `certificate` section affects checks of remote servers. For a private company CA, first inspect the name and full chain the remote server presents. Add your organization’s CA only where needed. For a certificate S-UI presents to clients, see [TLS profiles](tls.md).

- `certificate.store` selects the root list. `system` uses the operating system, `mozilla` and `chrome` select their respective lists. With `none`, supply the roots you need yourself.
- `certificate.certificate_path` takes server-side files, one path per line. `certificate.certificate_directory_path` uses directories. Check permissions from the account running the service.
- `certificate.certificate` accepts PEM certificate text. Keep private keys out of trust lists. After a change, test both an internal site and a normal public site.

## Reuse an HTTP client

If several remote rule sets need the same proxy, add a named entry in `http_clients`, such as `downloads`. Select a working `detour`, then choose `downloads` in each rule set’s `http_client`. Use `route.default_http_client` for a common default. A custom HTTP client controls requests the core makes. It does not open a port for proxy users.

Keep automatic HTTP version selection unless the source requires a specific version. `disable_version_fallback` prevents retrying with another version. Check UDP before requiring HTTP/3. Use a dedicated client for private headers so credentials only go to the intended destination. If a download fails, check the resolver, route, TLS name and HTTP status in that order. The first download must be possible without relying on the list it is about to fetch.

### Network namespaces

On Linux, add a tag under `network_namespaces`. Type `default` opens an existing namespace by `path`. Type `unshare` creates a separate one and can use `pid_file`. Select the tag in an inbound or outbound’s `netns` field. Check that the chosen interfaces, routes and DNS are available inside that namespace.

## What survives a restart

Enable `experimental.cache_file.enabled` to keep selected state on disk. Use a writable `experimental.cache_file.path`. A different `experimental.cache_file.cache_id` can make previous entries appear to have vanished. Protect the file because cached profiles may contain credentials.

| Key | What it preserves |
| --- | --- |
| `experimental.cache_file.store_fakeip` | Virtual address mappings. Useful when an app keeps using a previously assigned address after a restart. |
| `experimental.cache_file.store_dns` | DNS replies, still subject to [DNS cache policy](dns.md#when-an-address-will-not-change). |
| `experimental.cache_file.store_warp_config` | The WARP profile. |
| `experimental.cache_file.store_masque_config` | The MASQUE profile. |
| `experimental.cache_file.store_subscriptions` | Server lists downloaded from providers. |

`experimental.unified_delay.enabled` changes how delay is measured. Use the same measurement mode when comparing results before and after a change.

## Control and statistics

### Clash API

Enable `experimental.clash_api` if a compatible controller needs to change a selection or mode. Set `experimental.clash_api.external_controller` to a restricted address and port and protect it with `experimental.clash_api.secret`. `experimental.clash_api.default_mode` supplies the initial mode. To change routing behavior, add rules that match that mode.

For a separate client interface, `experimental.clash_api.external_ui` supplies a directory, `experimental.clash_api.external_ui_download_url` its source and `experimental.clash_api.external_ui_download_detour` the download route. Leave them empty when you manage the server in S-UI. Limit browser origins with `experimental.clash_api.access_control_allow_origin`. Only enable `experimental.clash_api.access_control_allow_private_network` when a trusted browser client needs access to a private network.

### V2Ray API

Use `experimental.v2ray_api` for a compatible statistics collector. Restrict `experimental.v2ray_api.listen` to the intended interface. Enable `experimental.v2ray_api.stats.enabled` and list the required tags or names in `experimental.v2ray_api.stats.inbounds`, `experimental.v2ray_api.stats.outbounds` and `experimental.v2ray_api.stats.users`. If a counter stays at zero, verify the spelling and generate one connection through that object.

## Diagnostics and memory

Compare workload, cache sizes and client counts before changing `experimental.debug`. Some knobs affect the entire panel process. Record the original values and restore them after the measurement.

| Setting | Effect |
| --- | --- |
| `experimental.debug.listen` | Opens a profiling HTTP server. Use a free local address briefly and keep profiles private. |
| `experimental.debug.gc_percent` | Controls how much the heap may grow before another garbage collection. A lower value can trade CPU for memory. |
| `experimental.debug.memory_limit` | A soft memory target such as `256MiB`. The panel reserves headroom. Actual usage can vary. |
| `experimental.debug.max_stack` and `experimental.debug.max_threads` | Limits on Go task stack size and operating system threads. Very low values can terminate the process. Leave them unset for ordinary use. |
| `experimental.debug.panic_on_fault` | Changes how certain memory faults are handled. Use only for a specific diagnostic need. |
| `experimental.debug.trace_back` | Controls crash output. `single` shows the current goroutine and `all` shows all of them. Inspect dumps for secrets before sharing. |
