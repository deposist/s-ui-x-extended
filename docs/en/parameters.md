# Core parameters A–Z

[All topics](../INSTRUCTIONS-EN.md) · [By connection type](options.md) · [Panel settings](fields.md) · [Glossary](glossary.md)

If an error mentions `outbounds[0].tls.server_name`, look up `server_name`. In this example it is the name used to check the first outbound’s certificate. Numbering starts at zero.

The same name can appear in several forms. Use the [index by type](options.md) to find the surrounding settings. The table includes XHTTP and mKCP options, along with explanations for the older `cwnd` and `domain_strategy` keys you may encounter in an imported file. The options you can edit depend on the build and the selected mode.

[A](#a) · [B](#b) · [C](#c) · [D](#d) · [E](#e) · [F](#f) · [G](#g) · [H](#h) · [I](#i) · [J](#j) · [K](#k) · [L](#l) · [M](#m) · [N](#n) · [O](#o) · [P](#p) · [Q](#q) · [R](#r) · [S](#s) · [T](#t) · [U](#u) · [V](#v) · [W](#w) · [X](#x) · [Z](#z)

## A

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `accept_default_resolvers` · Accept default resolvers | Allow DNS servers supplied by this network to handle queries without a specific domain rule. | on or off | [DNS](dns.md) |
| `accept_routes` · Accept routes | Use subnet routes advertised by other network members. | on or off | [Tunnels](tunnels.md) |
| `accept_search_domain` · Accept search domains | Use domain suffixes supplied by the network or VPN to resolve short names. | on or off | [DNS](dns.md) |
| `access_control_allow_origin` · Allowed web origins | List browser origins allowed to call the API, including the scheme and port. | text or a list | [Core settings](core.md), [Services](services.md) |
| `access_control_allow_private_network` · Private network access | Allow supported browsers to reach this API on a private network. Review the allowed origins first. | on or off | [Core settings](core.md), [Services](services.md) |
| `access_key_id` · Access key ID | Identify the API credentials allowed to change records in the required DNS zone. | text | [TLS and transports](tls.md) |
| `access_key_secret` · Access key secret | Private part of the API key used to change DNS records. Keep it confidential. | text | [TLS and transports](tls.md) |
| `account_key` · ACME account key | Supply an existing ACME private key to keep using the same account. | text | [TLS and transports](tls.md) |
| `action` · Action | Choose what happens on a match. The action determines which processing options are available. | one of the choices in the form | [DNS](dns.md), [Routing](routing.md), [Tunnels](tunnels.md) |
| `address` · Tunnel addresses | Assign local interface addresses. Include the prefix length where required, for example 10.0.0.2/24. | text or a list | [Outbounds](outbounds.md), [Tunnels](tunnels.md) |
| `addresses` · Resolver addresses | DNS resolver addresses the VPN server supplies to the connected client. | text or a list | [Tunnels](tunnels.md) |
| `advertise_exit_node` · Advertise exit node | Offer this server as an internet exit to other members. Network approval may be required. | on or off | [Tunnels](tunnels.md) |
| `advertise_routes` · Advertise routes | Subnets other devices can reach through this node after the routes are approved. | list of strings | [Tunnels](tunnels.md) |
| `advertise_tags` · Advertise device tags | Request tags permitted by the network access policy, for example tag:server. | text or a list | [Tunnels](tunnels.md) |
| `aead_method` · Sudoku AEAD method | Choose a method for encryption and integrity checking that both Sudoku peers support. | text | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `allow_compression` · Compression policy | Control whether compressed packets are accepted or sent. Enable only when needed for compatibility. | `no`, `asym`, `yes` | [Tunnels](tunnels.md) |
| `allow_fallback_on_unknown_dc` · Fallback for unknown data centers | Allow a fallback destination if the requested data center is unknown. | on or off | [Inbounds](connections.md) |
| `allow_insecure_crypto` · Allow legacy cryptography | Permit weaker algorithms for legacy VPN gateways. Leave off when the gateway works without them. | on or off | [Tunnels](tunnels.md) |
| `allowed_ips` · Allowed IP ranges | IP addresses and CIDR prefixes associated with this peer. WireGuard uses them for destination selection and source checks. | text or a list | [Outbounds](outbounds.md), [Tunnels](tunnels.md) |
| `allowed_origins` · Allowed CORS origins | Origins allowed to call the manager API from a browser. Include the scheme, domain and port. | list of strings | [Services](services.md) |
| `alpn` · ALPN protocols | Ordered application protocols to negotiate during TLS, for example h2 and http/1.1. | text or a list | [TLS and transports](tls.md) |
| `alterId` · VMess alternate IDs | Number of alternate IDs for legacy VMess mode. | number | [Inbounds](connections.md) |
| `alter_id` · VMess alternate IDs | Number of alternate IDs for legacy VMess mode. Modern profiles usually use zero. | number | [Outbounds](outbounds.md) |
| `alternative_http_port` · Local HTTP challenge port | Listen here for ACME requests. Forward external port 80 to this port. | number | [TLS and transports](tls.md) |
| `alternative_tls_port` · Local TLS challenge port | Listen here for TLS validation. Forward external port 443 to this port. | number | [TLS and transports](tls.md) |
| `amnezia` · AmneziaWG options | Additional WireGuard packet settings. Use the values from the compatible peer profile. | group of settings | [Tunnels](tunnels.md) |
| `answer` · Answer records | Set the DNS Answer records returned to the client, including each name, type and value. | text or a list | [DNS](dns.md) |
| `api_key` · API key | Secret used to authenticate panel and node requests. | text | [Services](services.md) |
| `api_token` · API token | Authorize access to the provider API. Grant only the permissions required for this task. | text | [TLS and transports](tls.md) |
| `api_type` · API role | Choose a server role or a client role that connects to a remote controller. | `client`, `server` | [Services](services.md) |
| `auth` · Authentication | Use the protocol’s authentication setting. In OpenVPN this selects the packet authentication digest. | credentials or an algorithm name | [Inbounds](connections.md), [Outbounds](outbounds.md), [Tunnels](tunnels.md) |
| `auth_group` · VPN login group | Name of the group or profile to select on the gateway before signing in. | text | [Tunnels](tunnels.md) |
| `auth_key` · Enrollment key | Join the Tailscale network without browser sign-in. Protect this key like a password. | text | [Tunnels](tunnels.md) |
| `auth_retry` · Authentication retry | Choose how to handle failed authentication. Interactive retry needs a way to enter fresh credentials. | `none`, `nointeract`, `interact` | [Tunnels](tunnels.md) |
| `auth_str` · Hysteria authentication string | Plain text form of the Hysteria credential. It must match the server setting. | text | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `auth_timeout` · Authentication timeout | Close the connection if the client does not authenticate within this period. | duration | [Inbounds](connections.md) |
| `auth_token` · Registration token | Secret that authorizes access to the registered device. | text | [Tunnels](tunnels.md) |
| `auth_user` · Authenticated user | Match the name assigned to a client by the inbound after authentication. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `authenticated_length` · Authenticated VMess lengths | Apply integrity checks to packet lengths. Requires server support. | on or off | [Outbounds](outbounds.md) |
| `authorized_keys` · Authorized SSH keys | Public keys allowed to sign in to this SSH server. | text or a list | [Inbounds](connections.md) |
| `auto_detect_interface` · Auto-detect interface | Select the default network interface for outgoing connections and track changes to it. | on or off | [Routing](routing.md) |
| `auto_redirect` · Automatic redirection | Set up traffic redirection into TUN on supported systems. Requires automatic routing. | on or off | [Tunnels](tunnels.md) |
| `auto_redirect_input_mark` · Redirection input mark | Numeric mark for incoming redirected traffic. Avoid collisions with other Linux rules. | text or a number | [Tunnels](tunnels.md) |
| `auto_redirect_iproute2_fallback_rule_index` · Fallback rule priority | Priority of the Linux fallback route rule for traffic left unmatched by earlier rules. | number | [Tunnels](tunnels.md) |
| `auto_redirect_nfqueue` · NFQUEUE number | Linux Netfilter queue for packet pre-matching. Choose an unused queue number. | number | [Tunnels](tunnels.md) |
| `auto_redirect_output_mark` · Redirection output mark | Mark assigned to outbound traffic by Linux automatic redirection rules. | text or a number | [Tunnels](tunnels.md) |
| `auto_redirect_reset_mark` · Connection reset mark | Mark used by redirection pre-matching to identify connections for reset. | text or a number | [Tunnels](tunnels.md) |
| `auto_route` · Automatic routes | Create system routes through TUN. Check exclusions needed to keep reaching the host itself. | on or off | [Tunnels](tunnels.md) |
| `auto_update` · Automatic address updates | Allow MTProxy to refresh its list of data center addresses. | on or off | [Inbounds](connections.md) |

## B

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `bandwidth_limiters` · Bandwidth limiters | Bandwidth limiter tags applied to node traffic. | list of strings | [Services](services.md) |
| `base_mtu` · Underlying MTU | Packet size in bytes before VPN overhead is deducted to calculate the tunnel MTU. | number | [Tunnels](tunnels.md) |
| `bbr_profile` · BBR profile | Select a BBR congestion control profile supported by the QUIC implementation and suited to the link. | `standard`, `conservative`, `aggressive` | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `bind_address_no_port` · Defer local port selection | Let Linux choose a source port when connecting to the destination. Useful with many connections. | on or off | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `bind_interface` · Bind interface | Use a specific host interface such as eth0. Leave blank to let routing select it. | text | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `blacklist_timeout` · Failed outbound cooldown | How long to skip a failed outbound before trying it again. | duration | [Outbounds](outbounds.md) |
| `block_ipv6` · Block IPv6 | Prevent IPv6 traffic on this path when the VPN carries only IPv4. | on or off | [Tunnels](tunnels.md) |
| `block_outside_dns` · Block DNS outside the VPN | Ask supported clients to prevent DNS queries from leaving through other network interfaces. | on or off | [Tunnels](tunnels.md) |
| `bridge_name` · Bridge name | Network bridge name to associate with this outbound. | text | [Outbounds](outbounds.md) |
| `brutal` · Brutal rate control | Configure transfer rates for Brutal multiplexing. Both peers must support it. | group of settings | [TLS and transports](tls.md) |
| `brutal_debug` · Brutal diagnostics | Log additional transfer control details. This increases log volume. | on or off | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `bus_id` · USB bus ID | USB bus identifier used to find the device. | text | [Services](services.md) |
| `bypass_domain` · Proxy exceptions | Send requests for these domains directly, skipping the configured HTTP proxy. | text or a list | [Tunnels](tunnels.md) |

## C

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `c_max_reuse_times` · Client reuse limit | How many times an XHTTP client can be reused for new connections. Reduce this if the upstream server closes long-lived connections. | number or range | [TLS and transports](tls.md) |
| `ca` · SSH certificate authority | Certificate authority key settings for the fallback SSH connection. | group of settings | [Inbounds](connections.md) |
| `cache_capacity` · DNS cache capacity | Maximum number of entries kept in the DNS cache. | number | [DNS](dns.md) |
| `cache_file` · Cache file | Choose which data survives a restart and where the core stores it on disk. | group of settings | [Core settings](core.md) |
| `cache_id` · Cache ID | Keep the state of configurations that share a cache file separate. | text | [Core settings](core.md) |
| `cache_path` · SSM API state file | Path where SSM API stores state between restarts. | text | [Services](services.md) |
| `certificate` · Certificate | Set trusted certificates or the certificate chain this peer presents during a connection. | PEM text or a certificate chain | [Core settings](core.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `certificate_authority` · VPN certificate authority | PEM certificates used to verify the VPN peer’s certificate chain. | text or a list | [Tunnels](tunnels.md) |
| `certificate_authority_path` · Certificate authority file | Path to a trusted VPN root certificate file on the host. | text | [Tunnels](tunnels.md) |
| `certificate_directory_path` · Certificate directories | Load trusted certificates from these directories on the host. | text or a list | [Core settings](core.md) |
| `certificate_path` · Certificate file | Enter the path to a PEM file readable by the core on its host. | text or a list | [Core settings](core.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `certificate_profile` · Certificate policy | Control which certificate keys and signature methods OpenVPN accepts. | `legacy`, `preferred`, `insecure`, `suiteb` | [Tunnels](tunnels.md) |
| `certificate_provider` · Certificate provider | Choose a saved provider by tag or configure issuance for this connection only. | tag or a group of settings | [TLS and transports](tls.md) |
| `certificate_providers` · Certificate providers | Configure certificate issuance and renewal, then select the provider by tag in TLS settings. | list of records | [TLS and transports](tls.md) |
| `certificate_public_key_sha256` · Server public key hashes | Check the certificate against SHA-256 hashes of its public key. Add the new hash before scheduled key rotation. | text, a list of numbers or a list of entries | [TLS and transports](tls.md) |
| `certificates` · TNCC certificates | Certificates used to demonstrate device compliance with the network policy. | list of records | [Tunnels](tunnels.md) |
| `check_virtual_desktop` · Virtual desktop check | Use the additional virtual environment check when required by the Fortinet gateway. | text | [Tunnels](tunnels.md) |
| `cipher` · Data channel cipher | Select the data cipher required by the OpenVPN profile and supported by the server. | text or a list | [Outbounds](outbounds.md), [Tunnels](tunnels.md) |
| `cipher_suites` · TLS cipher suites | Allowed suites for TLS versions that support manual selection. Leave empty to use library defaults. | text or a list | [Outbounds](outbounds.md), [TLS and transports](tls.md) |
| `clash_api` · Clash API compatibility | Expose modes and statistics to Clash clients. S-UI alone does not need another listener. | group of settings | [Core settings](core.md) |
| `clash_mode` · Clash mode | Apply the rule when the active Clash API mode matches this name. | text | [DNS](dns.md), [Routing](routing.md) |
| `client` · Detected client | Match the type of client application identified by protocol sniffing. | text or a list | [Routing](routing.md) |
| `client_authentication` · Client authentication | Choose whether to request a client certificate and reject connections without a valid one. | `no`, `request`, `require-any`, `verify-if-given`, `require-and-verify` | [TLS and transports](tls.md) |
| `client_certificate` · Client certificate | PEM certificate for mutual TLS. On a server, this sets trusted client certificates. | text or a list | [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `client_certificate_path` · Client certificate file | Path to a client PEM file or trusted client certificates on the core host. | text or a list | [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `client_certificate_public_key_sha256` · Client public key hashes | Accept client certificates only when the public key matches one of these SHA-256 hashes. | text, a list of numbers or a list of entries | [TLS and transports](tls.md) |
| `client_key` · Client private key | PEM private key matching the client certificate. Keep it confidential. | text or a list | [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `client_key_password` · Client key password | Password to unlock the encrypted client private key. Leave empty for an unencrypted file. | text | [Tunnels](tunnels.md) |
| `client_key_path` · Client key file | Local private key file for certificate-based client authentication. | text | [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `client_metadata` · AnyTLS client metadata | Extra client information sent to the AnyTLS server when establishing a session. | text | [Outbounds](outbounds.md) |
| `client_name` · Expected client name | Name OpenVPN expects to find when validating the client certificate. | text | [Tunnels](tunnels.md) |
| `client_name_type` · Client name matching | Select whether to match the full certificate subject, a name or its prefix. | `subject`, `name`, `name-prefix` | [Tunnels](tunnels.md) |
| `client_subnet` · DNS client subnet | Send this network prefix as EDNS Client Subnet, for example 192.0.2.0/24. The resolver will see the prefix. | text | [DNS](dns.md), [Routing](routing.md) |
| `client_version` · SSH client version | Client version string sent to the remote SSH server during setup. | text | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `compression` · OpenVPN compression | Match the peer’s compression settings. Leave compression off for new profiles. | one of the choices in the form | [Tunnels](tunnels.md) |
| `compression_disabled` · Disable compression | Do not negotiate traffic compression with the VPN gateway. This can reduce CPU use. | on or off | [Tunnels](tunnels.md) |
| `compression_lzo` · LZO compression | Compatibility setting for older OpenVPN profiles that require LZO. | one of the choices in the form | [Tunnels](tunnels.md) |
| `compression_mode` · Compression mode | Select a method supported by the gateway when compression is allowed. | `stateless`, `all` | [Tunnels](tunnels.md) |
| `concurrency` · Connection concurrency | Maximum connections MTProxy handles at once. Additional connections are rejected. | number | [Inbounds](connections.md) |
| `config` · ECH configuration | Provide the server’s ECH data when it should not be discovered automatically through DNS. | text or a list | [TLS and transports](tls.md) |
| `config_path` · Configuration path | Path to this component’s configuration file on the host. Ensure the core can access it. | text | [Services](services.md), [TLS and transports](tls.md) |
| `congestion` · Congestion control | Let mKCP adjust its sending rate when the network is congested. Compare transfers of the same file with the switch on and off. | on or off | [TLS and transports](tls.md) |
| `congestion_control` · TUIC congestion control | Select the QUIC rate control algorithm for this TUIC connection. | `cubic`, `new_reno`, `bbr` | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `congestion_controller` · Congestion controller | Choose how the sender responds to loss and rising latency. XHTTP over HTTP/3, MASQUE and TrustTunnel support bbr, cubic and reno. The default is bbr. | text | [Inbounds](connections.md), [Outbounds](outbounds.md), [TLS and transports](tls.md) |
| `connect_timeout` · Connection timeout | How long to wait for a connection before reporting failure, for example 10s. | duration | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `connection_limiters` · Connection limiters | Connection limiter tags applied to this node’s incoming connections. | list of strings | [Services](services.md) |
| `connection_receive_window` · Connection receive window | Total data allowed in flight across all streams of one QUIC connection. | text or a number | [Core settings](core.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md) |
| `connection_type` · Connection type | Select which connections count toward this limit. | text | [Outbounds](outbounds.md) |
| `content` · Response content | Text sent in the HTTP response body. | text | [Inbounds](connections.md) |
| `content_padding_addition` · Content padding range | Range of extra WireGuard payload padding. | number or range | [Tunnels](tunnels.md) |
| `control_dialer` · Control connection | Configure how to connect to the tunnel control service. | group of settings | [Inbounds](connections.md) |
| `control_url` · Control server | URL of a Tailscale coordination server or compatible service. Leave blank to use the default. | text | [Tunnels](tunnels.md) |
| `control_wrap` · Control channel protection | Select the OpenVPN method and key used to authenticate or encrypt TLS control packets. | group of settings | [Tunnels](tunnels.md) |
| `cookie` · Session cookie | Use a valid VPN gateway session cookie. Sign in again when it expires. | text | [Tunnels](tunnels.md) |
| `cookies` · Authentication cookies | Enter the required name and value pairs from your own account. Treat them as session credentials. | list of records | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `cors` · Manager CORS | Browser origins allowed to call the manager API. | group of settings | [Services](services.md) |
| `count` · Count | Set the number of connections or events allowed under the selected limit. | number | [Outbounds](outbounds.md) |
| `counter` · HOTP counter | Current one-time password counter. Keep it synchronized with the authentication server. | number | [Tunnels](tunnels.md) |
| `credentials_path` · Blink session file | JSON filename inside the call folder next to the S-UI database, for example session.json. It contains sign-in data. | text | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `crl_path` · Certificate revocation list | Path to the CRL used to reject revoked certificates. | text | [Tunnels](tunnels.md) |
| `csd` · Cisco Secure Desktop | Set device assessment options for Cisco gateways that require CSD. | group of settings | [Tunnels](tunnels.md) |
| `curve_preferences` · Key exchange groups | Order supported groups for TLS key exchange. Both peers need at least one group in common. | `P256`, `P384`, `P521`, `X25519`, `X25519MLKEM768` or a list | [Outbounds](outbounds.md), [TLS and transports](tls.md) |
| `custom_table` · Custom Sudoku table | Enter one custom table from the Sudoku profile. Both peers must agree on it. | text | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `custom_tables` · Custom Sudoku tables | List compatible encoding tables. Use the same set as the other peer. | list of strings | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `cwnd` · Legacy congestion window | The current BBR, CUBIC and Reno implementations ignore this compatibility field. Choose the congestion controller and compare transfer speeds instead. | number | [XHTTP and mKCP](tls.md#xhttp-and-mkcp) |

## D

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `dashboard` · External API dashboard | Enables an external web client for the core API. S-UI does not need it for management. | on, off or a group of settings | [Services](services.md) |
| `data_ciphers` · Data ciphers | List allowed data channel ciphers. Client and server need at least one in common. | text or a list | [Tunnels](tunnels.md) |
| `data_ciphers_fallback` · Fallback data cipher | Cipher for peers that cannot negotiate data ciphers. Leave empty unless needed. | text | [Tunnels](tunnels.md) |
| `data_directory` · Data directory | Keep state across restarts in this writable directory. Preserve it during upgrades. | text | [Outbounds](outbounds.md), [TLS and transports](tls.md) |
| `database` · Controller database | Storage settings for the manager service. | group of settings | [Services](services.md) |
| `datagram_version` · Datagram version | Select the datagram format compatible with the Cloudflare tunnel peer. | `v2`, `v3` | [Inbounds](connections.md) |
| `debug` · Go runtime diagnostics | Control profiling, memory use and crash reports when investigating a specific problem. | group of settings | [Core settings](core.md) |
| `decryption` · VLESS decryption | Server side of VLESS Encryption. Use a profile matching the client configuration. | text | [Inbounds](connections.md) |
| `default` · Initial outbound | Group member to use before a manual selection is made. | tag | [Outbounds](outbounds.md) |
| `default_domain_resolver` · Default domain resolver | DNS server and lookup settings for connections that have no domain_resolver of their own. | tag or a group of settings | [Routing](routing.md) |
| `default_fallback_delay` · Default fallback delay | Default time before launching a fallback attempt, for example 300ms. Individual outbounds may override it. | duration | [Routing](routing.md) |
| `default_fallback_network_type` · Default fallback networks | Alternate interface types to try when the primary network is unavailable and no specific list is set. | `cellular`, `ethernet`, `other`, `wifi` or a list | [Routing](routing.md) |
| `default_gateway` · Default VPN gateway | Internal IPv4 address that receives packets without a more specific route. | text | [Tunnels](tunnels.md) |
| `default_http_client` · Default HTTP client | Client tag for core HTTP requests that do not specify a client. | text | [Routing](routing.md) |
| `default_interface` · Default interface | Use this interface name for connections without a specific interface binding. | text | [Routing](routing.md) |
| `default_interface_address` · Default interface addresses | Match when an address on the default interface falls within one of these ranges. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `default_mark` · Default routing mark | Linux routing mark for outgoing connections without an explicit routing_mark. | text or a number | [Routing](routing.md) |
| `default_mode` · Initial Clash mode | Set the initial mode used by rules with a clash_mode condition. | text | [Core settings](core.md) |
| `default_network_strategy` · Default network strategy | Choose primary and fallback networks for connections without a specific strategy. | `default`, `fallback`, `hybrid` | [Routing](routing.md) |
| `default_network_type` · Default network types | Preferred interface types for connections with no per-connection network settings. | `cellular`, `ethernet`, `other`, `wifi` or a list | [Routing](routing.md) |
| `default_server_name` · Default server name | Select a certificate for this domain when a client sends no SNI. | text | [TLS and transports](tls.md) |
| `delay` · Failover delay | Time to wait before starting the next connection attempt in the failover group. | duration | [Outbounds](outbounds.md) |
| `destinations` · Relay destinations | Shadowsocks destination servers and associated credentials for relay mode. | list of records | [Inbounds](connections.md) |
| `detour` · Connect through | Open this connection through an existing outbound. Avoid chains that loop back to this connection. | tag | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `device_id` · Device ID | Registered device identifier used for sign-in or device compliance checks. | text | [Tunnels](tunnels.md) |
| `device_type` · Device type | Device category required by the gateway in the mobile VPN client profile. | text | [Tunnels](tunnels.md) |
| `device_unique_id` · Unique device ID | Persistent identifier for the mobile device registered with the VPN. | text | [Tunnels](tunnels.md) |
| `devices` · USB/IP devices | Device filters that the USB/IP service exports or attaches. | list of records | [Services](services.md) |
| `dhcp_lease_files` · DHCP lease files | Paths to DHCP lease files that associate IP addresses with device names and hardware addresses. | text or a list | [Routing](routing.md) |
| `dhcp_options` · DHCP options | Additional DHCP-style network settings sent to the OpenVPN client. | text or a list | [Tunnels](tunnels.md) |
| `direction` · Connection side | Choose whether this key is used by the client or server side of the OpenVPN control channel. | `server`, `client` | [Tunnels](tunnels.md) |
| `directory` · File directory | Host directory whose contents will be accessible over HTTP. Keep private files out of it. | text | [Inbounds](connections.md) |
| `disable_cache` · Disable DNS cache | Query the resolver again instead of using a cached answer. | on or off | [DNS](dns.md), [Routing](routing.md) |
| `disable_chrome_parrot` · Disable the Chrome profile | Use Hysteria 2’s native QUIC behavior without the Chrome compatibility profile. | on or off | [Outbounds](outbounds.md) |
| `disable_cookies` · Disable AmneziaWG cookies | Skip cookie protection during handshake. | on or off | [Tunnels](tunnels.md) |
| `disable_expire` · Ignore DNS expiry | Retain answers beyond their TTL. Address changes may take longer to appear. | on or off | [DNS](dns.md) |
| `disable_forwarding` · Disable SSH forwarding | Prevent clients from forwarding network connections through an SSH session. | on or off | [Tunnels](tunnels.md) |
| `disable_http_challenge` · Disable HTTP challenge | Skip domain verification over port 80. Keep another validation method available. | on or off | [TLS and transports](tls.md) |
| `disable_http_mask` · Disable Sudoku HTTP mode | Accept connections without the HTTP layer. Check the matching client setting. | on or off | [Inbounds](connections.md) |
| `disable_optimistic_cache` · Disable optimistic caching | Wait for a fresh DNS answer for this query even when background refresh is enabled. | on or off | [DNS](dns.md), [Routing](routing.md) |
| `disable_path_mtu_discovery` · Disable path MTU discovery | Stop probing for the largest usable packet size. Useful when diagnosing loss on some paths. | on or off | [Core settings](core.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md) |
| `disable_pauses` · Prevent tunnel pauses | Keep the tunnel running during system pause requests. This can increase background resource use. | on or off | [Tunnels](tunnels.md) |
| `disable_pty` · Disable PTY | Do not allocate an interactive terminal for SSH sessions. Some console programs need one. | on or off | [Tunnels](tunnels.md) |
| `disable_sftp` · Disable SFTP | Prevent file transfers through the SSH server’s SFTP subsystem. | on or off | [Tunnels](tunnels.md) |
| `disable_sni` · Disable SNI | Omit the server name from the TLS hello. A server hosting multiple domains may select another certificate. | on or off | [TLS and transports](tls.md) |
| `disable_tcp_keep_alive` · Disable TCP keepalive | Stop the system from periodically probing idle TCP connections. | on or off | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `disable_tls_alpn_challenge` · Disable TLS-ALPN challenge | Skip TLS domain validation on port 443. Make sure another method is configured. | on or off | [TLS and transports](tls.md) |
| `disable_version_fallback` · Disable HTTP fallback | Fail the request if the chosen HTTP version is unavailable instead of trying an older one. | on or off | [Core settings](core.md), [Services](services.md) |
| `disabled` · Disable logging | Stop recording core events. Re-enable logging when troubleshooting. | on or off | [Core settings](core.md) |
| `dns` · DNS resolution | Choose resolvers, order the rules and set how answers are cached. | DNS settings or a list of resolvers | [DNS](dns.md), [Tunnels](tunnels.md) |
| `dns01_challenge` · DNS-01 challenge | Create a temporary TXT record through the DNS provider API. This method supports wildcard certificates. | group of settings | [TLS and transports](tls.md) |
| `dns_address` · TUN DNS addresses | Resolver IP addresses to use with the selected TUN DNS mode. | text or a list | [Tunnels](tunnels.md) |
| `dns_mode` · TUN DNS mode | Leave DNS unchanged, configure the system interface resolver or also intercept port 53 queries. | `disabled`, `native`, `hijack` | [Tunnels](tunnels.md) |
| `dns_servers` · Client DNS servers | DNS servers and associated settings supplied to connecting clients. | list of records | [Tunnels](tunnels.md) |
| `dnssec` · DNSSEC policy | Tell the VPN client whether to require DNS signature validation on this resolver. | `yes`, `optional`, `no` | [Tunnels](tunnels.md) |
| `domain` · Domain names | Enter full names without a scheme or path. Rules match these names exactly. | text or a list | [DNS](dns.md), [Routing](routing.md), [TLS and transports](tls.md) |
| `domain_fronting_host` · Web destination host | Host used for ordinary web connections to this MTProxy inbound. | text | [Inbounds](connections.md) |
| `domain_fronting_port` · Web destination port | Port on the web server where MTProxy forwards ordinary connections. | number | [Inbounds](connections.md) |
| `domain_fronting_proxy_protocol` · Send PROXY protocol | Forward the original client address in a header. Enable only if the destination accepts PROXY protocol. | on or off | [Inbounds](connections.md) |
| `domain_keyword` · Domain keyword | Match the given text anywhere in the domain name. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `domain_regex` · Domain regular expression | Match names by regular expression. Escape dots when they should match literal periods. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `domain_resolver` · Domain resolver | Choose a resolver for this connection. The detailed form also controls address family, caching and timeout. | tag or a group of settings | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `domain_strategy` · Legacy XHTTP address preference | This transport ignores this compatibility field. Choose the address family in domain_resolver or a DNS rule. | one of the choices in the form | [XHTTP and mKCP](tls.md#xhttp-and-mkcp) |
| `domain_suffix` · Domain suffix | Match a domain and its subdomains, for example example.org and mail.example.org. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `doppelganger_drs` · Dynamic TLS record sizing | Allow MTProxy to change the size of TLS records during a connection. | on or off | [Inbounds](connections.md) |
| `doppelganger_each` · Statistics interval | How often to refresh statistics from the listed URLs. Short intervals generate more requests. | duration | [Inbounds](connections.md) |
| `doppelganger_per_raid` · Requests per cycle | How many times MTProxy requests each URL per statistics cycle. | number | [Inbounds](connections.md) |
| `doppelganger_urls` · MTProxy statistics sources | Pages used to measure web traffic size distributions. Leave empty to use built-in statistics. | list of strings | [Inbounds](connections.md) |
| `down` · Download bandwidth | Enter a download rate with its unit, for example 100 Mbps. Use one rate format at a time. | text or a number | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `down_mbps` · Download speed | Available download capacity at this peer in megabits per second. | number | [Inbounds](connections.md), [Outbounds](outbounds.md), [TLS and transports](tls.md) |
| `downlink_capacity` · Receive capacity | Estimated mKCP receive rate in MiB/s. The core uses it to size the receive window. | number | [TLS and transports](tls.md) |
| `download` · Separate download connection | Use a second server if replies take a different path. Check its host, port, TLS and XHTTP settings. | group of settings | [TLS and transports](tls.md) |
| `download_detour` · Subscription download outbound | Use this outbound to download the server list. It must be available before the first download. | text | [Outbounds](outbounds.md) |
| `download_ratio` · Download weight | Set the relative share of incoming traffic assigned to this group member. | number | [Outbounds](outbounds.md) |
| `download_url` · Dashboard download URL | Archive URL for the external client downloaded by the core API service. | text | [Services](services.md) |
| `dpd_interval` · Dead peer detection interval | How often to check the peer when there is no application traffic. | duration | [Tunnels](tunnels.md) |
| `driver` · Controller database type | SQLite uses a file. PostgreSQL connects to a database server. Give the controller its own database. | text | [Services](services.md) |
| `dsn` · Database connection | Use a separate SQLite file path or a PostgreSQL connection string. Keep its password private. | text | [Services](services.md) |
| `dtls_local_port` · Local DTLS port | Local UDP source port for the DTLS connection to the VPN server. | number | [Tunnels](tunnels.md) |
| `duplicate_cn` · Allow duplicate common names | Allow concurrent connections with the same certificate common name. This makes clients harder to distinguish. | on or off | [Tunnels](tunnels.md) |

## E

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `early_data_header_name` · Early data header | HTTP header carrying early WebSocket data. | text | [TLS and transports](tls.md) |
| `ech` · Encrypted ClientHello | Protect the inner server name during TLS setup. ECH requires compatible client, server and DNS settings. | group of settings | [TLS and transports](tls.md) |
| `edge_ip_version` · Cloudflare edge IP version | Choose the address family used to reach Cloudflare edge servers, such as IPv4 or IPv6 only. | `0`, `4`, `6` | [Inbounds](connections.md) |
| `email` · Email address | Use the account address for sign-in or provider notifications. | text | [Inbounds](connections.md), [TLS and transports](tls.md) |
| `enable_pure_downlink` · Dedicated downlink | Allow a separate Sudoku receive channel when the peer supports it. | on or off | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `enabled` · Enabled | Turn the feature on or off while keeping its other settings for later. | on or off | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `encryption` · VLESS encryption | Client VLESS Encryption settings from the server profile. These must match the server’s decryption settings. | text | [Outbounds](outbounds.md) |
| `endpoint` · Endpoint | Choose an existing tunnel by tag to supply network settings or a certificate. | text | [DNS](dns.md), [TLS and transports](tls.md) |
| `endpoints` · Endpoints | Configure tunnels that can receive and send traffic. | list of records | [Tunnels](tunnels.md) |
| `engine` · HTTP engine | Choose the implementation for HTTP requests. The Apple engine requires a supported Apple platform. | `apple`, `go`, `windows` | [Core settings](core.md), [Services](services.md), [TLS and transports](tls.md) |
| `ephemeral` · Ephemeral node | Register a temporary device that the control server removes after it goes offline. | on or off | [Tunnels](tunnels.md) |
| `exclude` · Exclude matching names | Regular expression that removes matching server tags from the supplied list. | text | [Outbounds](outbounds.md) |
| `exclude_interface` · Excluded interfaces | Do not send traffic from these interfaces through the tunnel. | text or a list | [Tunnels](tunnels.md) |
| `exclude_mac_address` · Excluded MAC addresses | Keep traffic from devices with these hardware addresses outside the tunnel. | text or a list | [Tunnels](tunnels.md) |
| `exclude_mptcp` · Exclude Multipath TCP | Keep multipath TCP connections out of TUN automatic redirection. | on or off | [Tunnels](tunnels.md) |
| `exclude_package` · Excluded applications | Android package IDs that should keep using the network outside the tunnel. | text or a list | [Tunnels](tunnels.md) |
| `exclude_uid` · Excluded user IDs | Keep traffic from processes owned by these user IDs outside the tunnel. | number or list | [Tunnels](tunnels.md) |
| `exclude_uid_range` · Excluded UID ranges | Bypass the tunnel for users whose IDs fall within these ranges. | text or a list | [Tunnels](tunnels.md) |
| `executable_path` · Tor executable | Path to an installed Tor program on the core host. Use only a trusted executable. | text | [Outbounds](outbounds.md) |
| `exit_node` · Tailscale exit node | Send internet traffic through this node. Enter a reachable node name or address. | text | [Tunnels](tunnels.md) |
| `exit_node_allow_lan_access` · Allow local network access | Keep local devices reachable directly when using a Tailscale exit node. | on or off | [Tunnels](tunnels.md) |
| `experimental` · Additional features | Manage persistent state, compatibility APIs and core diagnostics. | group of settings | [Core settings](core.md) |
| `explicit_exit_notify` · Explicit exit notifications | Number of times to notify the remote peer when closing a UDP session. | number | [Tunnels](tunnels.md) |
| `exposed_headers` · Exposed response headers | Extra response headers that a cross-origin browser client may read. | list of strings | [Services](services.md) |
| `external_account` · External account binding | Link ACME registration to a certificate authority account using a key ID and secret. | group of settings | [TLS and transports](tls.md) |
| `external_auth_disabled` · Disable external authentication | Skip sign-in through an external program or browser. Confirm the gateway supports another method. | on or off | [Tunnels](tunnels.md) |
| `external_controller` · Clash API listener | Set the address and port for Clash API clients. Use 127.0.0.1 and a free port for local access. | text | [Core settings](core.md) |
| `external_ui` · Clash web client directory | Optional static files for an external Clash API client. Leave this empty for S-UI. | text | [Core settings](core.md) |
| `external_ui_download_detour` · Clash client download outbound | Use this outbound to download the optional Clash web client. | tag | [Core settings](core.md) |
| `external_ui_download_url` · Clash client archive | URL of a web client archive. Use only a trusted source. | text | [Core settings](core.md) |
| `extra` · Additional records | Include supporting records in the Additional section, such as name server addresses. | text or a list | [DNS](dns.md) |
| `extra_args` · Extra Tor arguments | Additional options passed to the Tor process. Enter each argument as a separate list item. | list of strings | [Outbounds](outbounds.md) |
| `extra_headers` · Additional HTTP headers | Headers sent to the Naive proxy. Leave out any secrets the proxy should not receive. | HTTP headers | [Outbounds](outbounds.md) |

## F

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `fallback` · Fallback destination | Where to send a connection the primary protocol cannot handle. Check that the target is reachable. | address, tag or fallback settings | [Inbounds](connections.md) |
| `fallback_delay` · Fallback delay | How long to give the first attempt before starting another, for example 300ms. The first may still finish. | duration | [Core settings](core.md), [DNS](dns.md), [Routing](routing.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `fallback_for_alpn` · Fallback by ALPN | Map each negotiated protocol, such as h2, to a fallback host and port. | group of settings | [Inbounds](connections.md) |
| `fallback_network_type` · Fallback networks | Network types to try if the primary network is unavailable or slow. | `cellular`, `ethernet`, `other`, `wifi` or a list | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `final` · Default target | Select a server or outbound tag to use when rules leave the request without a target. | tag | [DNS](dns.md), [Routing](routing.md) |
| `find_neighbor` · Find network neighbors | Collect local device information for hostname and MAC address matching. | on or off | [Routing](routing.md) |
| `find_process` · Find process | Look up the program that opened a connection for process name and path matching. | on or off | [Routing](routing.md) |
| `fingerprint` · ClientHello fingerprint | Choose a compatible TLS client profile for the initial handshake message. | text | [TLS and transports](tls.md) |
| `flavor` · VPN gateway protocol | Choose the VPN implementation supported by the server, such as AnyConnect or GlobalProtect. | one of the choices in the form | [Tunnels](tunnels.md) |
| `flow` · VLESS flow | VLESS connection mode. Client and server must agree on the value. | text | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `flow_keys` · Flow grouping keys | Select the properties used to group connections for separate bandwidth accounting and limits. | list of strings | [Outbounds](outbounds.md) |
| `force_cookie` · Require handshake cookie | Require compatible OpenVPN clients to supply a control channel handshake cookie. | on or off | [Tunnels](tunnels.md) |
| `form_entries` · Login form fields | Supply extra answers requested by the gateway using its exact form field names. | list of records | [Tunnels](tunnels.md) |
| `form_id` · Form ID | Apply the field value only to this VPN gateway sign-in form. | text | [Tunnels](tunnels.md) |
| `format` · Rule set format | Choose JSON source or binary SRS to match the file being loaded. | `source`, `binary` | [Routing](routing.md) |
| `fortinet_host_check` · Fortinet host check | Configure device health checks required by the Fortinet gateway policy. | group of settings | [Tunnels](tunnels.md) |
| `fragment` · Fragmentation | Control how data is split. OpenVPN uses a fragment size limit, while TLS splits the handshake. | on, off or fragmentation settings | [Outbounds](outbounds.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `fragment_fallback_delay` · TLS fragment fallback delay | Delay between ClientHello fragments when the timing cannot be determined automatically. | duration | [Outbounds](outbounds.md), [TLS and transports](tls.md) |
| `from` · Range start | Inclusive lower bound of the numeric range. | number | [Core settings](core.md) |

## G

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `gc_percent` · Garbage collection target | Target percentage of heap growth before the next collection. Lower settings use more CPU. | number | [Core settings](core.md) |
| `global_padding` · VMess global padding | Add padding to VMess packets. This increases bandwidth usage and needs peer support. | on or off | [Outbounds](outbounds.md) |
| `grace_period` · Shutdown grace period | Allow existing connections this long to finish before closing the tunnel. | duration | [Inbounds](connections.md) |
| `groups` · OpenVPN TLS groups | Supported key exchange groups for the secure OpenVPN control channel. | text | [Tunnels](tunnels.md) |

## H

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `h1` · AmneziaWG H1 range | AmneziaWG H1 profile range. | number or range | [Tunnels](tunnels.md) |
| `h2` · AmneziaWG H2 range | AmneziaWG H2 profile range. | number or range | [Tunnels](tunnels.md) |
| `h3` · AmneziaWG H3 profile range | AmneziaWG H3 profile range. | number or range | [Tunnels](tunnels.md) |
| `h4` · AmneziaWG H4 range | AmneziaWG H4 profile range. | number or range | [Tunnels](tunnels.md) |
| `h_keep_alive_period` · Keepalive interval | Seconds between checks on an idle HTTP connection. Very frequent checks create extra traffic. | seconds | [TLS and transports](tls.md) |
| `h_max_request_times` · Requests per connection | How many HTTP requests can share one connection. Lower it if an upstream proxy caps requests per connection. | number or range | [TLS and transports](tls.md) |
| `h_max_reusable_secs` · Connection lifetime | After this many seconds, new requests use a fresh connection. | number or range | [TLS and transports](tls.md) |
| `ha_connections` · Cloudflare connections | Number of parallel connections to Cloudflare that keep the tunnel available if a link fails. | number | [Inbounds](connections.md) |
| `handshake` · Handshake server | Host, port and network settings used for the initial TLS handshake. | group of settings | [Inbounds](connections.md), [TLS and transports](tls.md) |
| `handshake_for_server_name` · Handshake targets by SNI | Assign a separate handshake server to each server name supplied through SNI. | group of settings | [Inbounds](connections.md) |
| `handshake_mode` · Mieru handshake mode | Choose a connection handshake supported by the Mieru server version. | text | [Outbounds](outbounds.md) |
| `handshake_timeout` · Handshake timeout | Time allowed for peers to complete the handshake. Slow networks may need a longer interval. | duration | [Inbounds](connections.md), [Outbounds](outbounds.md), [TLS and transports](tls.md) |
| `handshake_window` · Handshake window | Time allowed for both peers to finish negotiating the secure channel. | duration | [Tunnels](tunnels.md) |
| `header_protection_key` · Header protection key | Secret used to protect AmneziaWG headers. | text | [Tunnels](tunnels.md) |
| `header_type` · mKCP header type | Match the other end's packet header format. The default is none. | text | [TLS and transports](tls.md) |
| `headers` · HTTP headers | Enter header names and values. Use a list for repeated headers. | names and values | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md) |
| `health_check` · Health checks | Set the probe target, interval and timeout to detect unavailable servers. | on, off or health check settings | [Outbounds](outbounds.md) |
| `heartbeat` · Heartbeat period | Time between TUIC heartbeat messages used to detect lost connections. | duration | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `hip` · GlobalProtect HIP report | Configure device health reporting to the GlobalProtect gateway. | group of settings | [Tunnels](tunnels.md) |
| `home` · DERP home page | Leave empty for the default page, use blank for an empty page, or enter a redirect URL. | text | [Services](services.md) |
| `hop_interval` · Port hopping interval | How long to wait before switching to another port in the server list. | duration | [Outbounds](outbounds.md) |
| `hop_interval_max` · Maximum hopping interval | Upper limit for a randomized port hopping interval. Keep it at least as long as the base interval. | duration | [Outbounds](outbounds.md) |
| `host` · Host name | Name presented to the receiving server. For HTTP this is the Host header. | text or a list | [Inbounds](connections.md), [Services](services.md), [TLS and transports](tls.md) |
| `host_key` · SSH host key | On a server, supply its private host key. On a client, list the trusted public keys used to verify the server. | text or a list | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `host_key_algorithms` · SSH host key algorithms | Host key types the SSH client accepts when verifying the server. | text or a list | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `host_key_path` · SSH host key file | Path to the key file used to establish the SSH server’s identity. | text or a list | [Inbounds](connections.md) |
| `hostcheck` · Host check | Device assessment information requested during Fortinet VPN sign-in. | text | [Tunnels](tunnels.md) |
| `hostname` · Hostname | Name by which other devices on the network will see this node. | text | [Tunnels](tunnels.md) |
| `http_client` · HTTP client | Select a saved client by tag or set HTTP, TLS and outbound options just for this request. | tag or a group of settings | [Routing](routing.md), [Services](services.md), [TLS and transports](tls.md) |
| `http_clients` · HTTP clients | Share download settings such as an outbound, HTTP version and TLS by referencing a client tag. | list of records | [Core settings](core.md) |
| `http_keepalive_disabled` · Disable HTTP keepalive | Open a new connection for each sign-in request. This can help with older gateways. | on or off | [Tunnels](tunnels.md) |
| `http_mask` · Sudoku HTTP settings | Set the mode, host name, path and TLS options for the server’s Sudoku HTTP profile. | group of settings | [Outbounds](outbounds.md) |
| `http_mask_mode` · Sudoku HTTP mode | Choose the HTTP exchange format expected by the Sudoku client. | text | [Inbounds](connections.md) |
| `http_proxy` · TUN HTTP proxy | Proxy settings used by TUN platform network requests. | group of settings | [Tunnels](tunnels.md) |

## I

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `i1` · First handshake template | AmneziaWG obfuscation string for the first handshake message. | text | [Tunnels](tunnels.md) |
| `i2` · Second handshake template | AmneziaWG obfuscation string for the second handshake message. | text | [Tunnels](tunnels.md) |
| `i3` · Third handshake template | AmneziaWG obfuscation string for the third handshake message. | text | [Tunnels](tunnels.md) |
| `i4` · Fourth handshake template | AmneziaWG obfuscation string for the fourth handshake message. | text | [Tunnels](tunnels.md) |
| `i5` · Fifth handshake template | Fifth AmneziaWG handshake obfuscation string. | text | [Tunnels](tunnels.md) |
| `id` · Registration ID | Device identifier from the existing Cloudflare profile. | text | [Tunnels](tunnels.md) |
| `idle_session_check_interval` · Idle session check interval | How often AnyTLS checks the pool and removes unused sessions. | duration | [Outbounds](outbounds.md) |
| `idle_session_timeout` · Idle session timeout | Time an unused AnyTLS session may remain before it is eligible for removal. | duration | [Outbounds](outbounds.md) |
| `idle_timeout` · Idle timeout | Close an unused connection after this interval, for example 1m. | duration | [Core settings](core.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md) |
| `ignore_client_bandwidth` · Ignore client bandwidth | Do not use the bandwidth reported by the client to control transfers. | on or off | [Inbounds](connections.md) |
| `inbound` · Inbound | Match traffic received through the selected inbound tag. | tag or list of tags | [DNS](dns.md), [Routing](routing.md) |
| `inbounds` · Inbounds | Set where to accept traffic. In rules, select the inbound tags to match. | list | [Core settings](core.md), [Inbounds](connections.md), [Services](services.md), [Tunnels](tunnels.md) |
| `include` · Include matching names | Keep only servers whose tags match this regular expression. | text | [Outbounds](outbounds.md) |
| `include_android_user` · Android user profiles | Numeric Android profile IDs to which routing should apply. | number or list | [Tunnels](tunnels.md) |
| `include_interface` · Included interfaces | Route traffic from these interfaces through TUN. Do not combine with interface exclusions. | text or a list | [Tunnels](tunnels.md) |
| `include_mac_address` · Included MAC addresses | Route traffic from devices with these hardware addresses through the tunnel. | text or a list | [Tunnels](tunnels.md) |
| `include_package` · Included applications | List Android app package IDs whose traffic should use the tunnel. | text or a list | [Tunnels](tunnels.md) |
| `include_uid` · Included user IDs | Route processes belonging to these numeric system user IDs through the tunnel. | number or list | [Tunnels](tunnels.md) |
| `include_uid_range` · Included UID ranges | Include users with IDs in the given ranges, for example 1000:1999. | text or a list | [Tunnels](tunnels.md) |
| `inet4_bind_address` · Local IPv4 address | Use this IPv4 address as the connection source. It must belong to the host. | text | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `inet4_range` · IPv4 FakeIP range | Subnet for synthetic IPv4 addresses. Avoid overlap with networks already in use. | text | [DNS](dns.md) |
| `inet6_bind_address` · Local IPv6 address | Use this IPv6 address as the connection source. It must belong to the host. | text | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `inet6_range` · IPv6 FakeIP range | Subnet for synthetic IPv6 addresses. Pick a prefix unused on your network. | text | [DNS](dns.md) |
| `initial_packet_size` · Initial packet size | Size in bytes of initial QUIC packets. Account for path MTU and outer transport headers. | number | [Core settings](core.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md) |
| `initial_path` · Initial rule set file | Local copy of a remote rule set used before the first successful network download. | text | [Routing](routing.md) |
| `insecure` · Skip certificate verification | Stop verifying the certificate chain and server name. This can allow a connection to an impostor. | on or off | [Outbounds](outbounds.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `insecure_concurrency` · Naive concurrency override | Override the number of parallel Naive connections. This changes transport behavior, so keep the default unless required. | number | [Outbounds](outbounds.md) |
| `interface` · Interface | Enter a network interface name on this device, for example eth0 or wlan0. | text or a list | [DNS](dns.md), [Outbounds](outbounds.md) |
| `interface_address` · Interface addresses | Map interface names to IP ranges and match addresses assigned to each interface. | group of settings | [DNS](dns.md), [Routing](routing.md) |
| `interface_name` · TUN interface name | Operating system name for the virtual interface. Choose an available name valid on the host. | text | [Tunnels](tunnels.md) |
| `interrupt_exist_connections` · Interrupt existing connections | Close old connections on selection changes so applications reconnect through the new outbound. | on or off | [Outbounds](outbounds.md) |
| `interval` · Run interval | How often to repeat this operation. Include a time unit, for example 15m. | duration | [Core settings](core.md), [Outbounds](outbounds.md) |
| `invert` · Invert match | Apply this rule when its condition does not match. | on or off | [DNS](dns.md), [Routing](routing.md) |
| `ip_accept_any` · Any IP in response | Match when a DNS response contains at least one address. | on or off | [DNS](dns.md) |
| `ip_cidr` · Destination IP ranges | Match a destination or a DNS answer address against an IP or CIDR range. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `ip_is_private` · Private destination IP | Match a destination or DNS answer address belonging to a private network. | on or off | [DNS](dns.md), [Routing](routing.md) |
| `ip_version` · IP version | Match IPv4 or IPv6 only. Omit this condition to allow either family. | `0`, `4`, `6` | [DNS](dns.md), [Routing](routing.md), [Services](services.md) |
| `iproute2_rule_index` · Routing rule priority | Starting priority for Linux policy routing rules installed by TUN automatic routing. | number | [Outbounds](outbounds.md), [Tunnels](tunnels.md) |
| `iproute2_table_index` · Routing table index | Linux routing table used for TUN routes. Pick an index unused by other network services. | number | [Outbounds](outbounds.md), [Tunnels](tunnels.md) |
| `ipv6_disabled` · Disable VPN IPv6 | Do not request IPv6 configuration from the gateway. IPv6 traffic will need another route. | on or off | [Tunnels](tunnels.md) |
| `issue_ca` · SSH certificate issuer | Certificate authority key used to issue certificates for the fallback SSH connection. | group of settings | [Inbounds](connections.md) |

## J

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `jc` · Junk packet count | Number of random packets added to the WireGuard Amnezia handshake. | number | [Tunnels](tunnels.md) |
| `jmax` · Maximum junk size | Maximum size of a random AmneziaWG junk packet. Keep it at least jmin. | number | [Tunnels](tunnels.md) |
| `jmin` · Minimum junk size | Minimum size of a random AmneziaWG junk packet. | number | [Tunnels](tunnels.md) |
| `join_link` · Call invitation | Enter a valid invitation link from the platform hosting the call. | text | [Inbounds](connections.md), [Outbounds](outbounds.md) |

## K

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `keep_alive` · Keep node API alive | Send periodic requests to the manager API client to detect a lost connection. | duration | [Services](services.md) |
| `keep_alive_period` · Keepalive period | Time between probes sent to keep an idle connection alive. | duration | [Core settings](core.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md) |
| `keep_alive_timeout` · Manager API keepalive timeout | How long to wait for a keepalive response before treating the connection as unavailable. | duration | [Services](services.md) |
| `keepalive_timeout` · Keepalive timeout | How long to wait for an AmneziaWG keepalive response. | number or range | [Tunnels](tunnels.md) |
| `kernel_rx` · Kernel TLS receive | Process incoming TLS records using the operating system’s kTLS support where available. | on or off | [Outbounds](outbounds.md), [TLS and transports](tls.md) |
| `kernel_tx` · Kernel TLS transmit | Use the operating system’s kTLS support to process outgoing TLS records where available. | on or off | [Outbounds](outbounds.md), [TLS and transports](tls.md) |
| `kex_algorithm` · SSH key exchange | Algorithms the SSH client may offer when negotiating session keys with the server. | text or a list | [Outbounds](outbounds.md) |
| `key` · Key | Use the key format required by the protocol. For TLS this is the private key matching the certificate. | key in the format required by the protocol | [Inbounds](connections.md), [Outbounds](outbounds.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `key_direction` · Key direction | Follow the OpenVPN profile. When directional keys are used, peers select opposite directions. | `server`, `client` | [Tunnels](tunnels.md) |
| `key_id` · Key ID | Enter the key ID supplied by the certificate authority for ACME account binding. | text | [TLS and transports](tls.md) |
| `key_path` · Private key file | Private key path on the server. Restrict file access to the account running the core. | text | [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `key_type` · Certificate key type | Choose a key algorithm and size supported by both the certificate authority and clients. | `ed25519`, `p256`, `p384`, `rsa2048`, `rsa4096` | [TLS and transports](tls.md) |

## L

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `level` · Log level | Choose the lowest severity to record. Debug levels produce more output and may include connection details. | one of the choices in the form | [Core settings](core.md) |
| `license_key` · License key | Associate the Cloudflare profile with an existing paid subscription. | text | [Tunnels](tunnels.md) |
| `lifetime` · Mapping lifetime | How long to request a router port mapping before renewal. | duration | [Services](services.md) |
| `link` · Connection link | Paste a complete supported link. The core extracts the server and sign-in settings from it. | text | [Outbounds](outbounds.md) |
| `listen` · Listen address | Local address for accepting connections. Use 127.0.0.1 or ::1 for access from this host only. | address | [Core settings](core.md), [Inbounds](connections.md), [Services](services.md), [Tunnels](tunnels.md) |
| `listen_port` · Listen port | Choose an unused port for incoming connections. Check the host firewall rules. | number | [Inbounds](connections.md), [Services](services.md), [Tunnels](tunnels.md) |
| `listen_ports` · Listen ports | Ports or port ranges where the service accepts connections. | text or a list | [Inbounds](connections.md) |
| `local_hostname` · Local hostname | Computer name that the VPN client reports to the gateway. | text | [Tunnels](tunnels.md) |
| `log` · Core log | Choose which core events to record and where to send them. | group of settings | [Core settings](core.md) |
| `loopback_address` · Loopback addresses | Choose addresses whose connections are looped back to the local device through TUN. | text or a list | [Tunnels](tunnels.md) |

## M

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `mac` · SSH message authentication | Message authentication algorithms permitted for the SSH connection. | text or a list | [Outbounds](outbounds.md) |
| `mac_key` · ACME MAC key | Use the secret supplied with the key ID to authenticate external account binding. | text | [TLS and transports](tls.md) |
| `machine_identification_enabled` · Identify this computer | Allow TNCC to use machine information to identify the device. | on or off | [Tunnels](tunnels.md) |
| `managed` · Managed users | Let the Shadowsocks management service update users on this inbound. | on or off | [Inbounds](connections.md) |
| `manager` · Controller | Tag of the manager or manager-api service. | text | [Services](services.md) |
| `masquerade` · HTTP response behavior | Set what Hysteria 2 returns for an ordinary web request, such as a file or text. | text | [Inbounds](connections.md) |
| `match_domain` · Proxied domains | Use the HTTP proxy for requests matching these domains. | text or a list | [Tunnels](tunnels.md) |
| `match_response` · Match DNS response | Enable for the latest untagged evaluate result or enter the tag of a specific result. | on, off or text | [DNS](dns.md) |
| `max_age` · CORS preflight lifetime | Seconds a browser may reuse a successful preflight result. | number | [Services](services.md) |
| `max_auth_tries` · SSH sign-in attempts | Maximum failed authentication attempts allowed per SSH connection. | number | [Inbounds](connections.md) |
| `max_buffered_amount` · Send buffer limit | Maximum bytes waiting to be sent through the call channel. A larger queue uses memory and can increase latency. | number | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `max_clients` · Maximum clients | Limit how many clients may connect to this server at once. | number | [Tunnels](tunnels.md) |
| `max_concurrency` · Concurrent streams | Limits the number of tasks assigned to an XHTTP connection at once. Leave max_connections empty when this limit is positive. | number or range | [TLS and transports](tls.md) |
| `max_concurrent_streams` · Concurrent stream limit | Limit the streams that may be open at the same time on a connection. | number | [Core settings](core.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md) |
| `max_connections` · Connection limit | Maximum physical connections used to carry multiplexed streams. | number, or a range in XHTTP | [Inbounds](connections.md), [TLS and transports](tls.md) |
| `max_early_data` · Maximum WebSocket early data | Maximum bytes accepted in a WebSocket request before the handshake completes. | number | [TLS and transports](tls.md) |
| `max_handshake_attempts` · Maximum handshake attempts | Maximum key handshake attempts before treating the peer as unavailable. | number or range | [Tunnels](tunnels.md) |
| `max_interval` · Maximum protection interval | Longest interval between out-of-memory protection checks. | duration | [Services](services.md) |
| `max_packet_size` · Maximum packet size | Upper bound for Gecko packet sizes in bytes. Account for the path MTU. | number | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `max_realms` · Realm limit | Maximum number of Realm groups available to this account. | number | [Services](services.md) |
| `max_stack` · Maximum stack size | Maximum stack size per goroutine in bytes. Exceeding it can terminate the process. | number | [Core settings](core.md) |
| `max_streams` · Maximum streams | Maximum concurrent streams that a single physical connection can carry. | number | [Inbounds](connections.md), [TLS and transports](tls.md) |
| `max_threads` · Thread limit | Limit OS threads created by the Go runtime. A limit that is too low can stop the process. | number | [Core settings](core.md) |
| `max_time_difference` · Reality clock tolerance | Maximum clock difference between client and server allowed during handshake validation. | duration | [TLS and transports](tls.md) |
| `max_version` · Maximum TLS version | Cap the highest negotiable TLS version. Leave unset to allow the latest supported version. | `1.0`, `1.1`, `1.2`, `1.3` | [TLS and transports](tls.md) |
| `mca_certificate` · Additional MCA certificate | Certificate for the additional identity check in OpenConnect multiple certificate authentication. | text or a list | [Tunnels](tunnels.md) |
| `mca_certificate_path` · MCA certificate file | Path to the extra certificate requested by the VPN gateway for MCA. | text | [Tunnels](tunnels.md) |
| `mca_key` · MCA private key | Private key corresponding to the additional MCA client certificate. | text or a list | [Tunnels](tunnels.md) |
| `mca_key_password` · MCA key password | Password for the encrypted private key of the additional MCA certificate. | text | [Tunnels](tunnels.md) |
| `mca_key_path` · MCA key file | Host path to the private key for the additional MCA certificate. | text | [Tunnels](tunnels.md) |
| `memory_limit` · Memory limit | Set a memory target for the core. Leave room for the panel and other processes. | text or a number | [Core settings](core.md), [Services](services.md) |
| `mesh_psk` · DERP mesh key | Secret used to secure communication between DERP servers in one group. | text | [Services](services.md) |
| `mesh_psk_file` · DERP mesh key file | Path to the shared mesh key file. | text | [Services](services.md) |
| `mesh_with` · DERP mesh peers | DERP servers this node uses to exchange client information. | group of settings or list of records | [Services](services.md) |
| `method` · Rejection method | Choose how to reject a request. The drop method discards it without a response. | method name | [DNS](dns.md), [Routing](routing.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [TLS and transports](tls.md) |
| `min_idle_session` · Minimum idle sessions | Keep this many idle AnyTLS sessions available for upcoming requests. | number | [Outbounds](outbounds.md) |
| `min_interval` · Minimum protection interval | Shortest interval between out-of-memory protection actions. | duration | [Services](services.md) |
| `min_packet_size` · Minimum packet size | Lower bound for Gecko packet sizes in bytes. It must not exceed the upper bound. | number | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `min_streams` · Minimum streams | Streams to group on an existing connection before opening another. | number | [Inbounds](connections.md), [TLS and transports](tls.md) |
| `min_version` · Minimum TLS version | Reject older TLS versions. Check that all clients support this minimum. | `1.0`, `1.1`, `1.2`, `1.3` | [TLS and transports](tls.md) |
| `mobile` · Mobile device | Mobile client information requested by the corporate VPN gateway. | group of settings | [Tunnels](tunnels.md) |
| `mode` · Operating mode | Choose how to handle traffic. For paired protocol settings, use compatible modes on both peers. | one of the modes for this type | [DNS](dns.md), [Routing](routing.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `mss_fix` · TCP MSS limit | Limit TCP segments inside the tunnel so packets fit within the available MTU. | number | [Tunnels](tunnels.md) |
| `mss_fix_disabled` · Disable MSS adjustment | Keep the original TCP maximum segment size without tunnel adjustments. | on or off | [Tunnels](tunnels.md) |
| `mss_fix_mode` · MSS calculation | Choose whether the limit describes a full packet with headers or a fixed segment size. | `mtu`, `fixed` | [Tunnels](tunnels.md) |
| `mtu` · MTU | Largest IP packet on the interface in bytes. Account for tunnel overhead if large packets are lost. | number | [Inbounds](connections.md), [Outbounds](outbounds.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `multiplex` · Multiplexing | Carry multiple streams over a single connection. The peer must support the selected mode. | on, off or multiplexing settings | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `multiplexing` · Mieru multiplexing | Choose how extensively Mieru combines logical connections on a shared transport. | text | [Outbounds](outbounds.md) |

## N

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `name` · Name | Use the name expected by this service. Letter case may matter. | text | [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [Tunnels](tunnels.md) |
| `neighbor_domain` · Neighbor domains | Resolve IPv4 and IPv6 queries for these suffixes using the neighbor table. | text or a list | [DNS](dns.md) |
| `netns` · Network namespace | Choose the namespace where the core opens sockets for this connection. | tag | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `network` · Network protocol | Restrict the connection or rule to selected protocols such as TCP or UDP. | one or more choices | [DNS](dns.md), [Routing](routing.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Tunnels](tunnels.md) |
| `network_interface_address` · Addresses by network type | Choose IP ranges to match on interfaces of each network type. | group of settings | [DNS](dns.md), [Routing](routing.md) |
| `network_is_constrained` · Constrained network | Match when the system limits data use on the active network. | on or off | [DNS](dns.md), [Routing](routing.md) |
| `network_is_expensive` · Metered network | Match networks the operating system marks as expensive or metered. | on or off | [DNS](dns.md), [Routing](routing.md) |
| `network_namespaces` · Network namespaces | Define isolated sets of interfaces and routes that other components can select by tag. | list of records | [Core settings](core.md) |
| `network_strategy` · Network selection | Choose whether to use the primary interface, fall back after a delay or try multiple networks at once. | `default`, `fallback`, `hybrid` | [Core settings](core.md), [DNS](dns.md), [Routing](routing.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `network_type` · Network types | Choose eligible interfaces, such as Wi-Fi or Ethernet. In a rule this matches the active network. | `cellular`, `ethernet`, `other`, `wifi` or a list | [Core settings](core.md), [DNS](dns.md), [Routing](routing.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `no_drop` · Keep sending rejections | Do not switch to silent drops during frequent rejections. Unavailable with the drop method. | on or off | [DNS](dns.md), [Routing](routing.md) |
| `no_grpc_header` · Omit the gRPC header | Skip the gRPC content type on XHTTP uploads if the intermediate server expects a different format. | on or off | [TLS and transports](tls.md) |
| `no_sse_header` · Omit the SSE header | Skip the event stream content type. If responses arrive all at once, also check buffering on the reverse proxy. | on or off | [TLS and transports](tls.md) |
| `no_udp` · TCP-only VPN | Disable the UDP data channel on networks where UDP is unavailable. | on or off | [Tunnels](tunnels.md) |
| `ns` · Authority records | Populate the Authority section of a predefined reply, for example with NS or SOA records. | text or a list | [DNS](dns.md) |
| `ns_certificate_type` · Legacy Netscape certificate type | Check the Netscape Cert Type field for compatibility with older OpenVPN certificates. | `server`, `client` | [Tunnels](tunnels.md) |
| `ntp` · Time synchronization | Choose a time server. TLS and time-sensitive protocols rely on an accurate clock. | group of settings | [Core settings](core.md) |

## O

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `obfs` · Protocol obfuscation | Packet transformation settings from the connection profile. Client and server need compatible values. | text | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `obfs_host` · Snell obfuscation host | Host name specified by the Snell obfs profile. Match the server settings. | text | [Outbounds](outbounds.md) |
| `obfs_mode` · Snell obfuscation mode | Choose the packet format expected by the other Snell peer. | `none`, `http`, `tls` | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `optimistic` · Optimistic DNS cache | Temporarily serve a stale answer while refreshing it in the background. You can limit how long that is allowed. | on, off or a group of settings | [DNS](dns.md) |
| `origin_ca_key` · Origin CA key | Authorize origin certificate issuance through Cloudflare Origin CA. | text | [TLS and transports](tls.md) |
| `outbound` · Outbound | Select the tag of the connection that should carry this traffic. | tag or list of tags | [Routing](routing.md), [Outbounds](outbounds.md), [Tunnels](tunnels.md) |
| `outbounds` · Outbounds | Select the exits available for forwarding traffic. Their order can affect selection. | list | [Core settings](core.md), [Outbounds](outbounds.md) |
| `output` · Log output | File or output stream for core events. File logging requires write access to the directory. | text | [Core settings](core.md) |
| `override_address` · Override destination address | Send the connection to this host. The original port is kept unless overridden. | text | [Routing](routing.md), [Inbounds](connections.md) |
| `override_android_vpn` · Override Android VPN handling | Account for an active Android VPN when selecting an interface. Check that routes do not form a loop. | on or off | [Routing](routing.md) |
| `override_dialer_options` · Override connection settings | Replace dialer settings such as interface or DNS for the outbounds supplied by this provider. | group of settings | [Outbounds](outbounds.md) |
| `override_domain` · Validation domain | Use another name for the validation record when ACME challenges are delegated through a CNAME. | text | [TLS and transports](tls.md) |
| `override_gateway` · Override gateway | Send traffic matching this rule through a different gateway. | text | [Routing](routing.md) |
| `override_port` · Override destination port | Send the connection to this port. The original host is kept unless overridden. | number | [Routing](routing.md), [Inbounds](connections.md) |

## P

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `package_name` · Package names | Match Android application IDs such as org.example.app. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `package_name_regex` · Package name pattern | Match Android application IDs using a regular expression. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `packet_encoding` · Packet encoding | Choose a UDP packet format understood by the proxy server. | packet encoding name | [Outbounds](outbounds.md) |
| `padding` · Stream padding | Add padding to multiplexed streams. This increases traffic volume. | on or off | [TLS and transports](tls.md) |
| `padding_max` · Maximum padding | Upper bound for Sudoku padding. More padding increases network usage. | number | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `padding_min` · Minimum padding | Lower bound for Sudoku packet padding. Keep it within the upper limit. | number | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `padding_scheme` · Padding scheme | Rules for padding AnyTLS packets. Use a scheme supported by the client and server. | text or a list | [Inbounds](connections.md) |
| `panic_on_fault` · Panic on memory fault | Change how the Go runtime handles certain memory faults. Keep the default outside diagnostics. | on or off | [Core settings](core.md) |
| `password` · Password | Use the account or protocol password expected by the other peer. | text | [Inbounds](connections.md), [Outbounds](outbounds.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `password_authentication_disabled` · Disable password authentication | Use when the gateway accepts another sign-in method such as a client certificate. | on or off | [Tunnels](tunnels.md) |
| `path` · Path | Use a host filesystem path for files, or the part after the hostname for HTTP, such as /dns-query. | text | [Core settings](core.md), [DNS](dns.md), [Routing](routing.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md) |
| `path_root` · HTTP path prefix | Shared prefix for Sudoku request paths. Configure both peers with the same value. | text | [Inbounds](connections.md) |
| `peer_address` · Peer IPv4 address | Internal IPv4 address of the remote end of a point-to-point tunnel. | text | [Tunnels](tunnels.md) |
| `peer_address_ipv6` · Peer IPv6 address | Internal IPv6 address of the remote tunnel peer. | text | [Tunnels](tunnels.md) |
| `peer_fingerprint` · Gateway fingerprints | Verify the peer certificate against fingerprints confirmed by the VPN administrator. | text or a list | [Tunnels](tunnels.md) |
| `peers` · Tunnel peers | Set a public key, reachable networks and a connection endpoint for each peer. | list of records | [Tunnels](tunnels.md) |
| `permit_without_stream` · Permit ping without stream | Allow gRPC keepalive without an active stream. | on or off | [TLS and transports](tls.md) |
| `persistent_keepalive_interval` · Persistent keepalive interval | Seconds between empty WireGuard packets sent to keep a NAT mapping open. | number | [Tunnels](tunnels.md) |
| `pfs` · Forward secrecy | Require ephemeral session keys for the secure connection. Check that the gateway supports this mode. | on or off | [Tunnels](tunnels.md) |
| `pid_file` · Namespace PID file | Path to the process ID file used to locate the created network namespace. | text | [Core settings](core.md) |
| `pin` · Token PIN | Personal code used to unlock the authentication token. Keep it private. | text | [Tunnels](tunnels.md) |
| `ping_interval` · Ping interval | Send a keepalive when no outgoing traffic has been sent for this interval. | duration | [Tunnels](tunnels.md) |
| `ping_restart` · Ping restart timeout | Restart the connection after this long without packets from the peer. | duration | [Tunnels](tunnels.md) |
| `ping_restart_disabled` · Disable ping restart | Do not reconnect automatically when keepalive packets stop arriving. | on or off | [Tunnels](tunnels.md) |
| `ping_timeout` · Ping timeout | How long to wait for an HTTP or gRPC ping response. | duration | [TLS and transports](tls.md) |
| `platform` · Platform | Call provider or tunnel platform settings. Available features depend on the platform. | platform name or platform settings | [Inbounds](connections.md), [Outbounds](outbounds.md), [Tunnels](tunnels.md) |
| `platform_version` · Mobile OS version | Operating system version included in mobile VPN client information. | text | [Tunnels](tunnels.md) |
| `plugin` · Shadowsocks plugin | Additional Shadowsocks transport supported by the server. Leave empty for a standard connection. | text | [Outbounds](outbounds.md) |
| `plugin_opts` · Plugin options | Options string for the selected Shadowsocks plugin in its expected format. | text | [Outbounds](outbounds.md) |
| `port` · Port | Rules match the destination port. In service settings, enter the connection port. | number or list | [DNS](dns.md), [Routing](routing.md), [Outbounds](outbounds.md), [Tunnels](tunnels.md) |
| `port_mapping` · Port mapping | Request a temporary mapping between an external and a local port on the router. | group of settings | [Services](services.md) |
| `port_range` · Destination port ranges | Match destination ports between the given bounds, for example 8000:8080. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `post_quantum` · Post-quantum negotiation | Use post-quantum key negotiation for Cloudflare connections. Requires a compatible transport. | on or off | [Inbounds](connections.md) |
| `pre_shared_key` · Pre-shared key | Additional shared WireGuard key for this peer. | text | [Tunnels](tunnels.md) |
| `preallocated_buffers_per_pool` · Preallocated buffers per pool | Reserve this many buffers in each pool. More buffers reduce allocations but increase initial memory use. | number | [Tunnels](tunnels.md) |
| `predefined` · Static DNS entries | Map each name to the addresses to return without querying an external resolver. | group of settings | [DNS](dns.md) |
| `prefer_go` · Prefer the Go resolver | Prefer Go name resolution when both Go and the system resolver are available. | on or off | [DNS](dns.md) |
| `prefer_ip` · Preferred IP family | Choose how MTProxy selects between IPv4 and IPv6 when reaching a server. | text | [Inbounds](connections.md) |
| `preferred_by` · Preferred by | Match a destination or domain that the chosen endpoint or DNS server prefers to handle. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `priority` · DNS server priority | Set the order in which OpenVPN clients should use the supplied DNS servers. | number | [Tunnels](tunnels.md) |
| `private_key` · Private key | This peer’s secret key in the format required by the protocol. Keep it on this peer. | text or a list | [Inbounds](connections.md), [Outbounds](outbounds.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `private_key_passphrase` · Private key passphrase | Passphrase to unlock the SSH key. Leave empty for a key without a passphrase. | text | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `private_key_path` · Private key path | Private key file on the core host. Check that the process has read permission. | text | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `process_name` · Process name | Match the program that opened the connection. The core needs permission to inspect processes. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `process_path` · Executable path | Match the full executable path of the process that opened the connection. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `process_path_regex` · Executable path pattern | Use a regular expression to match executable paths. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `product_id` · USB product ID | Numeric identifier of the USB device model. | number | [Services](services.md) |
| `profile` · Profile | Use a profile name supported by the chosen provider or keep its defaults. | profile name or settings | [Outbounds](outbounds.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `promote` · Prompt for this field | Expose a normally hidden field for manual entry. Do not supply a fixed value when enabled. | on or off | [Tunnels](tunnels.md) |
| `propagation_delay` · Propagation delay | Wait this long after creating the TXT record before checking it, for example 30s. | duration | [TLS and transports](tls.md) |
| `propagation_timeout` · Propagation timeout | Stop checking if the new TXT record is still missing from DNS after this time. | duration | [TLS and transports](tls.md) |
| `protect_path` · VPN protection socket | Path to a service socket that keeps outgoing connections outside the VPN, typically on Android. | text | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `protocol` · Application protocol | Match a protocol recognized by the core. A preceding sniff action may be required. | protocol name or list | [DNS](dns.md), [Routing](routing.md), [Inbounds](connections.md), [TLS and transports](tls.md) |
| `protocol_type` · API protocol | Choose HTTP or gRPC to match the manager peer. | `http`, `grpc` | [Services](services.md) |
| `provider` · Provider | The provider determines which credentials and connection settings are required. | one of the choices in the form | [Services](services.md), [TLS and transports](tls.md) |
| `providers` · Outbound providers | Load server lists from files or URLs and control how they refresh. | list | [Outbounds](outbounds.md) |
| `psk` · Snell shared key | Shared secret used by both Snell peers. Version 6 requires 12 to 255 bytes. | text | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `public_key` · Public key | Remote peer’s public key used to verify its identity. Check it against the peer profile. | text | [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `pull_filters` · Pushed option filters | Apply ordered rules to accept, ignore or reject options sent by the server. | list of records | [Tunnels](tunnels.md) |
| `push` · Pushed settings | Network, route and DNS options the VPN server sends to clients after sign-in. | group of settings | [Tunnels](tunnels.md) |

## Q

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `query_client_subnet` · Query client subnet | Match the EDNS Client Subnet already present in the incoming query. | text or a list | [DNS](dns.md) |
| `query_dnssec` · DNSSEC requested | Match whether the client requested DNSSEC validation records. | on or off | [DNS](dns.md) |
| `query_server_name` · ECH lookup name | Domain to query in DNS for ECH information when it is missing from the profile. | text | [TLS and transports](tls.md) |
| `query_type` · DNS query type | Match the requested record type, such as A for IPv4, AAAA for IPv6 or MX for mail. | record type or list of types | [DNS](dns.md), [Routing](routing.md) |
| `queue_length` · Queue length | Maximum number of packets waiting for transmission. A larger queue uses memory and can increase latency. | number | [Tunnels](tunnels.md) |
| `quic` · QUIC transport | Use QUIC over UDP. Verify server support and UDP port availability. | on or off | [Outbounds](outbounds.md) |
| `quic_congestion_control` · QUIC congestion control | Select how QUIC adjusts the send rate as network conditions change. | `bbr`, `bbr2`, `cubic`, `reno` | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `quic_session_receive_window` · QUIC session receive window | Total data a Naive QUIC session can receive before updating its flow control window. | text or a number | [Outbounds](outbounds.md) |

## R

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `race` · Race DNS responses | Check later rules while waiting for the selected response. The first matching race rule wins. Incompatible with speculative queries. | on or off | [DNS](dns.md) |
| `random_trailers` · Random packet trailers | Add random data to AmneziaWG packet tails to change their size. | on or off | [Tunnels](tunnels.md) |
| `rate_limiters` · Rate limiters | Rate limiter tags applied to node requests. | list of strings | [Services](services.md) |
| `rcode` · DNS response code | Set the result of a predefined DNS response, for example NOERROR or NXDOMAIN. | DNS response code | [DNS](dns.md) |
| `read_buffer` · Read buffer | Bytes reserved for incoming call data. Increase only when necessary. | number | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `read_buffer_size` · Read buffer | Memory reserved for incoming mKCP data in MiB. Consider the total across all active connections. | MiB | [TLS and transports](tls.md) |
| `reality` · Reality settings | Configure Reality keys, IDs and handshake options to match the peer profile. | group of settings | [TLS and transports](tls.md) |
| `realm` · Realm connection | Set the Hysteria 2 coordination service, group ID and external address discovery options. | group of settings | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `realm_id` · Realm ID | Group identifier used by Hysteria 2 peers to find one another on the Realm server. | text | [Services](services.md) |
| `reconnect_delay` · Reconnect delay | Wait this long after disconnection before the next connection attempt. | duration | [Outbounds](outbounds.md), [Tunnels](tunnels.md) |
| `reconnect_timeout` · Reconnect timeout | How long to keep trying to reconnect after the link fails. | duration | [Tunnels](tunnels.md) |
| `record_fragment` · TLS record fragmentation | Split the initial handshake across TLS records. Use separately from ordinary fragmentation. | on or off | [Outbounds](outbounds.md), [TLS and transports](tls.md) |
| `recreate` · Recreate registration | Request a new device registration if the saved profile has stopped working. | on or off | [Tunnels](tunnels.md) |
| `redirect_gateway` · Redirect default gateway | Route default traffic through the VPN. Check that the server and panel remain reachable. | on or off | [Tunnels](tunnels.md) |
| `redirect_gateway_flags` · Gateway redirection flags | Extra OpenVPN flags for modifying the default route. Use the values from the connection profile. | text or a list | [Tunnels](tunnels.md) |
| `redirect_private` · Keep the original gateway | Apply OpenVPN redirection options without replacing the default route. | on or off | [Tunnels](tunnels.md) |
| `region` · Connection region | Preferred region for the provider tunnel. Leave blank to let the service select it. | text | [Inbounds](connections.md) |
| `region_id` · Region ID | Choose the provider region that serves the DNS zone. | text | [TLS and transports](tls.md) |
| `reject_after_time` · Reject-after interval | Time range after which AmneziaWG rejects repeated handshakes. | number or range | [Tunnels](tunnels.md) |
| `rekey_after_time` · Rekey interval | Time range before AmneziaWG rekeys. | number or range | [Tunnels](tunnels.md) |
| `rekey_timeout` · Rekey timeout | How long to wait for a rekey response. | number or range | [Tunnels](tunnels.md) |
| `relay_server_port` · Relay server port | Port where this node accepts traffic to relay to other devices. | number | [Tunnels](tunnels.md) |
| `relay_server_static_endpoints` · Static relay endpoints | Advertise reachable external addresses and ports for clients connecting to this relay. | list of strings | [Tunnels](tunnels.md) |
| `remote` · Remote peer | Enter the IP address or hostname of the remote OpenVPN peer. | text | [Tunnels](tunnels.md) |
| `remote_certificate_eku` · Peer extended key usage | Extended Key Usage that must be present in the peer certificate. | text | [Tunnels](tunnels.md) |
| `remote_certificate_ku` · Peer key usage | Allowed Key Usage values in the peer certificate, as specified in the OpenVPN profile. | text or a list | [Tunnels](tunnels.md) |
| `remote_certificate_tls` · Peer TLS certificate role | Check that the presented certificate is valid for the expected server or client role. | `server`, `client`, `none` | [Tunnels](tunnels.md) |
| `remote_port` · Remote port | Port used by the remote OpenVPN peer on the outer network. | number | [Tunnels](tunnels.md) |
| `remote_random` · Randomize remotes | Shuffle the server list before connection attempts to spread them across peers. | on or off | [Tunnels](tunnels.md) |
| `remove_client_subnet` · Remove client subnet | Strip EDNS Client Subnet before forwarding the query to the next resolver. | on or off | [DNS](dns.md) |
| `remove_emojis` · Remove emoji from names | Strip emoji from outbound tags when loading servers. Review name filters after changing this option. | on or off | [Outbounds](outbounds.md) |
| `renegotiate_bytes` · Renegotiate after bytes | Amount of data in bytes that triggers key renegotiation. | number | [Tunnels](tunnels.md) |
| `renegotiate_disabled` · Disable scheduled renegotiation | Do not start timed key renegotiation. Keep the default unless required by the server. | on or off | [Tunnels](tunnels.md) |
| `renegotiate_interval` · Key renegotiation interval | Time before negotiating fresh keys for an active VPN session. | duration | [Tunnels](tunnels.md) |
| `renegotiate_packets` · Renegotiate after packets | Number of packets that triggers OpenVPN session key renegotiation. | number | [Tunnels](tunnels.md) |
| `replay_window` · Replay window | How far packets may arrive out of order and still pass replay checks. | number | [Tunnels](tunnels.md) |
| `replay_window_time` · Replay window time | Maximum delay for an out-of-order packet within the replay window. | duration | [Tunnels](tunnels.md) |
| `reported_os` · Reported operating system | Operating system identifier reported to the gateway. Use a value supported by your VPN service. | text | [Tunnels](tunnels.md) |
| `request_type` · Certificate request type | Select the key type requested for the origin certificate. | `origin-rsa`, `origin-ecc` | [TLS and transports](tls.md) |
| `requested_validity` · Requested validity | Request this many days of validity within the certificate authority’s limits. | one of the choices in the form | [TLS and transports](tls.md) |
| `resolve_domains` · Resolver domains | Domains whose queries should use this VPN-provided resolver. | text or a list | [Tunnels](tunnels.md) |
| `resolvers` · DNS resolvers | Use these servers to check the validation record. Enter each address with its port. | text or a list | [TLS and transports](tls.md) |
| `response_answer` · Answer records to match | Check records in the Answer section of the selected DNS response. | text or a list | [DNS](dns.md) |
| `response_extra` · Additional records to match | Check records in the Additional section of the selected DNS response. | text or a list | [DNS](dns.md) |
| `response_ns` · Authority records to match | Check the Authority section of the DNS response for name server or zone information. | text or a list | [DNS](dns.md) |
| `response_rcode` · Response code to match | Match a DNS result code such as NXDOMAIN. Select the evaluate response to inspect first. | DNS response code | [DNS](dns.md) |
| `reuse` · Reuse connections | Allow Snell to send new requests over an existing compatible connection. | on or off | [Outbounds](outbounds.md) |
| `reuse_addr` · Reuse address | Allow a socket to reuse a local address where the operating system permits it. | on or off | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `reverse_mapping` · Reverse mapping | Remember domain names from DNS answers so later IP connections can be routed by domain. | on or off | [DNS](dns.md) |
| `rewrite_host` · Rewrite Host header | Set the HTTP Host header to the destination server name when forwarding requests. | on or off | [Inbounds](connections.md) |
| `rewrite_ttl` · Override response TTL | Set the DNS answer lifetime in seconds. Zero prevents reuse. Leave blank to keep the original TTL. | number | [DNS](dns.md), [Routing](routing.md) |
| `route` · Routing | Rules run in order. Set a fallback outbound for traffic left without a route. | group of settings | [Routing](routing.md), [Outbounds](outbounds.md) |
| `route_address` · Routed networks | Send these IP prefixes through the tunnel when automatic routing is enabled. Use CIDR notation. | text or a list | [Tunnels](tunnels.md) |
| `route_address_set` · Routed rule sets | Select rule sets whose IP prefixes will be routed through the tunnel. | text or a list | [Tunnels](tunnels.md) |
| `route_exclude_address` · Excluded networks | List CIDR ranges that should remain reachable outside the tunnel. | text or a list | [Tunnels](tunnels.md) |
| `route_exclude_address_set` · Excluded rule sets | Exclude IP ranges provided by these rule sets from TUN routing. | text or a list | [Tunnels](tunnels.md) |
| `route_gateway` · Route gateway | Gateway address for VPN routes without their own next hop. | text | [Tunnels](tunnels.md) |
| `route_metric` · Route metric | Priority among otherwise equivalent routes. A lower metric is usually preferred. | number | [Tunnels](tunnels.md) |
| `route_no_pull` · Ignore pushed routes | Keep routing under local control. Configure required networks yourself. | on or off | [Tunnels](tunnels.md) |
| `routes` · Tunnel routes | List networks that should be reachable through this VPN connection. | text or a list | [Tunnels](tunnels.md) |
| `routing_mark` · Routing mark | Set a numeric mark for Linux policy routing. Match it to rules and routing tables on the host. | text or a number | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `rule_set` · Rule sets | Define local or remote collections of conditions. Reference them by tag inside a rule. | tag, list of tags or rule set definitions | [DNS](dns.md), [Routing](routing.md) |
| `rule_set_ip_cidr_match_source` · Match source IP in rule sets | Compare the IP ranges in a rule set against the source address instead of the destination. | on or off | [DNS](dns.md), [Routing](routing.md) |
| `rules` · Rules | Conditions are checked in list order. Put specific exceptions before broader rules. | list of records | [DNS](dns.md), [Routing](routing.md) |

## S

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `s1` · AmneziaWG S1 | AmneziaWG S1 profile value. | number | [Tunnels](tunnels.md) |
| `s2` · AmneziaWG S2 | AmneziaWG S2 profile value. | number | [Tunnels](tunnels.md) |
| `s3` · AmneziaWG S3 | AmneziaWG S3 profile value. | number | [Tunnels](tunnels.md) |
| `s4` · AmneziaWG S4 | AmneziaWG S4 profile value. | number | [Tunnels](tunnels.md) |
| `safety_margin` · Memory safety margin | Keep this amount of memory free before out-of-memory protection activates. | text or a number | [Services](services.md) |
| `sc_max_buffered_posts` · Queued uploads | Limit the number of pending XHTTP uploads. A longer queue can absorb delays but uses more memory. | number | [TLS and transports](tls.md) |
| `sc_max_each_post_bytes` · Bytes per upload | Maximum size of one request body. For HTTP 413 errors, compare this with the proxy's upload limit. | byte count or range | [TLS and transports](tls.md) |
| `sc_min_posts_interval_ms` · Minimum upload interval | Milliseconds between requests in packet-up mode. A longer interval reduces the request rate and may slow uploads. | milliseconds or a range in milliseconds | [TLS and transports](tls.md) |
| `sc_stream_up_server_secs` · Server response interval | In stream-up mode the server writes to the stream periodically. Choose an interval shorter than the proxy's idle timeout. | seconds or a range in seconds | [TLS and transports](tls.md) |
| `search_domains` · DNS search domains | Suffixes the client may append when resolving a short hostname. | text or a list | [Tunnels](tunnels.md) |
| `secret` · Access secret | Use the same secret in the client to authenticate requests. Keep it private. | text | [Core settings](core.md), [Inbounds](connections.md), [Services](services.md), [Tunnels](tunnels.md) |
| `secret_path` · Token secret file | Path to the one-time code secret file. Restrict access to the core process. | text | [Tunnels](tunnels.md) |
| `security` · VMess security | Data protection method for VMess. Use a mode supported by both peers. | one of the choices in the form | [Outbounds](outbounds.md) |
| `security_token` · Session token | Supply this with temporary provider credentials and renew it when it expires. | text | [TLS and transports](tls.md) |
| `seed` · Shared mKCP seed | If the profile specifies a seed, use the same value at both ends. Keep it with the other connection credentials. | text | [TLS and transports](tls.md) |
| `seq_key` · Sequence field name | Name of the field carrying the chunk number outside the path. The default header is X-Seq. | text | [TLS and transports](tls.md) |
| `seq_placement` · Sequence location | Where the receiver looks for the chunk number. Match the sender and check that intermediaries preserve it. | `path`, `cookie`, `header` or `query` | [TLS and transports](tls.md) |
| `serial` · USB serial number | Device serial number used to select one model among identical devices. | text | [Services](services.md) |
| `server` · Server | Enter the remote host without a port. In DNS rules, select an existing resolver tag. | address or tag | [Core settings](core.md), [DNS](dns.md), [Routing](routing.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `server_max_header_bytes` · Maximum header size | Number of bytes the server accepts in request headers. Also check the reverse proxy's limit if headers carry data. | bytes | [TLS and transports](tls.md) |
| `server_name` · TLS server name | Domain used for certificate verification and sent as SNI unless disabled. | text | [Outbounds](outbounds.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `server_name_type` · Server name matching | Choose how to compare the expected name with the VPN server certificate. | `subject`, `name`, `name-prefix`, `name-suffix` | [Tunnels](tunnels.md) |
| `server_port` · Server port | Port where the remote peer accepts this protocol. | number | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `server_ports` · Server ports | Ports and port ranges available for connection. Ensure the receiving server accepts them. | text or a list | [Outbounds](outbounds.md) |
| `server_url` · Server URL | Enter the full service URL, including the scheme and any required API path. | text | [Services](services.md), [TLS and transports](tls.md) |
| `server_version` · SSH server version | Version string advertised by the SSH server during connection setup. | text | [Inbounds](connections.md) |
| `servers` · Servers | List available servers. Order matters for sequential fallback and default selection. | list of server tags or records | [DNS](dns.md), [Services](services.md), [Tunnels](tunnels.md) |
| `service` · Linked service | Select the tag of the configured service that will handle the request. | text | [DNS](dns.md) |
| `service_name` · gRPC service name | gRPC service name used to route calls inside HTTP/2. | text | [TLS and transports](tls.md) |
| `services` · Services | Configure background services and select the connections they use. | list of records | [Services](services.md) |
| `session_id_length` · Session ID length | Enter a positive length or range, such as 16 or 16-24, when using a custom character set. The core rejects too few possible IDs. | number or range | [XHTTP and mKCP](tls.md#xhttp-and-mkcp) |
| `session_id_table` · Session ID characters | Choose the character set specified by the XHTTP profile and set its length. Leave both fields blank for standard UUIDs. | text from the profile | [XHTTP and mKCP](tls.md#xhttp-and-mkcp) |
| `session_key` · Session field name | Name used for the session ID outside the path. The default header is X-Session. | text | [TLS and transports](tls.md) |
| `session_placement` · Session ID location | Where to look for the ID that ties requests to the same session. The default is the path. | `path`, `cookie`, `header` or `query` | [TLS and transports](tls.md) |
| `set_system_proxy` · Set as system proxy | Update the system proxy settings so compatible applications use this inbound. | on or off | [Inbounds](connections.md) |
| `short_id` · Reality short ID | Use a Reality identifier allowed by the server. The client value must appear in the server list. | text or a list | [TLS and transports](tls.md) |
| `sni` · Encrypted DNS server name | Server name for TLS negotiation when connecting to DNS over DoT or DoH. | text | [Tunnels](tunnels.md) |
| `sniffer` · Protocol sniffers | Choose analyzers that identify the protocol, server name and other data for later rules. | text or a list | [Routing](routing.md) |
| `source_hostname` · Source hostname | Match a source device name from neighbor information such as DHCP leases. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `source_ip_cidr` · Source IP ranges | Match the source IP against an address or CIDR prefix such as 192.0.2.0/24. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `source_ip_is_private` · Private source IP | Match traffic originating from a local or private address. | on or off | [DNS](dns.md), [Routing](routing.md) |
| `source_mac_address` · Source MAC address | Match a local device by hardware address. Requires neighbor information. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `source_port` · Source port | Match the port used by the client to send the packet. | number or list | [DNS](dns.md), [Routing](routing.md) |
| `source_port_range` · Source port ranges | Match source ports within the given bounds, for example 10000:20000. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `speculative` · Speculative query | Send the query while preceding race rules are pending. Use its result only if none of those rules match. | on or off | [DNS](dns.md) |
| `speed` · Speed limit | Cap the transfer rate for the selected user or traffic group. | text or a number | [Outbounds](outbounds.md) |
| `spoof` · Additional TLS name | Name used for the extra packet during TLS setup. Leave empty for a normal handshake. | text | [TLS and transports](tls.md) |
| `spoof_method` · Extra TLS packet method | Select how to handle the additional TLS segment. Method availability depends on the operating system. | `wrong-sequence`, `wrong-checksum`, `wrong-ack`, `wrong-md5`, `wrong-timestamp` | [TLS and transports](tls.md) |
| `ssh_server` · SSH server | Set up SSH access to this node, including session and forwarding limits. | on, off or a group of settings | [Tunnels](tunnels.md) |
| `stack` · TUN network stack | Choose the TCP/IP implementation for the virtual interface. Availability depends on platform and build. | `system`, `gvisor`, `mixed` | [Tunnels](tunnels.md) |
| `stamp` · DNS stamp | Paste the full sdns:// string containing the server address and transport settings. | text | [DNS](dns.md) |
| `state_directory` · State directory | Stores registration and node state. Preserve this directory when moving the server. | text | [Tunnels](tunnels.md) |
| `static_challenge` · Static challenge | Prompt for an extra response used with the primary OpenVPN password. | text | [Tunnels](tunnels.md) |
| `static_challenge_echo` · Show challenge response | Allow the extra response to appear during entry. Keep off for sensitive codes. | on or off | [Tunnels](tunnels.md) |
| `static_key` · Static key | Shared OpenVPN key material. It must match the other peer. | text or a list | [Tunnels](tunnels.md) |
| `static_key_path` · Static key file | Path to the shared OpenVPN key on the host. The core needs read access. | text | [Tunnels](tunnels.md) |
| `stats` · V2Ray API statistics | Select counters exposed to compatible V2Ray API clients. | group of settings | [Core settings](core.md) |
| `status_code` · HTTP status code | Numeric status returned to the client, for example 200 for success. | number | [Inbounds](connections.md) |
| `store` · Trust store | Choose the source of root certificates used to verify remote servers. | `system`, `mozilla`, `chrome`, `none` | [Core settings](core.md) |
| `store_dns` · Persist DNS cache | Save DNS answers to disk so entries still within their lifetime survive restarts. | on or off | [Core settings](core.md) |
| `store_fakeip` · Persist FakeIP | Keep mappings between synthetic IP addresses and domains across restarts. | on or off | [Core settings](core.md) |
| `store_masque_config` · Persist MASQUE settings | Reuse saved MASQUE setup data after a restart. | on or off | [Core settings](core.md) |
| `store_subscriptions` · Persist subscriptions | Reuse the last saved server list while the subscription refreshes. | on or off | [Core settings](core.md) |
| `store_warp_config` · Persist WARP settings | Reuse saved WARP registration data after a restart. | on or off | [Core settings](core.md) |
| `strategy` · Selection strategy | Control how the core chooses among candidates and when it tries another one. | one of the choices for this type | [DNS](dns.md), [Routing](routing.md), [Outbounds](outbounds.md) |
| `stream_receive_window` · Stream receive window | Amount of data allowed in flight per QUIC stream. Large windows use more memory. | text or a number | [Core settings](core.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md) |
| `strict_mode` · Strict ShadowTLS mode | Enable stricter handshake checks in ShadowTLS version 3. Check client compatibility. | on or off | [Inbounds](connections.md) |
| `strict_route` · Strict routing | Enforce TUN routing more strictly to prevent traffic from bypassing the tunnel. Local access may be affected. | on or off | [Tunnels](tunnels.md) |
| `stun` · DERP STUN | STUN settings that help clients discover the DERP server’s external address. | number or group of settings | [Services](services.md) |
| `stun_domain_resolver` · STUN domain resolver | Select the DNS resolver used to look up STUN server names. | tag or a group of settings | [Services](services.md) |
| `stun_servers` · STUN servers | Use these servers to discover the external address and port behind NAT. Include port numbers. | text or a list | [Services](services.md) |
| `subdomain` · Subdomain | Name within the managed zone where the provider creates a validation record. | text | [TLS and transports](tls.md) |
| `submission_key` · Submission key | Parameter name the gateway expects when submitting the form. It may differ from the displayed label. | text | [Tunnels](tunnels.md) |
| `support_x25519mlkem768` · X25519MLKEM768 support | Allow this group during Reality key negotiation when the peer also supports it. | on or off | [TLS and transports](tls.md) |
| `system` · System interface | Create a network interface in the operating system. The process may need additional privileges. | on or off | [Outbounds](outbounds.md), [Tunnels](tunnels.md) |
| `system_interface` · System Tailscale interface | Create a Tailscale network interface available to applications on the host. | on or off | [Tunnels](tunnels.md) |
| `system_interface_mtu` · System interface MTU | Maximum packet size in bytes for the new system network interface. | number | [Tunnels](tunnels.md) |
| `system_interface_name` · System interface name | Operating system name for the new network interface. Use an available name. | text | [Tunnels](tunnels.md) |
| `system_trust_disabled` · Disable system trust | Ignore system trust roots. Configure a trusted authority or verified fingerprint first. | on or off | [Tunnels](tunnels.md) |

## T

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `table_type` · Sudoku table type | Select the encoding table type used by the other peer. | text | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `tag` · Tag | Assign a unique name for references elsewhere. Check those references before renaming it. | usually text | [Core settings](core.md), [DNS](dns.md), [Routing](routing.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `taildrop_directory` · Taildrop directory | Writable folder where files received through Taildrop are stored. | text | [Tunnels](tunnels.md) |
| `tcp_fast_open` · TCP Fast Open | Send data during TCP setup when supported by both peers and the network. | on or off | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `tcp_keep_alive` · TCP keepalive delay | Idle time before sending the first TCP probe, for example 30s. | duration | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `tcp_keep_alive_enabled` · VPN TCP keepalive | Send probes to detect a lost connection during idle periods. | on or off | [Tunnels](tunnels.md) |
| `tcp_keep_alive_interval` · TCP keepalive interval | Time between repeated TCP probes when the previous one went unanswered. | duration | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `tcp_multi_path` · Multipath TCP | Allow one connection to use multiple network paths. Requires system MPTCP support. | on or off | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `text` · Option prefix | Beginning of the pushed OpenVPN option to which this filter action applies. | text | [Tunnels](tunnels.md) |
| `throttle_check_interval` · Limit recalculation interval | How often MTProxy recalculates each user’s share of the connection budget. | duration | [Inbounds](connections.md) |
| `throttle_max_connections` · Shared connection limit | Connection budget shared among MTProxy users. New connections are denied when a user reaches their share. | number | [Inbounds](connections.md) |
| `timeout` · Timeout | Maximum time to wait for this operation. Include the unit, for example 500ms or 5s. | duration | [DNS](dns.md), [Routing](routing.md), [Outbounds](outbounds.md), [Services](services.md) |
| `timestamp` · Log timestamps | Include a time on each entry to correlate events across services. | on or off | [Core settings](core.md) |
| `tls` · TLS settings | Configure certificate verification, the server name and encrypted connection options. | group of settings | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `tls_fragment` · Fragment ClientHello | Split the initial TLS message during transmission. This can increase connection setup time. | on or off | [Routing](routing.md) |
| `tls_fragment_fallback_delay` · TLS fragment fallback delay | Delay between parts of a TLS message if timing cannot be determined automatically. | duration | [Routing](routing.md) |
| `tls_record_fragment` · Split TLS records | Send the initial handshake across multiple TLS records. Select only one fragmentation method. | on or off | [Routing](routing.md) |
| `tls_spoof` · Extra TLS name for this rule | Set the name used in an extra TLS segment only on connections matched by this rule. | text | [Routing](routing.md) |
| `tls_spoof_method` · TLS segment handling | Handling method for the extra segment of matching connections. Used with tls_spoof. | `wrong-sequence`, `wrong-checksum`, `wrong-ack`, `wrong-md5`, `wrong-timestamp` | [Routing](routing.md) |
| `tls_timeout` · TLS retry timeout | Time OpenVPN waits for a control packet acknowledgment before retransmitting it. | duration | [Tunnels](tunnels.md) |
| `tncc` · TNCC device check | Configure the device compliance check used when connecting to the VPN. | group of settings | [Tunnels](tunnels.md) |
| `to` · Range end | Inclusive upper bound of the numeric range. | number | [Core settings](core.md) |
| `token` · Access token | Enter the service token or configure the one-time code method required by the server. | token or token settings | [Inbounds](connections.md), [Services](services.md), [Tunnels](tunnels.md) |
| `tolerance` · Switch tolerance | Minimum latency improvement in milliseconds before the URL test group switches outbounds. | number | [Outbounds](outbounds.md) |
| `tolerate_time_skewness` · Clock skew tolerance | Maximum clock difference allowed between client and server during connection checks. | duration | [Inbounds](connections.md) |
| `topology` · Address topology | Choose how OpenVPN assigns peer addresses. Both sides must use a compatible topology. | `net30`, `p2p`, `subnet` | [Tunnels](tunnels.md) |
| `torrc` · Tor configuration | Provide torrc configuration settings for the Tor process at startup. | group of settings | [Outbounds](outbounds.md) |
| `total` · Traffic allowance | Total amount of data allowed before the limit takes effect. Include a size unit. | text or a number | [Outbounds](outbounds.md) |
| `trace_back` · Crash traceback detail | Choose which Go call stacks are printed when the process fails. | text | [Core settings](core.md) |
| `traffic_limiters` · Traffic limiters | Traffic limiter tags applied to node clients. | list of strings | [Services](services.md) |
| `traffic_pattern` · Mieru traffic profile | Mieru transfer profile. Use the string supplied in a compatible configuration. | text | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `transport` · Transport | Select how data travels between peers. Match the transport type and settings on both ends. | transport name or settings | [Inbounds](connections.md), [Outbounds](outbounds.md), [Tunnels](tunnels.md) |
| `trojan_interval` · Device check interval | Time between device health reports, such as HIP, when required by the gateway. | duration | [Tunnels](tunnels.md) |
| `trusted_x_forwarded_for` · Headers for accepting X-Forwarded-For | List header names set by your trusted reverse proxy. An empty list ignores forwarded addresses. Only allow the proxy to set these headers. | list of strings | [TLS and transports](tls.md) |
| `tti` · mKCP send interval | Milliseconds between sends. The default is 50 ms. Shorter intervals increase processing overhead. | milliseconds | [TLS and transports](tls.md) |
| `ttl` · DNS record TTL | Set how long resolvers cache the temporary TXT record used to verify a domain. | duration | [TLS and transports](tls.md) |
| `tunnel_dialer` · Tunnel connection | Choose the outbound, interface and connection settings used to carry tunnel traffic. | group of settings | [Inbounds](connections.md) |
| `type` · Type | Select the available settings. Changing the type removes incompatible fields. | one of the choices in the form | [Core settings](core.md), [DNS](dns.md), [Routing](routing.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |

## U

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `udp_connect` · Connect UDP socket | Associate the UDP socket with a single destination when opening the connection. | on or off | [Routing](routing.md) |
| `udp_disable_domain_unmapping` · Keep the UDP packet address | Return the packet’s original address instead of mapping it back to the requested domain. Some UDP clients require this. | on or off | [Routing](routing.md) |
| `udp_filtering` · UDP filtering | Choose which remote addresses and ports may send packets back through NAT. | `endpoint_independent`, `address_dependent`, `address_and_port_dependent` | [Inbounds](connections.md), [Tunnels](tunnels.md) |
| `udp_fragment` · UDP fragmentation | Allow large UDP packets to be split into IP fragments. Some networks discard them. | on or off | [Core settings](core.md), [DNS](dns.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `udp_initial_packet_size` · Initial UDP packet size | Size in bytes of the first datagram. Excessive values can cause loss during connection setup. | number | [Outbounds](outbounds.md) |
| `udp_keepalive_period` · UDP keepalive period | Interval between probes used to maintain a UDP mapping through routers and NAT. | duration | [Outbounds](outbounds.md) |
| `udp_mapping` · UDP mapping | Choose when NAT reuses an external address and port for different destinations. | `endpoint_independent`, `address_dependent`, `address_and_port_dependent` | [Inbounds](connections.md), [Tunnels](tunnels.md) |
| `udp_nat_max` · UDP NAT entry limit | Bound the number of simultaneous address and port mappings to control memory use. | number | [Inbounds](connections.md), [Tunnels](tunnels.md) |
| `udp_over_stream` · UDP over stream | Carry UDP over a reliable QUIC stream instead of individual datagrams. Loss can increase latency. | on or off | [Outbounds](outbounds.md) |
| `udp_over_tcp` · UDP over TCP | Carry UDP datagrams inside a TCP stream. Requires peer support and can increase latency on lossy links. | on, off or a group of settings | [Outbounds](outbounds.md) |
| `udp_relay_mode` · UDP relay mode | Select how TUIC relays UDP datagrams based on the peer’s capabilities. | `native`, `quic` | [Outbounds](outbounds.md) |
| `udp_timeout` · UDP session timeout | Discard a UDP session after this period without packets, for example 5m. | duration | [Routing](routing.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [Tunnels](tunnels.md) |
| `unified_delay` · Unified delay | Use a consistent latency measurement when comparing outbounds that use different protocols. | group of settings | [Core settings](core.md) |
| `up` · Upload bandwidth | Enter an upload rate with its unit, for example 20 Mbps. Use one rate format at a time. | text or a number | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `up_mbps` · Upload speed | Available upload capacity from this peer in megabits per second. Overestimating it can increase loss. | number | [Inbounds](connections.md), [Outbounds](outbounds.md), [TLS and transports](tls.md) |
| `update_interval` · Update interval | How often to fetch a fresh copy of the resource. For example, 24h means once a day. | duration | [Routing](routing.md), [Outbounds](outbounds.md), [Services](services.md) |
| `uplink_capacity` · Upload capacity | Estimated mKCP upload rate in MiB/s. An overestimate can build up a queue on a slower connection. | number | [TLS and transports](tls.md) |
| `uplink_chunk_size` · Upload chunk size | How many bytes to send per chunk. Check the header and cookie limits of the intermediate server for the selected upload mode. | byte count or range | [TLS and transports](tls.md) |
| `uplink_data_key` · Upload field name | The name of the header or cookie carrying the data. Use the name expected by the receiver. | text | [TLS and transports](tls.md) |
| `uplink_data_placement` · Upload data location | Choose where the request carries data. Header and cookie delivery require packet-up mode. | `auto`, `body`, `cookie` or `header` | [TLS and transports](tls.md) |
| `uplink_http_method` · Upload HTTP method | The default is POST. Use GET only with a matching packet-up profile. | `POST` or `GET` | [TLS and transports](tls.md) |
| `upload_ratio` · Upload weight | Set the relative share of outgoing traffic assigned to this group member. | number | [Outbounds](outbounds.md) |
| `url` · Resource URL | Full URL including the scheme, hostname and path to the resource. | text | [Routing](routing.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md) |
| `use_all_providers` · Use all providers | Include eligible outbounds from every configured provider, subject to filters. | on or off | [Outbounds](outbounds.md) |
| `use_http2` · Use HTTP/2 | Use HTTP/2 transport for MASQUE. Check that the server supports it. | on or off | [Outbounds](outbounds.md) |
| `use_ipv6` · Use IPv6 | Enable IPv6 in the MASQUE tunnel. Check assigned addresses and allowed prefixes. | on or off | [Outbounds](outbounds.md) |
| `use_l4_proxy` · Layer 4 proxy | Use TCP and UDP level proxying for MASQUE where supported by the profile. | on or off | [Outbounds](outbounds.md) |
| `user` · System user | Match the operating system account that owns the process. | text or a list | [DNS](dns.md), [Routing](routing.md), [Outbounds](outbounds.md) |
| `user_agent` · User-Agent header | Client identification and version sent to the server in HTTP requests. | text | [Outbounds](outbounds.md), [Tunnels](tunnels.md) |
| `user_hint_is_mandatory` · Require a user hint | Accept Mieru clients only if they provide a hint for selecting the account. | on or off | [Inbounds](connections.md) |
| `user_id` · User IDs | Match the numeric user IDs of process owners. | number or list | [DNS](dns.md), [Routing](routing.md) |
| `userkey` · Snell user key | Unique secret for one client. Individual access requires this as well as the server’s shared key. | text | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `username` · Username | The account name used to sign in to the remote server. | text | [Inbounds](connections.md), [Outbounds](outbounds.md), [TLS and transports](tls.md), [Tunnels](tunnels.md) |
| `users` · Users | Accounts allowed to connect, or the list of user names to track in service statistics. | list | [Core settings](core.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [Tunnels](tunnels.md) |
| `utls` · uTLS profile | Configure how ClientHello is built from a profile. This affects the handshake options available. | group of settings | [TLS and transports](tls.md) |
| `uuid` · UUID | Client or node identifier. Use the value registered on the other peer. | text | [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md) |

## V

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `v2ray_api` · V2Ray API statistics | Share statistics for selected inbounds, outbounds and users with compatible clients. | group of settings | [Core settings](core.md) |
| `value` · Value | Enter the form field or cookie content without its name or the equals sign. | text | [Inbounds](connections.md), [Tunnels](tunnels.md) |
| `vendor_id` · USB vendor ID | Numeric manufacturer identifier used by USB/IP to find a device. | number | [Services](services.md) |
| `verify_client_certificate` · Verify client certificates | Choose whether a valid client certificate is required to connect to OpenVPN. | `require`, `optional`, `none` | [Tunnels](tunnels.md) |
| `verify_client_endpoint` · DERP verification endpoint | Tailscale endpoint tag used to verify clients before allowing DERP access. | text or a list | [Services](services.md) |
| `verify_client_url` · DERP verification URL | Trusted HTTP service that confirms a client may access DERP. | text, a group of settings or a list | [Services](services.md) |
| `version` · Version | Select a client or protocol version that both peers support. | version name or number | [Core settings](core.md), [Inbounds](connections.md), [Outbounds](outbounds.md), [Services](services.md), [Tunnels](tunnels.md) |
| `version_max` · Maximum VPN TLS version | Do not negotiate newer TLS versions on this VPN profile’s control channel. | `1.0`, `1.1`, `1.2`, `1.3` | [Tunnels](tunnels.md) |
| `version_min` · Minimum VPN TLS version | Reject TLS versions below this value when negotiating the control channel. | `1.0`, `1.1`, `1.2`, `1.3` | [Tunnels](tunnels.md) |

## W

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `wifi_bssid` · Wi-Fi access point | Match the access point’s MAC address to distinguish networks with the same name. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `wifi_ssid` · Wi-Fi network name | Match the connected network by SSID. Reading it may require system permissions. | text or a list | [DNS](dns.md), [Routing](routing.md) |
| `wildcard_sni` · Wildcard SNI | Choose whether all clients or only authenticated clients may select the destination using SNI. | `off`, `authed`, `all` | [Inbounds](connections.md) |
| `workers` · Packet workers | Number of parallel packet handlers. Too many increase CPU and memory use. | number | [Tunnels](tunnels.md) |
| `wrapper_path` · Device check program | Path to the trusted local program OpenConnect runs for device checks. | text | [Tunnels](tunnels.md) |
| `write_buffer_size` · Write buffer | Memory in MiB for outgoing mKCP data. A larger value can increase memory use across many connections. | MiB | [TLS and transports](tls.md) |
| `write_to_system` · Set system time | Allow the core to adjust the operating system clock from NTP. This requires system privileges. | on or off | [Core settings](core.md) |

## X

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `x_padding_bytes` · Padding size | A positive byte count or range is required. Start with 100-1000 unless the profile specifies another range. | byte count or range | [TLS and transports](tls.md) |
| `x_padding_header` · Padding header | Name of the header used for extra data. Check that the reverse proxy forwards it. | text | [TLS and transports](tls.md) |
| `x_padding_key` · Padding field name | Name of the parameter carrying padding, such as x_padding. Use the same name at both ends. | text | [TLS and transports](tls.md) |
| `x_padding_method` · Padding method | Choose how to build the padding string. Keep repeat-x unless the other end expects a different format. | `repeat-x` or `tokenish` | [TLS and transports](tls.md) |
| `x_padding_obfs_mode` · Custom padding | Choose how and where the extra data travels. Check that both ends support the selected format. | on or off | [TLS and transports](tls.md) |
| `x_padding_placement` · Padding location | Select where the extra data goes. Check the proxy's limits on headers and URL length. | `queryInHeader`, `cookie`, `header` or `query` | [TLS and transports](tls.md) |
| `xml_post_disabled` · Disable XML POST | Use the alternative login method for gateways that cannot handle XML requests. | on or off | [Tunnels](tunnels.md) |
| `xmux` · Connection reuse | Controls how XHTTP sessions share connections and when the client opens a new one. Leave this block empty for the defaults. | group of settings | [TLS and transports](tls.md) |

## Z

| Key and field name | What it changes | Value | Examples |
| --- | --- | --- | --- |
| `zero_rtt_handshake` · 0-RTT handshake | Allow early data before a resumed handshake completes. Early data can be replayed. | on or off | [Inbounds](connections.md), [Outbounds](outbounds.md) |
| `zone_token` · DNS zone token | Allow the provider API to look up the zone during certificate issuance. | text | [TLS and transports](tls.md) |
