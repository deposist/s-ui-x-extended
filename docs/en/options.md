# Core options by connection type

[All topics](../INSTRUCTIONS-EN.md) · [Core parameters A–Z](parameters.md) · [Panel settings](fields.md) · [Glossary](glossary.md)

Find the protocol or action you selected. Search the [alphabetical reference](parameters.md) for a key from its row. Some options appear only after you select a mode. S-UI fills others from the client record or TLS profile.

[Shared connection settings](#shared-connection-settings) · [Inbounds](#inbounds) · [Outbounds](#outbounds) · [Outbound providers](#outbound-providers) · [Endpoints](#endpoints) · [Services](#services) · [DNS servers](#dns-servers) · [DNS conditions](#dns-conditions) · [DNS actions](#dns-actions) · [Routing conditions](#routing-conditions) · [Routing actions](#routing-actions) · [Rule sets](#rule-sets) · [Transports](#transports) · [Certificate providers](#certificate-providers) · [DNS-01 challenge](#dns-01-challenge) · [Network namespaces](#network-namespaces) · [Protocol accounts](#protocol-accounts) · [Nested settings](#nested-settings) · [Configuration sections](#configuration-sections)

## Shared connection settings

[Listen](connections.md#when-to-change-socket-options) and [Dial](outbounds.md#choose-a-source-address) refer to the two groups below. When a type supports only some of these options, its row lists them individually.

| Group | Included fields |
| --- | --- |
| **Listen** — [where clients connect](connections.md#when-to-change-socket-options) | `listen`, `listen_port`, `detour`, `bind_interface`, `disable_tcp_keep_alive`, `netns`, `reuse_addr`, `routing_mark`, `tcp_fast_open`, `tcp_keep_alive`, `tcp_keep_alive_interval`, `tcp_multi_path`, `udp_fragment`, `udp_timeout` |
| **Dial** — [how to reach the next host](outbounds.md#choose-a-source-address) | `detour`, `domain_resolver`, `bind_address_no_port`, `bind_interface`, `connect_timeout`, `disable_tcp_keep_alive`, `fallback_delay`, `fallback_network_type`, `inet4_bind_address`, `inet6_bind_address`, `netns`, `network_strategy`, `network_type`, `protect_path`, `reuse_addr`, `routing_mark`, `tcp_fast_open`, `tcp_keep_alive`, `tcp_keep_alive_interval`, `tcp_multi_path`, `udp_fragment` |

## Inbounds

Start with the [listening address and port](connections.md#open-an-inbound). Set up users in [Clients](clients.md) and select the server TLS profile if needed. For TUN, [try one subnet first](tunnels.md#test-tun-on-one-subnet).

| Type or action | Options |
| --- | --- |
| `anytls` | [Listen](#shared-connection-settings), `tag`, `users`, `tls`, `padding_scheme` |
| `bond` | `tag`, `inbounds` |
| `call` | [Dial](#shared-connection-settings), `tag`, `password`, `cookies`, `credentials_path`, `email`, `join_link`, `max_buffered_amount`, `mode`, `platform`, `read_buffer` |
| `cloudflared` | `tag`, `control_dialer`, `datagram_version`, `edge_ip_version`, `grace_period`, `ha_connections`, `post_quantum`, `protocol`, `region`, `token`, `tunnel_dialer` |
| `direct` | [Listen](#shared-connection-settings), `tag`, `network`, `override_address`, `override_port` |
| `failover` | `tag`, `inbounds` |
| `http` | [Listen](#shared-connection-settings), `tag`, `users`, `tls`, `domain_resolver`, `set_system_proxy` |
| `hysteria` | [Listen](#shared-connection-settings), `tag`, `users`, `tls`, `connection_receive_window`, `disable_path_mtu_discovery`, `down`, `down_mbps`, `idle_timeout`, `initial_packet_size`, `keep_alive_period`, `max_concurrent_streams`, `obfs`, `stream_receive_window`, `up`, `up_mbps` |
| `hysteria2` | [Listen](#shared-connection-settings), `tag`, `users`, `tls`, `bbr_profile`, `brutal_debug`, `connection_receive_window`, `disable_path_mtu_discovery`, `down_mbps`, `idle_timeout`, `ignore_client_bandwidth`, `initial_packet_size`, `keep_alive_period`, `masquerade`, `max_concurrent_streams`, `obfs`, `realm`, `stream_receive_window`, `up_mbps` |
| `mieru` | [Listen](#shared-connection-settings), `tag`, `users`, `transport`, `listen_ports`, `mtu`, `traffic_pattern`, `user_hint_is_mandatory` |
| `mixed` | [Listen](#shared-connection-settings), `tag`, `users`, `tls`, `domain_resolver`, `set_system_proxy` |
| `mtproxy` | [Listen](#shared-connection-settings), `tag`, `users`, `allow_fallback_on_unknown_dc`, `auto_update`, `concurrency`, `domain_fronting_host`, `domain_fronting_port`, `domain_fronting_proxy_protocol`, `doppelganger_drs`, `doppelganger_each`, `doppelganger_per_raid`, `doppelganger_urls`, `handshake_timeout`, `idle_timeout`, `prefer_ip`, `throttle_check_interval`, `throttle_max_connections`, `tolerate_time_skewness` |
| `naive` | [Listen](#shared-connection-settings), `tag`, `users`, `network`, `tls`, `quic_congestion_control` |
| `redirect` | [Listen](#shared-connection-settings), `tag` |
| `shadowsocks` | [Listen](#shared-connection-settings), `tag`, `password`, `users`, `network`, `multiplex`, `destinations`, `managed`, `method` |
| `shadowtls 1/2/3` | [Listen](#shared-connection-settings), `tag`, `password`, `users`, `handshake`, `handshake_for_server_name`, `strict_mode`, `version`, `wildcard_sni` |
| `snell 5` | [Listen](#shared-connection-settings), `tag`, `users`, `obfs_mode`, `psk`, `version` |
| `snell 6` | [Listen](#shared-connection-settings), `tag`, `users`, `mode`, `psk`, `version` |
| `socks` | [Listen](#shared-connection-settings), `tag`, `users`, `domain_resolver` |
| `ssh` | [Listen](#shared-connection-settings), `tag`, `users`, `fallback`, `host_key`, `host_key_path`, `max_auth_tries`, `server_version` |
| `sudoku` | [Listen](#shared-connection-settings), `tag`, `aead_method`, `custom_table`, `custom_tables`, `disable_http_mask`, `enable_pure_downlink`, `fallback`, `handshake_timeout`, `http_mask_mode`, `key`, `padding_max`, `padding_min`, `path_root`, `table_type` |
| `tproxy` | [Listen](#shared-connection-settings), `tag`, `network`, `udp_filtering`, `udp_mapping`, `udp_nat_max` |
| `trojan` | [Listen](#shared-connection-settings), `tag`, `users`, `tls`, `transport`, `multiplex`, `fallback`, `fallback_for_alpn` |
| `trusttunnel` | [Listen](#shared-connection-settings), `tag`, `users`, `network`, `tls`, `congestion_controller`, `disable_path_mtu_discovery` |
| `tuic` | [Listen](#shared-connection-settings), `tag`, `users`, `tls`, `auth_timeout`, `congestion_control`, `connection_receive_window`, `disable_path_mtu_discovery`, `heartbeat`, `idle_timeout`, `initial_packet_size`, `keep_alive_period`, `max_concurrent_streams`, `stream_receive_window`, `zero_rtt_handshake` |
| `tun` | `tag`, `address`, `auto_redirect`, `auto_redirect_input_mark`, `auto_redirect_iproute2_fallback_rule_index`, `auto_redirect_nfqueue`, `auto_redirect_output_mark`, `auto_redirect_reset_mark`, `auto_route`, `dns_address`, `dns_mode`, `exclude_interface`, `exclude_mac_address`, `exclude_mptcp`, `exclude_package`, `exclude_uid`, `exclude_uid_range`, `include_android_user`, `include_interface`, `include_mac_address`, `include_package`, `include_uid`, `include_uid_range`, `interface_name`, `iproute2_rule_index`, `iproute2_table_index`, `loopback_address`, `mtu`, `netns`, `platform`, `route_address`, `route_address_set`, `route_exclude_address`, `route_exclude_address_set`, `stack`, `strict_route`, `udp_filtering`, `udp_mapping`, `udp_nat_max`, `udp_timeout` |
| `vless` | [Listen](#shared-connection-settings), `tag`, `users`, `tls`, `transport`, `multiplex`, `decryption` |
| `vmess` | [Listen](#shared-connection-settings), `tag`, `users`, `tls`, `transport`, `multiplex` |

## Outbounds

Enter the server's connection details. For a [group](outbounds.md#choose-a-group), select its members or providers and send a test request through the group.

| Type or action | Options |
| --- | --- |
| `anytls` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `password`, `tls`, `client_metadata`, `idle_session_check_interval`, `idle_session_timeout`, `min_idle_session` |
| `bandwidth-limiter` | `tag`, `users`, `connection_type`, `flow_keys`, `mode`, `route`, `speed`, `strategy` |
| `block` | `tag` |
| `bond` | `tag`, `outbounds` |
| `bridge` | `tag`, `bridge_name`, `interface`, `iproute2_rule_index`, `iproute2_table_index` |
| `call` | [Dial](#shared-connection-settings), `tag`, `cookies`, `credentials_path`, `join_link`, `max_buffered_amount`, `mode`, `platform`, `read_buffer` |
| `connection-limiter` | `tag`, `users`, `connection_type`, `count`, `route`, `strategy` |
| `direct` | [Dial](#shared-connection-settings), `tag` |
| `failover` | `tag`, `outbounds`, `delay`, `strategy` |
| `fallback` | `tag`, `outbounds`, `blacklist_timeout` |
| `http` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `username`, `password`, `tls`, `headers`, `path` |
| `hysteria` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `network`, `tls`, `auth`, `auth_str`, `connection_receive_window`, `disable_path_mtu_discovery`, `down`, `down_mbps`, `hop_interval`, `idle_timeout`, `initial_packet_size`, `keep_alive_period`, `max_concurrent_streams`, `obfs`, `server_ports`, `stream_receive_window`, `up`, `up_mbps` |
| `hysteria2` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `password`, `network`, `tls`, `bbr_profile`, `brutal_debug`, `connection_receive_window`, `disable_chrome_parrot`, `disable_path_mtu_discovery`, `down_mbps`, `hop_interval`, `hop_interval_max`, `idle_timeout`, `initial_packet_size`, `keep_alive_period`, `max_concurrent_streams`, `obfs`, `realm`, `server_ports`, `stream_receive_window`, `up_mbps` |
| `masque` | [Dial](#shared-connection-settings), `tag`, `name`, `address`, `tls`, `allowed_ips`, `congestion_controller`, `handshake_timeout`, `port`, `profile`, `reconnect_delay`, `system`, `udp_initial_packet_size`, `udp_keepalive_period`, `udp_timeout`, `use_http2`, `use_ipv6`, `use_l4_proxy` |
| `mieru` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `username`, `password`, `transport`, `handshake_mode`, `mtu`, `multiplexing`, `server_ports`, `traffic_pattern` |
| `naive` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `username`, `password`, `tls`, `extra_headers`, `insecure_concurrency`, `quic`, `quic_congestion_control`, `quic_session_receive_window`, `stream_receive_window`, `udp_over_tcp` |
| `parser` | [Dial](#shared-connection-settings), `tag`, `link` |
| `rate-limiter` | `tag`, `users`, `connection_type`, `count`, `interval`, `route`, `strategy` |
| `selector` | `tag`, `outbounds`, `providers`, `default`, `exclude`, `include`, `interrupt_exist_connections`, `use_all_providers` |
| `shadowsocks` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `password`, `network`, `multiplex`, `method`, `plugin`, `plugin_opts`, `udp_over_tcp` |
| `shadowtls 1/2/3` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `password`, `tls`, `version` |
| `snell 4` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `network`, `obfs_host`, `obfs_mode`, `psk`, `reuse`, `userkey`, `version` |
| `snell 6` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `network`, `mode`, `psk`, `reuse`, `userkey`, `version` |
| `socks 4/4a/5` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `username`, `password`, `network`, `udp_over_tcp`, `version` |
| `ssh` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `password`, `cipher`, `client_version`, `host_key`, `host_key_algorithms`, `kex_algorithm`, `mac`, `private_key`, `private_key_passphrase`, `private_key_path`, `user` |
| `sudoku` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `multiplex`, `aead_method`, `custom_table`, `custom_tables`, `enable_pure_downlink`, `http_mask`, `key`, `padding_max`, `padding_min`, `table_type` |
| `tor` | [Dial](#shared-connection-settings), `tag`, `data_directory`, `executable_path`, `extra_args`, `torrc` |
| `traffic-limiter` | `tag`, `users`, `mode`, `route`, `strategy`, `total` |
| `trojan` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `password`, `network`, `tls`, `transport`, `multiplex` |
| `trusttunnel` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `username`, `password`, `network`, `tls`, `multiplex`, `congestion_controller`, `disable_path_mtu_discovery`, `health_check`, `quic` |
| `tuic` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `password`, `uuid`, `network`, `tls`, `congestion_control`, `connection_receive_window`, `disable_path_mtu_discovery`, `heartbeat`, `idle_timeout`, `initial_packet_size`, `keep_alive_period`, `max_concurrent_streams`, `stream_receive_window`, `udp_over_stream`, `udp_relay_mode`, `zero_rtt_handshake` |
| `urltest` | `tag`, `outbounds`, `providers`, `exclude`, `idle_timeout`, `include`, `interrupt_exist_connections`, `interval`, `tolerance`, `url`, `use_all_providers` |
| `vless` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `uuid`, `network`, `tls`, `transport`, `multiplex`, `encryption`, `flow`, `packet_encoding` |
| `vmess` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `uuid`, `network`, `tls`, `transport`, `multiplex`, `alter_id`, `authenticated_length`, `global_padding`, `packet_encoding`, `security` |

## Outbound providers

A provider supplies a list. Choose its tag in a compatible outbound group, then choose the group's tag in a rule. [Set up a provider](outbounds.md#use-a-providers-subscription).

| Type or action | Options |
| --- | --- |
| `inline` | `tag`, `outbounds`, `health_check`, `override_dialer_options`, `remove_emojis` |
| `local` | `tag`, `health_check`, `override_dialer_options`, `path`, `remove_emojis` |
| `remote` | `tag`, `download_detour`, `exclude`, `headers`, `health_check`, `include`, `override_dialer_options`, `remove_emojis`, `update_interval`, `url`, `user_agent` |

## Endpoints

Choose the VPN type and check the address ranges at both ends. A [managed AmneziaWG server](tunnels.md#give-a-phone-an-amneziawg-profile) builds its peer list from devices.

| Type or action | Options |
| --- | --- |
| `openconnect` | [Dial](#shared-connection-settings), `tag`, `name`, `server`, `username`, `password`, `tls`, `allow_insecure_crypto`, `auth_group`, `base_mtu`, `compression_disabled`, `compression_mode`, `cookie`, `csd`, `dpd_interval`, `dtls_local_port`, `external_auth_disabled`, `flavor`, `form_entries`, `fortinet_host_check`, `hip`, `http_keepalive_disabled`, `ipv6_disabled`, `local_hostname`, `mobile`, `mtu`, `no_udp`, `password_authentication_disabled`, `pfs`, `queue_length`, `reconnect_timeout`, `reported_os`, `system`, `tcp_keep_alive_enabled`, `tncc`, `token`, `trojan_interval`, `udp_filtering`, `udp_mapping`, `udp_nat_max`, `udp_timeout`, `user_agent`, `version`, `xml_post_disabled` |
| `openvpn-client` | [Dial](#shared-connection-settings), `tag`, `name`, `server`, `server_port`, `address`, `username`, `password`, `network`, `tls`, `allow_compression`, `auth`, `auth_retry`, `block_ipv6`, `cipher`, `compression`, `compression_lzo`, `data_ciphers`, `data_ciphers_fallback`, `explicit_exit_notify`, `fragment`, `handshake_window`, `key_direction`, `mode`, `mss_fix`, `mss_fix_disabled`, `mss_fix_mode`, `mtu`, `peer_address`, `peer_address_ipv6`, `ping_interval`, `ping_restart`, `ping_restart_disabled`, `pull_filters`, `reconnect_delay`, `redirect_gateway`, `redirect_gateway_flags`, `redirect_private`, `remote_random`, `renegotiate_bytes`, `renegotiate_disabled`, `renegotiate_interval`, `renegotiate_packets`, `replay_window`, `replay_window_time`, `route_gateway`, `route_metric`, `route_no_pull`, `routes`, `servers`, `static_challenge`, `static_challenge_echo`, `static_key`, `static_key_path`, `system`, `tls_timeout`, `topology`, `udp_filtering`, `udp_mapping`, `udp_nat_max`, `udp_timeout` |
| `openvpn-server` | [Listen](#shared-connection-settings), `tag`, `name`, `address`, `users`, `network`, `tls`, `auth`, `cipher`, `data_ciphers`, `data_ciphers_fallback`, `duplicate_cn`, `handshake_window`, `key_direction`, `max_clients`, `mode`, `mss_fix`, `mss_fix_disabled`, `mss_fix_mode`, `mtu`, `peer_address`, `peer_address_ipv6`, `ping_interval`, `ping_restart`, `push`, `remote`, `remote_port`, `renegotiate_bytes`, `renegotiate_disabled`, `renegotiate_interval`, `renegotiate_packets`, `replay_window`, `replay_window_time`, `static_key`, `static_key_path`, `system`, `topology`, `udp_filtering`, `udp_mapping`, `udp_nat_max` |
| `tailscale` | [Dial](#shared-connection-settings), `tag`, `listen_port`, `accept_routes`, `advertise_exit_node`, `advertise_routes`, `advertise_tags`, `auth_key`, `control_url`, `ephemeral`, `exit_node`, `exit_node_allow_lan_access`, `hostname`, `relay_server_port`, `relay_server_static_endpoints`, `ssh_server`, `state_directory`, `system_interface`, `system_interface_mtu`, `system_interface_name`, `taildrop_directory`, `udp_timeout` |
| `vpn-client` | `tag`, `address`, `default_gateway`, `key`, `outbound` |
| `vpn-server` | `tag`, `address`, `users`, `connect_timeout`, `default_gateway`, `inbounds` |
| `warp` | [Dial](#shared-connection-settings), `tag`, `name`, `listen_port`, `address`, `amnezia`, `disable_pauses`, `persistent_keepalive_interval`, `port`, `preallocated_buffers_per_pool`, `profile`, `system`, `udp_timeout`, `workers` |
| `wireguard` | [Dial](#shared-connection-settings), `tag`, `name`, `listen_port`, `address`, `amnezia`, `disable_pauses`, `mtu`, `peers`, `preallocated_buffers_per_pool`, `private_key`, `system`, `udp_filtering`, `udp_mapping`, `udp_nat_max`, `udp_timeout`, `workers` |

## Services

Check which application needs the service before opening a port. For the management APIs, `api_type` selects the client or server role. [Core services](services.md) and [pairing two S-UI panels](nodes.md) use different settings.

| Type or action | Options |
| --- | --- |
| `api` | [Listen](#shared-connection-settings), `tag`, `tls`, `access_control_allow_origin`, `access_control_allow_private_network`, `dashboard`, `secret` |
| `derp` | [Listen](#shared-connection-settings), `tag`, `tls`, `config_path`, `home`, `mesh_psk`, `mesh_psk_file`, `mesh_with`, `stun`, `verify_client_endpoint`, `verify_client_url` |
| `hysteria-realm` | [Listen](#shared-connection-settings), `tag`, `users`, `tls`, `connection_receive_window`, `idle_timeout`, `keep_alive_period`, `max_concurrent_streams`, `stream_receive_window` |
| `manager` | `tag`, `database` |
| `manager-api server` | [Listen](#shared-connection-settings), `tag`, `tls`, `api_key`, `cors`, `manager`, `protocol_type` |
| `manager-api client` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `tls`, `api_key`, `protocol_type` |
| `node` | `tag`, `uuid`, `bandwidth_limiters`, `connection_limiters`, `inbounds`, `manager`, `rate_limiters`, `traffic_limiters` |
| `node-manager-api server` | [Listen](#shared-connection-settings), `tag`, `tls`, `api_key`, `keep_alive`, `keep_alive_timeout`, `manager` |
| `node-manager-api client` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `tls`, `api_key` |
| `oom-killer` | `tag`, `max_interval`, `memory_limit`, `min_interval`, `safety_margin` |
| `profiler` | [Listen](#shared-connection-settings), `tag` |
| `resolved` | [Listen](#shared-connection-settings), `tag` |
| `ssm-api` | [Listen](#shared-connection-settings), `tag`, `tls`, `cache_path`, `servers` |
| `usbip-client` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `devices` |
| `usbip-server default` | [Listen](#shared-connection-settings), `tag`, `devices`, `provider` |
| `usbip-server dynamic` | [Listen](#shared-connection-settings), `tag`, `provider` |

## DNS servers

Select the DNS type, give it a tag and decide which names it should resolve. [Choose a resolver](dns.md#choose-a-resolver).

| Type or action | Options |
| --- | --- |
| `dhcp` | [Dial](#shared-connection-settings), `tag`, `interface`, `neighbor_domain`, `prefer_go` |
| `fakeip` | `tag`, `inet4_range`, `inet6_range` |
| `fallback` | `tag`, `servers`, `strategy`, `timeout` |
| `h3` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `tls`, `headers`, `method`, `path` |
| `hosts` | `tag`, `path`, `predefined` |
| `https` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `tls`, `headers`, `method`, `path` |
| `local` | [Dial](#shared-connection-settings), `tag`, `neighbor_domain`, `prefer_go` |
| `mdns` | [Dial](#shared-connection-settings), `tag`, `interface`, `neighbor_domain`, `prefer_go` |
| `openconnect` | `tag`, `accept_default_resolvers`, `accept_search_domain`, `endpoint` |
| `openvpn` | `tag`, `accept_default_resolvers`, `accept_search_domain`, `endpoint` |
| `quic` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `tls` |
| `resolved` | `tag`, `accept_default_resolvers`, `service` |
| `sdns` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `stamp` |
| `tailscale` | `tag`, `accept_default_resolvers`, `accept_search_domain`, `endpoint` |
| `tcp` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port` |
| `tls` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port`, `tls` |
| `udp` | [Dial](#shared-connection-settings), `tag`, `server`, `server_port` |

## DNS conditions

Match a name, query type, source or an earlier response. [DNS query examples](dns.md#match-queries-and-choose-an-answer).

| Type or action | Options |
| --- | --- |
| `default` | `network`, `auth_user`, `clash_mode`, `default_interface_address`, `domain`, `domain_keyword`, `domain_regex`, `domain_suffix`, `inbound`, `interface_address`, `invert`, `ip_accept_any`, `ip_cidr`, `ip_is_private`, `ip_version`, `match_response`, `network_interface_address`, `network_is_constrained`, `network_is_expensive`, `network_type`, `package_name`, `package_name_regex`, `port`, `port_range`, `preferred_by`, `process_name`, `process_path`, `process_path_regex`, `protocol`, `query_client_subnet`, `query_dnssec`, `query_type`, `response_answer`, `response_extra`, `response_ns`, `response_rcode`, `rule_set`, `rule_set_ip_cidr_match_source`, `source_hostname`, `source_ip_cidr`, `source_ip_is_private`, `source_mac_address`, `source_port`, `source_port_range`, `user`, `user_id`, `wifi_bssid`, `wifi_ssid` |
| `logical` | `invert`, `mode`, `rules` |

## DNS actions

Choose what happens to a matching query. To inspect the answer first, [use evaluate and respond](dns.md#check-the-first-answer-before-using-it).

| Type or action | Options |
| --- | --- |
| `route` | `server`, `client_subnet`, `disable_cache`, `disable_optimistic_cache`, `race`, `remove_client_subnet`, `rewrite_ttl`, `speculative`, `timeout` |
| `evaluate` | `tag`, `server`, `client_subnet`, `disable_cache`, `disable_optimistic_cache`, `race`, `remove_client_subnet`, `rewrite_ttl`, `speculative`, `timeout` |
| `respond` | `race` |
| `route-options` | `client_subnet`, `disable_cache`, `disable_optimistic_cache`, `race`, `remove_client_subnet`, `rewrite_ttl`, `timeout` |
| `reject` | `method`, `no_drop`, `race` |
| `predefined` | `answer`, `extra`, `ns`, `race`, `rcode` |

## Routing conditions

Choose which traffic a rule should handle. [Match the right requests](routing.md#match-the-right-requests) explains how conditions combine.

| Type or action | Options |
| --- | --- |
| `default` | `network`, `auth_user`, `clash_mode`, `client`, `default_interface_address`, `domain`, `domain_keyword`, `domain_regex`, `domain_suffix`, `inbound`, `interface_address`, `invert`, `ip_cidr`, `ip_is_private`, `ip_version`, `network_interface_address`, `network_is_constrained`, `network_is_expensive`, `network_type`, `package_name`, `package_name_regex`, `port`, `port_range`, `preferred_by`, `process_name`, `process_path`, `process_path_regex`, `protocol`, `rule_set`, `rule_set_ip_cidr_match_source`, `source_hostname`, `source_ip_cidr`, `source_ip_is_private`, `source_mac_address`, `source_port`, `source_port_range`, `user`, `user_id`, `wifi_bssid`, `wifi_ssid` |
| `logical` | `invert`, `mode`, `rules` |

## Routing actions

Actions can end processing or supply information to later rules. [Choose an action](routing.md#choose-an-action).

| Type or action | Options |
| --- | --- |
| `route` | `fallback_delay`, `network_strategy`, `outbound`, `override_address`, `override_gateway`, `override_port`, `tls_fragment`, `tls_fragment_fallback_delay`, `tls_record_fragment`, `tls_spoof`, `tls_spoof_method`, `udp_connect`, `udp_disable_domain_unmapping`, `udp_timeout` |
| `route-options` | `fallback_delay`, `network_strategy`, `override_address`, `override_gateway`, `override_port`, `tls_fragment`, `tls_fragment_fallback_delay`, `tls_record_fragment`, `tls_spoof`, `tls_spoof_method`, `udp_connect`, `udp_disable_domain_unmapping`, `udp_timeout` |
| `bypass` | `fallback_delay`, `network_strategy`, `outbound`, `override_address`, `override_gateway`, `override_port`, `tls_fragment`, `tls_fragment_fallback_delay`, `tls_record_fragment`, `tls_spoof`, `tls_spoof_method`, `udp_connect`, `udp_disable_domain_unmapping`, `udp_timeout` |
| `reject` | `method`, `no_drop` |
| `hijack-dns` | No additional fields |
| `sniff` | `sniffer`, `timeout` |
| `resolve` | `server`, `client_subnet`, `disable_cache`, `disable_optimistic_cache`, `rewrite_ttl`, `strategy`, `timeout` |

## Rule sets

Enter the conditions directly, read a file on the server or download a list. [Add the rule set's tag to a rule](routing.md#add-a-rule-set).

| Type or action | Options |
| --- | --- |
| `inline` | `tag`, `rules` |
| `local` | `tag`, `format`, `path` |
| `remote` | `tag`, `format`, `http_client`, `initial_path`, `update_interval`, `url` |

## Transports

Use the same transport at both ends. TLS names belong to the TLS profile. This core accepts only the transport type for V2Ray QUIC. [XHTTP and mKCP settings](tls.md#xhttp-and-mkcp).

| Type or action | Options |
| --- | --- |
| `http` | `headers`, `host`, `idle_timeout`, `method`, `path`, `ping_timeout` |
| `ws` | `early_data_header_name`, `headers`, `max_early_data`, `path` |
| `quic` | No additional fields |
| `grpc` | `idle_timeout`, `permit_without_stream`, `ping_timeout`, `service_name` |
| `httpupgrade` | `headers`, `host`, `path` |
| `mkcp` | `congestion`, `downlink_capacity`, `header_type`, `mtu`, `read_buffer_size`, `seed`, `tti`, `uplink_capacity`, `write_buffer_size` |
| `xhttp` | `congestion_controller`, `download`, `headers`, `host`, `mode`, `no_grpc_header`, `no_sse_header`, `path`, `sc_max_buffered_posts`, `sc_max_each_post_bytes`, `sc_min_posts_interval_ms`, `sc_stream_up_server_secs`, `seq_key`, `seq_placement`, `server_max_header_bytes`, `session_id_length`, `session_id_table`, `session_key`, `session_placement`, `trusted_x_forwarded_for`, `uplink_chunk_size`, `uplink_data_key`, `uplink_data_placement`, `uplink_http_method`, `x_padding_bytes`, `x_padding_header`, `x_padding_key`, `x_padding_method`, `x_padding_obfs_mode`, `x_padding_placement`, `xmux` |
| `xhttp → xmux` | `c_max_reuse_times`, `h_keep_alive_period`, `h_max_request_times`, `h_max_reusable_secs`, `max_concurrency`, `max_connections` |
| `xhttp → download` | `server`, `server_port`, `tls`, `detour`, `congestion_controller`, `headers`, `host`, `no_grpc_header`, `no_sse_header`, `path`, `sc_max_buffered_posts`, `sc_max_each_post_bytes`, `sc_min_posts_interval_ms`, `sc_stream_up_server_secs`, `seq_key`, `seq_placement`, `server_max_header_bytes`, `session_key`, `session_placement`, `trusted_x_forwarded_for`, `uplink_chunk_size`, `uplink_data_key`, `uplink_data_placement`, `uplink_http_method`, `x_padding_bytes`, `x_padding_header`, `x_padding_key`, `x_padding_method`, `x_padding_obfs_mode`, `x_padding_placement`, `xmux` |

For a custom XHTTP `session_id_table`, also set `session_id_length`. The default uses UUIDs. For HTTP/3 choose `congestion_controller`. Older files may include `cwnd` and `domain_strategy`, which this transport ignores.

## Certificate providers

Select the provider in the server TLS profile after you set it up. [Certificate setup](tls.md).

| Type or action | Options |
| --- | --- |
| `acme` | `tag`, `account_key`, `alternative_http_port`, `alternative_tls_port`, `data_directory`, `default_server_name`, `disable_http_challenge`, `disable_tls_alpn_challenge`, `dns01_challenge`, `domain`, `email`, `external_account`, `http_client`, `key_type`, `profile`, `provider` |
| `cloudflare-origin-ca` | `tag`, `api_token`, `data_directory`, `domain`, `http_client`, `origin_ca_key`, `request_type`, `requested_validity` |
| `tailscale` | `tag`, `endpoint` |

## DNS-01 challenge

The core creates a temporary DNS record to verify control of the domain. Choose the operator and supply credentials for the relevant zone. [Certificate setup](tls.md).

| Type or action | Options |
| --- | --- |
| `alidns` | `access_key_id`, `access_key_secret`, `override_domain`, `propagation_delay`, `propagation_timeout`, `region_id`, `resolvers`, `security_token`, `ttl` |
| `cloudflare` | `api_token`, `override_domain`, `propagation_delay`, `propagation_timeout`, `resolvers`, `ttl`, `zone_token` |
| `acmedns` | `username`, `password`, `override_domain`, `propagation_delay`, `propagation_timeout`, `resolvers`, `server_url`, `subdomain`, `ttl` |

## Network namespaces

Use a network namespace when a process needs a separate set of interfaces and routing tables. [Check the namespace on the server first](core.md#network-namespaces).

| Type or action | Options |
| --- | --- |
| `default` | `tag`, `path` |
| `unshare` | `tag`, `pid_file` |

## Protocol accounts

S-UI fills most inbound users from [client records](clients.md). Some protocols, limiters and services have their own user lists. Each row describes one account.

| Protocol or service | Account fields |
| --- | --- |
| AnyTLS | `name`, `password` |
| Bandwidth limiter | `name`, `connection_type`, `mode`, `speed`, `strategy` |
| Connection limiter | `name`, `connection_type`, `count`, `strategy` |
| Hysteria2 | `name`, `password` |
| Hysteria Realm | `name`, `max_realms`, `token` |
| Hysteria | `name`, `auth`, `auth_str` |
| MTProxy | `name`, `secret` |
| Mieru | `name`, `password` |
| Rate limiter | `name`, `connection_type`, `count`, `interval`, `strategy` |
| SSH | `name`, `password`, `authorized_keys` |
| ShadowTLS | `name`, `password` |
| Shadowsocks | `name`, `password` |
| Snell | `name`, `userkey` |
| TUIC | `name`, `password`, `uuid` |
| Traffic limiter | `name`, `mode`, `strategy`, `total` |
| Trojan | `name`, `password` |
| TrustTunnel | `name`, `password` |
| Username and password | `username`, `password` |
| VLESS | `name`, `uuid`, `flow` |
| VMess | `name`, `uuid`, `alterId` |
| VPN | `address`, `key` |

## Nested settings

For a `tls` block, use server TLS on an inbound and client TLS on an outbound. Multiplexing settings also depend on direction.

| Section or part of a profile | Options |
| --- | --- |
| [Log](core.md) | `disabled`, `level`, `output`, `timestamp` |
| [Time synchronization](core.md) | [Dial](#shared-connection-settings), `server`, `server_port`, `enabled`, `interval`, `write_to_system` |
| [Cache file](core.md) | `cache_id`, `enabled`, `path`, `store_dns`, `store_fakeip`, `store_masque_config`, `store_subscriptions`, `store_warp_config` |
| [Experimental options](core.md) | `cache_file`, `clash_api`, `debug`, `unified_delay`, `v2ray_api` |
| [Clash API](core.md) | `access_control_allow_origin`, `access_control_allow_private_network`, `default_mode`, `external_controller`, `external_ui`, `external_ui_download_detour`, `external_ui_download_url`, `secret` |
| [V2Ray API](core.md) | `listen`, `stats` |
| [V2Ray counters](core.md) | `users`, `outbounds`, `enabled`, `inbounds` |
| [Latency check](core.md) | `enabled` |
| [Diagnostics](core.md) | `listen`, `gc_percent`, `max_stack`, `max_threads`, `memory_limit`, `panic_on_fault`, `trace_back` |
| [HTTP client](core.md) | [Dial](#shared-connection-settings), `tag`, `tls`, `connection_receive_window`, `disable_path_mtu_discovery`, `disable_version_fallback`, `engine`, `headers`, `idle_timeout`, `initial_packet_size`, `keep_alive_period`, `max_concurrent_streams`, `stream_receive_window`, `version` |
| [General DNS options](dns.md) | `cache_capacity`, `client_subnet`, `disable_cache`, `disable_expire`, `final`, `optimistic`, `reverse_mapping`, `rules`, `servers`, `strategy`, `timeout` |
| [Default routing options](routing.md) | `auto_detect_interface`, `default_domain_resolver`, `default_fallback_delay`, `default_fallback_network_type`, `default_http_client`, `default_interface`, `default_mark`, `default_network_strategy`, `default_network_type`, `dhcp_lease_files`, `final`, `find_neighbor`, `find_process`, `override_android_vpn`, `rule_set`, `rules` |
| [Domain resolver](dns.md) | `server`, `client_subnet`, `disable_cache`, `disable_optimistic_cache`, `rewrite_ttl`, `strategy`, `timeout` |
| [Server TLS](tls.md) | `alpn`, `certificate`, `certificate_path`, `certificate_provider`, `cipher_suites`, `client_authentication`, `client_certificate`, `client_certificate_path`, `client_certificate_public_key_sha256`, `curve_preferences`, `ech`, `enabled`, `handshake_timeout`, `insecure`, `kernel_rx`, `kernel_tx`, `key`, `key_path`, `max_version`, `min_version`, `reality`, `server_name` |
| [Client TLS](tls.md) | `alpn`, `certificate`, `certificate_path`, `certificate_public_key_sha256`, `cipher_suites`, `client_certificate`, `client_certificate_path`, `client_key`, `client_key_path`, `curve_preferences`, `disable_sni`, `ech`, `enabled`, `engine`, `fragment`, `fragment_fallback_delay`, `handshake_timeout`, `insecure`, `kernel_rx`, `kernel_tx`, `max_version`, `min_version`, `reality`, `record_fragment`, `server_name`, `spoof`, `spoof_method`, `utls` |
| [REALITY server](tls.md) | `enabled`, `handshake`, `max_time_difference`, `private_key`, `short_id` |
| [REALITY client](tls.md) | `enabled`, `public_key`, `short_id`, `support_x25519mlkem768` |
| [Handshake server](tls.md) | [Dial](#shared-connection-settings), `server`, `server_port` |
| [ECH server](tls.md) | `enabled`, `key`, `key_path` |
| [ECH client](tls.md) | `config`, `config_path`, `enabled`, `query_server_name` |
| [uTLS](tls.md) | `enabled`, `fingerprint` |
| [Inbound multiplexing](tls.md) | `brutal`, `enabled`, `padding` |
| [Outbound multiplexing](tls.md) | `brutal`, `enabled`, `max_connections`, `max_streams`, `min_streams`, `padding`, `protocol` |
| [Brutal](tls.md) | `down_mbps`, `enabled`, `up_mbps` |
| [ACME external account](tls.md) | `key_id`, `mac_key` |
| [WireGuard peer](tunnels.md) | `address`, `allowed_ips`, `persistent_keepalive_interval`, `port`, `pre_shared_key`, `public_key` |
| [AmneziaWG](tunnels.md) | `content_padding_addition`, `disable_cookies`, `h1`, `h2`, `h3`, `h4`, `header_protection_key`, `i1`, `i2`, `i3`, `i4`, `i5`, `jc`, `jmax`, `jmin`, `keepalive_timeout`, `max_handshake_attempts`, `random_trailers`, `reject_after_time`, `rekey_after_time`, `rekey_timeout`, `s1`, `s2`, `s3`, `s4` |
| [WARP with Amnezia](tunnels.md) | `content_padding_addition`, `disable_cookies`, `i1`, `i2`, `i3`, `i4`, `i5`, `jc`, `jmax`, `jmin`, `keepalive_timeout`, `max_handshake_attempts`, `random_trailers`, `reject_after_time`, `rekey_after_time`, `rekey_timeout` |
| [Provider health check](outbounds.md) | `enabled`, `interval`, `timeout`, `url` |
| [USB device selection](services.md) | `bus_id`, `product_id`, `serial`, `vendor_id` |
| [DERP mesh](services.md) | [Dial](#shared-connection-settings), `server`, `server_port`, `tls`, `host` |
| [Controller database](services.md) | `driver`, `dsn` |
| [Browser access to the manager](services.md) | `allowed_origins`, `exposed_headers`, `max_age` |
| [Cloudflare profile](tunnels.md) | `detour`, `auth_token`, `id`, `license_key`, `private_key`, `recreate` |
| [Bond member](outbounds.md) | `count`, `download_ratio`, `outbound`, `upload_ratio` |
| [Call cookie](connections.md) | `name`, `value` |
| [HTTP client reference](core.md) | [Dial](#shared-connection-settings), `tls`, `connection_receive_window`, `disable_path_mtu_discovery`, `disable_version_fallback`, `engine`, `headers`, `idle_timeout`, `initial_packet_size`, `keep_alive_period`, `max_concurrent_streams`, `stream_receive_window`, `version` |
| [TUN system proxy](tunnels.md) | `server`, `server_port`, `bypass_domain`, `enabled`, `match_domain` |
| [Conditions in a rule set](routing.md) | `type`, `network`, `default_interface_address`, `domain`, `domain_keyword`, `domain_regex`, `domain_suffix`, `invert`, `ip_cidr`, `mode`, `network_interface_address`, `network_is_constrained`, `network_is_expensive`, `network_type`, `package_name`, `package_name_regex`, `port`, `port_range`, `process_name`, `process_path`, `process_path_regex`, `query_type`, `rules`, `source_ip_cidr`, `source_port`, `source_port_range`, `wifi_bssid`, `wifi_ssid` |
| [Hysteria2 Realm listener](connections.md) | `http_client`, `ip_version`, `port_mapping`, `realm_id`, `server_url`, `stun_domain_resolver`, `stun_servers`, `token` |
| [Hysteria2 Realm connection](connections.md) | `http_client`, `ip_version`, `port_mapping`, `realm_id`, `server_url`, `stun_servers`, `token` |
| [Hysteria2 Realm port mapping](connections.md) | `enabled`, `lifetime`, `timeout` |
| [MASQUE TLS](outbounds.md) | `cipher_suites`, `curve_preferences`, `fragment`, `fragment_fallback_delay`, `insecure`, `kernel_rx`, `kernel_tx`, `record_fragment`, `server_name` |
| [Nested DNS condition](dns.md) | `type`, `network`, `auth_user`, `clash_mode`, `default_interface_address`, `domain`, `domain_keyword`, `domain_regex`, `domain_suffix`, `inbound`, `interface_address`, `invert`, `ip_accept_any`, `ip_cidr`, `ip_is_private`, `ip_version`, `match_response`, `mode`, `network_interface_address`, `network_is_constrained`, `network_is_expensive`, `network_type`, `package_name`, `package_name_regex`, `port`, `port_range`, `preferred_by`, `process_name`, `process_path`, `process_path_regex`, `protocol`, `query_client_subnet`, `query_dnssec`, `query_type`, `response_answer`, `response_extra`, `response_ns`, `response_rcode`, `rule_set`, `rule_set_ip_cidr_match_source`, `rules`, `source_hostname`, `source_ip_cidr`, `source_ip_is_private`, `source_mac_address`, `source_port`, `source_port_range`, `user`, `user_id`, `wifi_bssid`, `wifi_ssid` |
| [Nested routing condition](routing.md) | `type`, `network`, `auth_user`, `clash_mode`, `client`, `default_interface_address`, `domain`, `domain_keyword`, `domain_regex`, `domain_suffix`, `inbound`, `interface_address`, `invert`, `ip_cidr`, `ip_is_private`, `ip_version`, `mode`, `network_interface_address`, `network_is_constrained`, `network_is_expensive`, `network_type`, `package_name`, `package_name_regex`, `port`, `port_range`, `preferred_by`, `process_name`, `process_path`, `process_path_regex`, `protocol`, `rule_set`, `rule_set_ip_cidr_match_source`, `rules`, `source_hostname`, `source_ip_cidr`, `source_ip_is_private`, `source_mac_address`, `source_port`, `source_port_range`, `user`, `user_id`, `wifi_bssid`, `wifi_ssid` |
| [OpenConnect CSD check](tunnels.md) | `wrapper_path` |
| [OpenConnect sign-in form field](tunnels.md) | `name`, `form_id`, `promote`, `submission_key`, `value` |
| [OpenConnect Fortinet device check](tunnels.md) | `check_virtual_desktop`, `hostcheck` |
| [OpenConnect HIP device information](tunnels.md) | `wrapper_path` |
| [OpenConnect mobile device](tunnels.md) | `device_type`, `device_unique_id`, `platform_version` |
| [OpenConnect TLS](tunnels.md) | `certificate_authority`, `certificate_authority_path`, `client_certificate`, `client_certificate_path`, `client_key`, `client_key_password`, `client_key_path`, `insecure`, `mca_certificate`, `mca_certificate_path`, `mca_key`, `mca_key_password`, `mca_key_path`, `peer_fingerprint`, `server_name`, `system_trust_disabled` |
| [OpenConnect TNCC certificate](tunnels.md) | `certificate`, `certificate_path` |
| [OpenConnect TNCC check](tunnels.md) | `certificates`, `device_id`, `machine_identification_enabled`, `user_agent`, `wrapper_path` |
| [OpenConnect one-time code](tunnels.md) | `password`, `counter`, `device_id`, `mode`, `pin`, `secret`, `secret_path` |
| [OpenVPN client control channel](tunnels.md) | `type`, `direction`, `key`, `key_path` |
| [OpenVPN server control channel](tunnels.md) | `type`, `direction`, `force_cookie`, `key`, `key_path` |
| [OpenVPN server TLS](tunnels.md) | `certificate`, `certificate_path`, `certificate_profile`, `cipher`, `client_certificate`, `client_certificate_path`, `client_name`, `client_name_type`, `control_wrap`, `crl_path`, `groups`, `key`, `key_path`, `ns_certificate_type`, `peer_fingerprint`, `remote_certificate_eku`, `remote_certificate_ku`, `remote_certificate_tls`, `verify_client_certificate`, `version_max`, `version_min` |
| [OpenVPN client TLS](tunnels.md) | `certificate`, `certificate_path`, `certificate_profile`, `cipher`, `client_certificate`, `client_certificate_path`, `client_key`, `client_key_path`, `control_wrap`, `crl_path`, `groups`, `ns_certificate_type`, `peer_fingerprint`, `remote_certificate_eku`, `remote_certificate_ku`, `remote_certificate_tls`, `server_name`, `server_name_type`, `version_max`, `version_min` |
| [OpenVPN filters for server settings](tunnels.md) | `action`, `text` |
| [OpenVPN DNS server sent to clients](tunnels.md) | `transport`, `addresses`, `dnssec`, `priority`, `resolve_domains`, `sni` |
| [OpenVPN settings sent to clients](tunnels.md) | `block_outside_dns`, `dhcp_options`, `dns`, `dns_servers`, `ping_interval`, `ping_restart`, `redirect_gateway`, `redirect_gateway_flags`, `routes`, `search_domains` |
| [OpenVPN remote server](tunnels.md) | `server`, `server_port`, `network` |
| [SSH certificate authority](connections.md) | `private_key`, `private_key_passphrase`, `private_key_path` |
| [SSH fallback server](connections.md) | [Dial](#shared-connection-settings), `server`, `server_port`, `ca`, `client_version`, `host_key`, `host_key_algorithms`, `host_key_path`, `issue_ca` |
| [Server address](outbounds.md) | `server`, `server_port` |
| [ShadowTLS handshake](connections.md) | [Dial](#shared-connection-settings), `server`, `server_port` |
| [Shadowsocks destination](connections.md) | `name`, `server`, `server_port`, `password` |
| [Sudoku HTTP options](connections.md) | `tls`, `multiplex`, `enabled`, `host`, `mode`, `path_root` |
| [TrustTunnel multiplexing](tls.md) | `enabled`, `max_connections`, `max_streams`, `min_streams` |
| [TUN system settings](tunnels.md) | `http_proxy` |

### Inside individual fields

Expand the parent field first. For example, Tailscale's SSH permissions matter only if you enable its SSH server. [Tailscale options](tunnels.md#tailscale).

| Field and selected mode | Contents |
| --- | --- |
| [Trusted certificates](core.md#which-certificates-to-trust) · `certificate` | `certificate`, `certificate_directory_path`, `certificate_path`, `store` |
| Range bounds, for example in [AmneziaWG](tunnels.md#understand-the-amneziawg-profile) | `from`, `to` |
| [DNS cache](dns.md) · `optimistic` | `enabled`, `timeout` |
| [Tailscale SSH](tunnels.md) · `ssh_server` | `disable_forwarding`, `disable_pty`, `disable_sftp`, `enabled` |
| [Hysteria2 response](connections.md) · `masquerade → file` | `type`, `directory` |
| [Hysteria2 response](connections.md) · `masquerade → proxy` | `type`, `rewrite_host`, `url` |
| [Hysteria2 response](connections.md) · `masquerade → string` | `type`, `content`, `headers`, `status_code` |
| [Hysteria2](connections.md) · `obfs → salamander` | `type`, `password` |
| [Hysteria2](connections.md) · `obfs → gecko` | `type`, `password`, `max_packet_size`, `min_packet_size` |
| [UDP over TCP for Naive, Shadowsocks or SOCKS](outbounds.md) · `udp_over_tcp` | `enabled`, `version` |
| [Core API web client](services.md) · `dashboard` | `download_url`, `enabled`, `http_client`, `path`, `update_interval` |
| [DERP STUN](services.md) · `stun` | [Listen](#shared-connection-settings), `enabled` |
| [DERP client verification](services.md) · `verify_client_url` | [Dial](#shared-connection-settings), `tag`, `tls`, `connection_receive_window`, `disable_path_mtu_discovery`, `disable_version_fallback`, `engine`, `headers`, `idle_timeout`, `initial_packet_size`, `keep_alive_period`, `max_concurrent_streams`, `stream_receive_window`, `url`, `version` |

## Configuration sections

When the core reports an error, start with the section named at the beginning of the message.

| Top-level key | What it controls |
| --- | --- |
| `inbounds` | [How the server accepts connections](connections.md) |
| `outbounds` | [How the server connects to other hosts](outbounds.md) |
| `providers` | [Where outbound lists come from](outbounds.md) |
| `endpoints` | [How to connect tunnels and VPNs](tunnels.md) |
| `services` | [Which services the core runs](services.md) |
| `dns` | [How to resolve domain names](dns.md) |
| `route` | [How to select a route](routing.md) |
| `certificate_providers` | [Who issues certificates](tls.md) |
| `certificate` | [Which certificates the core trusts](core.md) |
| `ntp` | [Where to get the time](core.md) |
| `log` | [Where to write logs and how much detail to include](core.md) |
| `http_clients` | [HTTP clients for core requests](core.md) |
| `network_namespaces` | [How to separate process networks](core.md) |
| `experimental` | [Cache, additional APIs and diagnostics](core.md) |
