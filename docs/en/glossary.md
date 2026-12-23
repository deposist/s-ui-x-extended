# Glossary

[English guide](../INSTRUCTIONS-EN.md) · [Panel fields](fields.md) · [Core parameters](parameters.md)

## Network and connections

| Term | Plain-language meaning |
| --- | --- |
| **IP address** | The numeric address of a device. A private address works inside a local network. A public address is reachable from the internet. |
| **CIDR** | A network written with a prefix length. `192.0.2.10/32` is one IPv4 address. `192.0.2.0/24` is a network. |
| **Port** | The number used to reach a service. Two TCP services cannot normally listen on the same address and port. |
| **localhost** | The same device or container where the program is running. On a phone, `127.0.0.1` means the phone itself. |
| **NAT** | Address translation on a router. Incoming traffic may need port forwarding before it can reach the server. |
| **SNI** | The site name sent inside a TLS handshake. It helps the server select the right certificate. |
| **ALPN** | The application protocols negotiated inside TLS, such as `h2` or `http/1.1`. |
| **URI** | A connection link with settings encoded in it. Subscription links can contain a list that the client refreshes. |
| **TCP / UDP** | TCP delivers an ordered stream. UDP sends separate packets and is often blocked by restrictive networks. |

## Core objects

| Term | Plain-language meaning |
| --- | --- |
| **Inbound** | A server-side entry. A client connects to its address and port. |
| **Outbound** | A server-side exit. It can connect directly, use another proxy, or reject traffic. |
| **Endpoint** | A network participant or tunnel that gives the core access to another network. |
| **Transport** | The way a protocol carries data, such as WebSocket, gRPC, XHTTP or mKCP. |
| **TUN** | A virtual network interface that lets other programs send traffic into the core like a VPN. |
| **DNS** | The service that turns a domain name into an IP address. DNS rules and routing rules solve different problems. |
| **Failover** | A group with a backup exit. It tries the next member when the current one is unavailable. |
| **URLTest** | A group that periodically checks several exits and chooses a responding or faster one. |
| **Tag** | The unique short name used by other settings to refer to an object. |
| **Detour** | An intermediate outbound used to establish another connection. Make sure the chain does not point back to itself. |

## Read the counters

A file can pass through an inbound and an outbound on the same server. Adding both counters may count the same file twice.

- **Traffic** is the volume transferred over a period. For a quota, check the latest reset in [Clients](clients.md).
- **Speed** is the transfer rate now. It falls when the download finishes. The volume counter keeps the total.
- **Latency** measures delay in milliseconds. A quick response to a small request does not guarantee a fast download. Compare routes using the same test URL.
- **Connections, devices and IP addresses** count different things. A single app may open dozens of connections. Several phones behind one router may appear under the same external IP.

## Security and limits

| Term | Plain-language meaning |
| --- | --- |
| **TLS** | An encrypted channel with a certificate. The certificate name must match what the client expects. |
| **REALITY** | A TLS-like handshake with values that must match on both ends. |
| **UUID** | A client identifier. Treat it like a password when it grants access. |
| **HWID** | A device identifier sent by a client application when the provider supports it. |
| **Token** | A secret string used to access an API or service. Store it like a password. |
| **Rate limit** | A limit on how often requests may be made. |
| **Quota** | A total volume or time allowance. It is separate from a speed limit. |
| **Core** | The embedded process that accepts connections, applies rules, and runs services. |

## Units and logs

| Term | Plain-language meaning |
| --- | --- |
| **ms, s, m, h** | Milliseconds, seconds, minutes and hours in a duration. For example, `1h30m` means 90 minutes. |
| **MB and MiB** | 1 MB is 1,000,000 bytes. 1 MiB is 1,048,576 bytes. Check the unit on the form before entering a capacity. |
| **Mbit/s and MB/s** | Eight bits make a byte. At 80 Mbit/s the theoretical limit is 10 MB/s before protocol overhead. |
| **TTL** | The time a resolver may reuse a DNS answer, normally given in seconds. |
| **Timeout** | How long to wait for a reply or for an idle connection before giving up. |
| **Log level** | `error` records failures, `warn` adds warnings, `info` adds routine events and `debug` includes extra detail for troubleshooting. |
