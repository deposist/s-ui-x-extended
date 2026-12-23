# TLS, certificates and transports

[All topics](../INSTRUCTIONS-EN.md) · [Panel settings](fields.md) · [Core options](options.md) · [Glossary](glossary.md)

The server presents a certificate, the client checks it, and the transport carries the connection. The panel login page, subscription listener and proxy inbound can use different certificates. Decide which of the three you are changing before replacing a file.

## Install a certificate for an inbound

Suppose your app connects to `vpn.example.org:8443`. You already have the certificate chain for that domain and its matching private key.

1. Open **Network → TLS Settings**, add a TLS profile and name it `phone-tls`. Enter `vpn.example.org` as `server_name`, without a scheme, port or path.
2. Choose the file-path option. Supply the full chain in `certificate_path` and the private key in `key_path`. Use paths visible to the service, including the container mount if applicable. If entering PEM text, keep its line breaks and boundaries.
3. Save the profile. Select it in the [inbound](connections.md#open-an-inbound), then check the client-side server name. The app may dial an IP while verifying the certificate for a domain.
4. Refresh the app and inspect the certificate actually returned by the public port. Check its subject names, expiry and intermediate chain. A browser already familiar with the issuer may hide an incomplete chain.

### A renewal broke the connection

Compare the certificate served on the wire with the new file. Confirm the service can read the matching key. Check whether TLS ends at a reverse proxy, load balancer or S-UI. A replacement in one place does not update the other. Review every inbound sharing the profile before replacing it.

## Automatic issuance

Create a tagged entry under `certificate_providers` and select that provider in the server TLS options. For a certificate on the public IP of the panel, see [IP certificates](panel.md#a-certificate-for-a-public-ip).

| Source | When to choose it and how to check |
| --- | --- |
| ACME with HTTP or TLS validation | Point the domain to the correct server. Set `domain`, `email` and `provider`. Allow the required public port, normally 80 for HTTP-01 or 443 for TLS-ALPN-01. |
| ACME with DNS validation | Useful for a wildcard or a host without an incoming validation port. Configure `dns01_challenge` with your DNS provider and check that the record is visible in the authoritative zone. |
| Cloudflare Origin CA | For the connection from Cloudflare to your origin. Test through Cloudflare. A client connecting directly may not trust this certificate. |
| Tailscale | Select a configured Tailscale `endpoint` and a name available in that network. Check from a connected device. |

Put the ACME `data_directory` on persistent storage. Use `external_account` if the issuer gave you account binding details. Keep the previous working files until you confirm the new certificate on the public address.

## Check client certificates

For company laptops, you may want each device to present a certificate issued by your organization. On the server, select `client_authentication` and provide the trusted client CA. Install each client’s certificate and private key on that device. Test one authorized laptop and one without a certificate.

| Mode | What the server accepts |
| --- | --- |
| `no` | Does not request a client certificate. |
| `request` | Requests a certificate but permits a connection without one. |
| `require-any` | Requires a certificate without verifying who issued it. |
| `verify-if-given` | Allows no certificate. A presented certificate must verify. |
| `require-and-verify` | Requires a certificate that passes verification. |

## REALITY

Choose REALITY only for a compatible inbound and app. Set the handshake destination and port, then verify that the server can reach them. Check the allowed server names, key pair and short IDs. Keep the private key on the server. Give the client the corresponding public information. Compare device clocks when `max_time_difference` is set. After rotating keys, refresh every affected profile.

## Advanced TLS settings

- `min_version`, `max_version`, `cipher_suites` and `curve_preferences` restrict what the peers can negotiate. An empty intersection prevents a handshake. Keep defaults unless you have a specific compatibility requirement.
- `alpn` negotiates the application protocol. For gRPC check HTTP/2 support, including `h2` at each proxy hop. `disable_sni` can send a connection to the wrong site on a shared host. `insecure` disables normal certificate verification. Fix the name or trusted chain instead of leaving verification off.
- `ech` needs a server key and a compatible client configuration or DNS discovery. `utls` and `engine` affect the client handshake and implementation. Availability varies by build and operating system.
- `handshake_timeout` controls the wait for the initial exchange. A failure that occurs immediately usually calls for checking the name, port or protocol first.
- `fragment`, `fragment_fallback_delay` and `record_fragment` change how handshake data or TLS records are split. Compare one path at a time. Check OS support before using `kernel_tx` or `kernel_rx` to offload work.

## Choose a transport

An empty transport block generally means the protocol’s normal connection. Add a transport only if the other end expects it.

| Transport | Check at both ends |
| --- | --- |
| WebSocket | Match the path and Host. Preserve other headers and forward the HTTP upgrade at the proxy. Enable early data only if both ends agree on the header and size. |
| HTTP | Match the host list, path, method and required headers. Check the server’s idle and ping timeouts. |
| HTTPUpgrade | Match the path and explicit host. The HTTP host can differ from the TLS server name. |
| gRPC | Match `service_name`. Verify HTTP/2, idle timeout and keepalive behavior. |
| V2Ray QUIC | Confirm that the app supports this transport and UDP reaches the server. This core takes the transport type alone. |
| XHTTP or mKCP | Match the selected mode and transport-specific values. Check that the client understands the same extension. |

### XHTTP and mKCP

To match a provider's custom session format, choose `session_id_table` and a positive `session_id_length` such as `16` or `16-24`. Clear both for the usual UUIDs. For XHTTP over HTTP/3, `congestion_controller` selects BBR, CUBIC or Reno. Older profiles may contain `cwnd` and `domain_strategy`. This transport ignores both. Set the preferred IP family in the [resolver](dns.md) instead.

For XHTTP, enter the host in `host`. A second Host entry in `headers` can cause rejection. Keep a positive `x_padding_bytes` range, such as `100-1000`. Start with the matching mode and path. Check the session and sequence placements, upload method, chunk size and proxy limits if upload fails. `xmux` controls connection sharing and reuse. Configure the separate `download` block only if the return path differs.

For mKCP, `mtu` sets packet size, `tti` the send interval in milliseconds and `uplink_capacity` and `downlink_capacity` the expected link capacities. Match the seed and header mode. Test loss and latency before raising buffer limits. The [field reference](parameters.md) lists the transport-specific keys.

## Multiplexing

For many short requests, compatible peers can carry several streams over fewer connections. Choose a supported protocol under `multiplex` on both ends. Check concurrency and stream limits. If one slow connection affects many requests, compare the same workload without multiplexing. A client app may already share connections. Avoid adding a second layer without testing its effect.
