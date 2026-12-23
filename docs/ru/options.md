# Параметры по типу подключения

[Все разделы](../INSTRUCTIONS-RU.md) · [Что означает каждое поле](parameters.md) · [Настройки панели](fields.md) · [Словарь](glossary.md)

Выберите раздел и найдите тип, например `vless`. Вход и выход с таким именем решают разные задачи. У входа заполняют локальный порт и назначают клиентов. У выхода указывают адрес удалённого сервера и учётные данные для него.

В таблицах перечислены возможные поля, включая необязательные. Часть из них появляется только после выбора режима. Чтобы узнать смысл ключа, скопируйте его в поиск [алфавитного справочника](parameters.md). В S-UI часть параметров собирается из карточек клиентов, профилей TLS и других связанных записей.

[Входящие подключения](#входящие-подключения) · [Исходящие подключения](#исходящие-подключения) · [Провайдеры выходов](#провайдеры-выходов) · [Эндпоинты](#эндпоинты) · [Сервисы](#сервисы) · [Серверы DNS](#серверы-dns) · [Условия DNS](#условия-dns) · [Действия DNS](#действия-dns) · [Условия маршрутизации](#условия-маршрутизации) · [Действия маршрутизации](#действия-маршрутизации) · [Наборы правил](#наборы-правил) · [Транспорт](#транспорт) · [Поставщики сертификатов](#поставщики-сертификатов) · [Проверка DNS-01](#проверка-dns-01) · [Сетевые пространства имён](#сетевые-пространства-имён) · [Общие поля соединения](#общие-поля-соединения) · [Учётные записи протоколов](#учётные-записи-протоколов) · [Вложенные блоки](#вложенные-блоки) · [Разделы конфигурации](#разделы-конфигурации)

## Общие поля соединения

В строках ниже два часто повторяющихся списка обозначены ссылками «Приём» и «Соединение». Если тип поддерживает лишь часть полей, они перечислены отдельно.

| Группа | Какие поля входят |
| --- | --- |
| **Приём** — [где ждать клиентов](connections.md#когда-менять-сетевые-параметры) | `listen`, `listen_port`, `detour`, `bind_interface`, `disable_tcp_keep_alive`, `netns`, `reuse_addr`, `routing_mark`, `tcp_fast_open`, `tcp_keep_alive`, `tcp_keep_alive_interval`, `tcp_multi_path`, `udp_fragment`, `udp_timeout` |
| **Соединение** — [как связаться с узлом](outbounds.md#с-какого-адреса-подключается-сервер) | `detour`, `domain_resolver`, `bind_address_no_port`, `bind_interface`, `connect_timeout`, `disable_tcp_keep_alive`, `fallback_delay`, `fallback_network_type`, `inet4_bind_address`, `inet6_bind_address`, `netns`, `network_strategy`, `network_type`, `protect_path`, `reuse_addr`, `routing_mark`, `tcp_fast_open`, `tcp_keep_alive`, `tcp_keep_alive_interval`, `tcp_multi_path`, `udp_fragment` |

## Входящие подключения

С какого адреса и на каком порту сервер будет принимать подключения. У обычного входа проверьте ещё [данные клиентов](#учётные-записи-протоколов) и параметры TLS. Для TUN откройте [пример с одной подсетью](tunnels.md#как-проверить-tun-на-одной-подсети). [Примеры и проверка](connections.md).

| Выбранный тип или действие | Параметры |
| --- | --- |
| `anytls` | [Приём](#общие-поля-соединения), `tag`, `users`, `tls`, `padding_scheme` |
| `bond` | `tag`, `inbounds` |
| `call` | [Соединение](#общие-поля-соединения), `tag`, `password`, `cookies`, `credentials_path`, `email`, `join_link`, `max_buffered_amount`, `mode`, `platform`, `read_buffer` |
| `cloudflared` | `tag`, `control_dialer`, `datagram_version`, `edge_ip_version`, `grace_period`, `ha_connections`, `post_quantum`, `protocol`, `region`, `token`, `tunnel_dialer` |
| `direct` | [Приём](#общие-поля-соединения), `tag`, `network`, `override_address`, `override_port` |
| `failover` | `tag`, `inbounds` |
| `http` | [Приём](#общие-поля-соединения), `tag`, `users`, `tls`, `domain_resolver`, `set_system_proxy` |
| `hysteria` | [Приём](#общие-поля-соединения), `tag`, `users`, `tls`, `connection_receive_window`, `disable_path_mtu_discovery`, `down`, `down_mbps`, `idle_timeout`, `initial_packet_size`, `keep_alive_period`, `max_concurrent_streams`, `obfs`, `stream_receive_window`, `up`, `up_mbps` |
| `hysteria2` | [Приём](#общие-поля-соединения), `tag`, `users`, `tls`, `bbr_profile`, `brutal_debug`, `connection_receive_window`, `disable_path_mtu_discovery`, `down_mbps`, `idle_timeout`, `ignore_client_bandwidth`, `initial_packet_size`, `keep_alive_period`, `masquerade`, `max_concurrent_streams`, `obfs`, `realm`, `stream_receive_window`, `up_mbps` |
| `mieru` | [Приём](#общие-поля-соединения), `tag`, `users`, `transport`, `listen_ports`, `mtu`, `traffic_pattern`, `user_hint_is_mandatory` |
| `mixed` | [Приём](#общие-поля-соединения), `tag`, `users`, `tls`, `domain_resolver`, `set_system_proxy` |
| `mtproxy` | [Приём](#общие-поля-соединения), `tag`, `users`, `allow_fallback_on_unknown_dc`, `auto_update`, `concurrency`, `domain_fronting_host`, `domain_fronting_port`, `domain_fronting_proxy_protocol`, `doppelganger_drs`, `doppelganger_each`, `doppelganger_per_raid`, `doppelganger_urls`, `handshake_timeout`, `idle_timeout`, `prefer_ip`, `throttle_check_interval`, `throttle_max_connections`, `tolerate_time_skewness` |
| `naive` | [Приём](#общие-поля-соединения), `tag`, `users`, `network`, `tls`, `quic_congestion_control` |
| `redirect` | [Приём](#общие-поля-соединения), `tag` |
| `shadowsocks` | [Приём](#общие-поля-соединения), `tag`, `password`, `users`, `network`, `multiplex`, `destinations`, `managed`, `method` |
| `shadowtls 1/2/3` | [Приём](#общие-поля-соединения), `tag`, `password`, `users`, `handshake`, `handshake_for_server_name`, `strict_mode`, `version`, `wildcard_sni` |
| `snell 5` | [Приём](#общие-поля-соединения), `tag`, `users`, `obfs_mode`, `psk`, `version` |
| `snell 6` | [Приём](#общие-поля-соединения), `tag`, `users`, `mode`, `psk`, `version` |
| `socks` | [Приём](#общие-поля-соединения), `tag`, `users`, `domain_resolver` |
| `ssh` | [Приём](#общие-поля-соединения), `tag`, `users`, `fallback`, `host_key`, `host_key_path`, `max_auth_tries`, `server_version` |
| `sudoku` | [Приём](#общие-поля-соединения), `tag`, `aead_method`, `custom_table`, `custom_tables`, `disable_http_mask`, `enable_pure_downlink`, `fallback`, `handshake_timeout`, `http_mask_mode`, `key`, `padding_max`, `padding_min`, `path_root`, `table_type` |
| `tproxy` | [Приём](#общие-поля-соединения), `tag`, `network`, `udp_filtering`, `udp_mapping`, `udp_nat_max` |
| `trojan` | [Приём](#общие-поля-соединения), `tag`, `users`, `tls`, `transport`, `multiplex`, `fallback`, `fallback_for_alpn` |
| `trusttunnel` | [Приём](#общие-поля-соединения), `tag`, `users`, `network`, `tls`, `congestion_controller`, `disable_path_mtu_discovery` |
| `tuic` | [Приём](#общие-поля-соединения), `tag`, `users`, `tls`, `auth_timeout`, `congestion_control`, `connection_receive_window`, `disable_path_mtu_discovery`, `heartbeat`, `idle_timeout`, `initial_packet_size`, `keep_alive_period`, `max_concurrent_streams`, `stream_receive_window`, `zero_rtt_handshake` |
| `tun` | `tag`, `address`, `auto_redirect`, `auto_redirect_input_mark`, `auto_redirect_iproute2_fallback_rule_index`, `auto_redirect_nfqueue`, `auto_redirect_output_mark`, `auto_redirect_reset_mark`, `auto_route`, `dns_address`, `dns_mode`, `exclude_interface`, `exclude_mac_address`, `exclude_mptcp`, `exclude_package`, `exclude_uid`, `exclude_uid_range`, `include_android_user`, `include_interface`, `include_mac_address`, `include_package`, `include_uid`, `include_uid_range`, `interface_name`, `iproute2_rule_index`, `iproute2_table_index`, `loopback_address`, `mtu`, `netns`, `platform`, `route_address`, `route_address_set`, `route_exclude_address`, `route_exclude_address_set`, `stack`, `strict_route`, `udp_filtering`, `udp_mapping`, `udp_nat_max`, `udp_timeout` |
| `vless` | [Приём](#общие-поля-соединения), `tag`, `users`, `tls`, `transport`, `multiplex`, `decryption` |
| `vmess` | [Приём](#общие-поля-соединения), `tag`, `users`, `tls`, `transport`, `multiplex` |

## Исходящие подключения

Куда отправить принятое соединение. У обычного прокси проверьте сначала сервер, порт, учётные данные и TLS. Если это группа, начните с участников и способа выбора. [Примеры и проверка](outbounds.md).

| Выбранный тип или действие | Параметры |
| --- | --- |
| `anytls` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `password`, `tls`, `client_metadata`, `idle_session_check_interval`, `idle_session_timeout`, `min_idle_session` |
| `bandwidth-limiter` | `tag`, `users`, `connection_type`, `flow_keys`, `mode`, `route`, `speed`, `strategy` |
| `block` | `tag` |
| `bond` | `tag`, `outbounds` |
| `bridge` | `tag`, `bridge_name`, `interface`, `iproute2_rule_index`, `iproute2_table_index` |
| `call` | [Соединение](#общие-поля-соединения), `tag`, `cookies`, `credentials_path`, `join_link`, `max_buffered_amount`, `mode`, `platform`, `read_buffer` |
| `connection-limiter` | `tag`, `users`, `connection_type`, `count`, `route`, `strategy` |
| `direct` | [Соединение](#общие-поля-соединения), `tag` |
| `failover` | `tag`, `outbounds`, `delay`, `strategy` |
| `fallback` | `tag`, `outbounds`, `blacklist_timeout` |
| `http` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `username`, `password`, `tls`, `headers`, `path` |
| `hysteria` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `network`, `tls`, `auth`, `auth_str`, `connection_receive_window`, `disable_path_mtu_discovery`, `down`, `down_mbps`, `hop_interval`, `idle_timeout`, `initial_packet_size`, `keep_alive_period`, `max_concurrent_streams`, `obfs`, `server_ports`, `stream_receive_window`, `up`, `up_mbps` |
| `hysteria2` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `password`, `network`, `tls`, `bbr_profile`, `brutal_debug`, `connection_receive_window`, `disable_chrome_parrot`, `disable_path_mtu_discovery`, `down_mbps`, `hop_interval`, `hop_interval_max`, `idle_timeout`, `initial_packet_size`, `keep_alive_period`, `max_concurrent_streams`, `obfs`, `realm`, `server_ports`, `stream_receive_window`, `up_mbps` |
| `masque` | [Соединение](#общие-поля-соединения), `tag`, `name`, `address`, `tls`, `allowed_ips`, `congestion_controller`, `handshake_timeout`, `port`, `profile`, `reconnect_delay`, `system`, `udp_initial_packet_size`, `udp_keepalive_period`, `udp_timeout`, `use_http2`, `use_ipv6`, `use_l4_proxy` |
| `mieru` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `username`, `password`, `transport`, `handshake_mode`, `mtu`, `multiplexing`, `server_ports`, `traffic_pattern` |
| `naive` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `username`, `password`, `tls`, `extra_headers`, `insecure_concurrency`, `quic`, `quic_congestion_control`, `quic_session_receive_window`, `stream_receive_window`, `udp_over_tcp` |
| `parser` | [Соединение](#общие-поля-соединения), `tag`, `link` |
| `rate-limiter` | `tag`, `users`, `connection_type`, `count`, `interval`, `route`, `strategy` |
| `selector` | `tag`, `outbounds`, `providers`, `default`, `exclude`, `include`, `interrupt_exist_connections`, `use_all_providers` |
| `shadowsocks` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `password`, `network`, `multiplex`, `method`, `plugin`, `plugin_opts`, `udp_over_tcp` |
| `shadowtls 1/2/3` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `password`, `tls`, `version` |
| `snell 4` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `network`, `obfs_host`, `obfs_mode`, `psk`, `reuse`, `userkey`, `version` |
| `snell 6` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `network`, `mode`, `psk`, `reuse`, `userkey`, `version` |
| `socks 4/4a/5` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `username`, `password`, `network`, `udp_over_tcp`, `version` |
| `ssh` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `password`, `cipher`, `client_version`, `host_key`, `host_key_algorithms`, `kex_algorithm`, `mac`, `private_key`, `private_key_passphrase`, `private_key_path`, `user` |
| `sudoku` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `multiplex`, `aead_method`, `custom_table`, `custom_tables`, `enable_pure_downlink`, `http_mask`, `key`, `padding_max`, `padding_min`, `table_type` |
| `tor` | [Соединение](#общие-поля-соединения), `tag`, `data_directory`, `executable_path`, `extra_args`, `torrc` |
| `traffic-limiter` | `tag`, `users`, `mode`, `route`, `strategy`, `total` |
| `trojan` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `password`, `network`, `tls`, `transport`, `multiplex` |
| `trusttunnel` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `username`, `password`, `network`, `tls`, `multiplex`, `congestion_controller`, `disable_path_mtu_discovery`, `health_check`, `quic` |
| `tuic` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `password`, `uuid`, `network`, `tls`, `congestion_control`, `connection_receive_window`, `disable_path_mtu_discovery`, `heartbeat`, `idle_timeout`, `initial_packet_size`, `keep_alive_period`, `max_concurrent_streams`, `stream_receive_window`, `udp_over_stream`, `udp_relay_mode`, `zero_rtt_handshake` |
| `urltest` | `tag`, `outbounds`, `providers`, `exclude`, `idle_timeout`, `include`, `interrupt_exist_connections`, `interval`, `tolerance`, `url`, `use_all_providers` |
| `vless` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `uuid`, `network`, `tls`, `transport`, `multiplex`, `encryption`, `flow`, `packet_encoding` |
| `vmess` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `uuid`, `network`, `tls`, `transport`, `multiplex`, `alter_id`, `authenticated_length`, `global_padding`, `packet_encoding`, `security` |

## Провайдеры выходов

Для небольшого постоянного списка подходит `inline`. Если список ведёт другая программа на том же сервере, выберите `local`. Для списка по ссылке нужен `remote`. [Примеры и проверка](outbounds.md).

| Выбранный тип или действие | Параметры |
| --- | --- |
| `inline` | `tag`, `outbounds`, `health_check`, `override_dialer_options`, `remove_emojis` |
| `local` | `tag`, `health_check`, `override_dialer_options`, `path`, `remove_emojis` |
| `remote` | `tag`, `download_detour`, `exclude`, `headers`, `health_check`, `include`, `override_dialer_options`, `remove_emojis`, `update_interval`, `url`, `user_agent` |

## Эндпоинты

Сетевые интерфейсы и клиенты VPN. Чтобы выдать устройство AmneziaWG из панели, начните с [управляемого сервера](tunnels.md#как-выдать-телефону-профиль-amneziawg). [Примеры и проверка](tunnels.md).

| Выбранный тип или действие | Параметры |
| --- | --- |
| `openconnect` | [Соединение](#общие-поля-соединения), `tag`, `name`, `server`, `username`, `password`, `tls`, `allow_insecure_crypto`, `auth_group`, `base_mtu`, `compression_disabled`, `compression_mode`, `cookie`, `csd`, `dpd_interval`, `dtls_local_port`, `external_auth_disabled`, `flavor`, `form_entries`, `fortinet_host_check`, `hip`, `http_keepalive_disabled`, `ipv6_disabled`, `local_hostname`, `mobile`, `mtu`, `no_udp`, `password_authentication_disabled`, `pfs`, `queue_length`, `reconnect_timeout`, `reported_os`, `system`, `tcp_keep_alive_enabled`, `tncc`, `token`, `trojan_interval`, `udp_filtering`, `udp_mapping`, `udp_nat_max`, `udp_timeout`, `user_agent`, `version`, `xml_post_disabled` |
| `openvpn-client` | [Соединение](#общие-поля-соединения), `tag`, `name`, `server`, `server_port`, `address`, `username`, `password`, `network`, `tls`, `allow_compression`, `auth`, `auth_retry`, `block_ipv6`, `cipher`, `compression`, `compression_lzo`, `data_ciphers`, `data_ciphers_fallback`, `explicit_exit_notify`, `fragment`, `handshake_window`, `key_direction`, `mode`, `mss_fix`, `mss_fix_disabled`, `mss_fix_mode`, `mtu`, `peer_address`, `peer_address_ipv6`, `ping_interval`, `ping_restart`, `ping_restart_disabled`, `pull_filters`, `reconnect_delay`, `redirect_gateway`, `redirect_gateway_flags`, `redirect_private`, `remote_random`, `renegotiate_bytes`, `renegotiate_disabled`, `renegotiate_interval`, `renegotiate_packets`, `replay_window`, `replay_window_time`, `route_gateway`, `route_metric`, `route_no_pull`, `routes`, `servers`, `static_challenge`, `static_challenge_echo`, `static_key`, `static_key_path`, `system`, `tls_timeout`, `topology`, `udp_filtering`, `udp_mapping`, `udp_nat_max`, `udp_timeout` |
| `openvpn-server` | [Приём](#общие-поля-соединения), `tag`, `name`, `address`, `users`, `network`, `tls`, `auth`, `cipher`, `data_ciphers`, `data_ciphers_fallback`, `duplicate_cn`, `handshake_window`, `key_direction`, `max_clients`, `mode`, `mss_fix`, `mss_fix_disabled`, `mss_fix_mode`, `mtu`, `peer_address`, `peer_address_ipv6`, `ping_interval`, `ping_restart`, `push`, `remote`, `remote_port`, `renegotiate_bytes`, `renegotiate_disabled`, `renegotiate_interval`, `renegotiate_packets`, `replay_window`, `replay_window_time`, `static_key`, `static_key_path`, `system`, `topology`, `udp_filtering`, `udp_mapping`, `udp_nat_max` |
| `tailscale` | [Соединение](#общие-поля-соединения), `tag`, `listen_port`, `accept_routes`, `advertise_exit_node`, `advertise_routes`, `advertise_tags`, `auth_key`, `control_url`, `ephemeral`, `exit_node`, `exit_node_allow_lan_access`, `hostname`, `relay_server_port`, `relay_server_static_endpoints`, `ssh_server`, `state_directory`, `system_interface`, `system_interface_mtu`, `system_interface_name`, `taildrop_directory`, `udp_timeout` |
| `vpn-client` | `tag`, `address`, `default_gateway`, `key`, `outbound` |
| `vpn-server` | `tag`, `address`, `users`, `connect_timeout`, `default_gateway`, `inbounds` |
| `warp` | [Соединение](#общие-поля-соединения), `tag`, `name`, `listen_port`, `address`, `amnezia`, `disable_pauses`, `persistent_keepalive_interval`, `port`, `preallocated_buffers_per_pool`, `profile`, `system`, `udp_timeout`, `workers` |
| `wireguard` | [Соединение](#общие-поля-соединения), `tag`, `name`, `listen_port`, `address`, `amnezia`, `disable_pauses`, `mtu`, `peers`, `preallocated_buffers_per_pool`, `private_key`, `system`, `udp_filtering`, `udp_mapping`, `udp_nat_max`, `udp_timeout`, `workers` |

## Сервисы

Каждую службу включают отдельно. Для служб управления с двумя режимами поле `api_type` задаёт роль. В режиме `server` ядро принимает запросы, в режиме `client` само подключается к серверу. Даже если вы управляете несколькими панелями S-UI, сервисы `manager` или `node` для [привязки ноды](nodes.md) не требуются. [Примеры и проверка](services.md).

| Выбранный тип или действие | Параметры |
| --- | --- |
| `api` | [Приём](#общие-поля-соединения), `tag`, `tls`, `access_control_allow_origin`, `access_control_allow_private_network`, `dashboard`, `secret` |
| `derp` | [Приём](#общие-поля-соединения), `tag`, `tls`, `config_path`, `home`, `mesh_psk`, `mesh_psk_file`, `mesh_with`, `stun`, `verify_client_endpoint`, `verify_client_url` |
| `hysteria-realm` | [Приём](#общие-поля-соединения), `tag`, `users`, `tls`, `connection_receive_window`, `idle_timeout`, `keep_alive_period`, `max_concurrent_streams`, `stream_receive_window` |
| `manager` | `tag`, `database` |
| `manager-api server` | [Приём](#общие-поля-соединения), `tag`, `tls`, `api_key`, `cors`, `manager`, `protocol_type` |
| `manager-api client` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `tls`, `api_key`, `protocol_type` |
| `node` | `tag`, `uuid`, `bandwidth_limiters`, `connection_limiters`, `inbounds`, `manager`, `rate_limiters`, `traffic_limiters` |
| `node-manager-api server` | [Приём](#общие-поля-соединения), `tag`, `tls`, `api_key`, `keep_alive`, `keep_alive_timeout`, `manager` |
| `node-manager-api client` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `tls`, `api_key` |
| `oom-killer` | `tag`, `max_interval`, `memory_limit`, `min_interval`, `safety_margin` |
| `profiler` | [Приём](#общие-поля-соединения), `tag` |
| `resolved` | [Приём](#общие-поля-соединения), `tag` |
| `ssm-api` | [Приём](#общие-поля-соединения), `tag`, `tls`, `cache_path`, `servers` |
| `usbip-client` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `devices` |
| `usbip-server default` | [Приём](#общие-поля-соединения), `tag`, `devices`, `provider` |
| `usbip-server dynamic` | [Приём](#общие-поля-соединения), `tag`, `provider` |

## Серверы DNS

Сначала создайте сервер и дайте ему тег. Затем выберите этот тег в правиле DNS или как сервер для остальных запросов. [Примеры и проверка](dns.md).

| Выбранный тип или действие | Параметры |
| --- | --- |
| `dhcp` | [Соединение](#общие-поля-соединения), `tag`, `interface`, `neighbor_domain`, `prefer_go` |
| `fakeip` | `tag`, `inet4_range`, `inet6_range` |
| `fallback` | `tag`, `servers`, `strategy`, `timeout` |
| `h3` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `tls`, `headers`, `method`, `path` |
| `hosts` | `tag`, `path`, `predefined` |
| `https` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `tls`, `headers`, `method`, `path` |
| `local` | [Соединение](#общие-поля-соединения), `tag`, `neighbor_domain`, `prefer_go` |
| `mdns` | [Соединение](#общие-поля-соединения), `tag`, `interface`, `neighbor_domain`, `prefer_go` |
| `openconnect` | `tag`, `accept_default_resolvers`, `accept_search_domain`, `endpoint` |
| `openvpn` | `tag`, `accept_default_resolvers`, `accept_search_domain`, `endpoint` |
| `quic` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `tls` |
| `resolved` | `tag`, `accept_default_resolvers`, `service` |
| `sdns` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `stamp` |
| `tailscale` | `tag`, `accept_default_resolvers`, `accept_search_domain`, `endpoint` |
| `tcp` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port` |
| `tls` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port`, `tls` |
| `udp` | [Соединение](#общие-поля-соединения), `tag`, `server`, `server_port` |

## Условия DNS

Форма `default` проверяет условия одного правила. В `logical` соедините вложенные правила через `and` или `or`. Отдельно выберите действие. [Примеры и проверка](dns.md).

| Выбранный тип или действие | Параметры |
| --- | --- |
| `default` | `network`, `auth_user`, `clash_mode`, `default_interface_address`, `domain`, `domain_keyword`, `domain_regex`, `domain_suffix`, `inbound`, `interface_address`, `invert`, `ip_accept_any`, `ip_cidr`, `ip_is_private`, `ip_version`, `match_response`, `network_interface_address`, `network_is_constrained`, `network_is_expensive`, `network_type`, `package_name`, `package_name_regex`, `port`, `port_range`, `preferred_by`, `process_name`, `process_path`, `process_path_regex`, `protocol`, `query_client_subnet`, `query_dnssec`, `query_type`, `response_answer`, `response_extra`, `response_ns`, `response_rcode`, `rule_set`, `rule_set_ip_cidr_match_source`, `source_hostname`, `source_ip_cidr`, `source_ip_is_private`, `source_mac_address`, `source_port`, `source_port_range`, `user`, `user_id`, `wifi_bssid`, `wifi_ssid` |
| `logical` | `invert`, `mode`, `rules` |

## Действия DNS

Например, `route` передаёт запрос выбранному серверу. Для проверки промежуточного ответа посмотрите [пример с evaluate и respond](dns.md#сначала-проверить-ответ-первого-сервера). [Примеры и проверка](dns.md).

| Выбранный тип или действие | Параметры |
| --- | --- |
| `route` | `server`, `client_subnet`, `disable_cache`, `disable_optimistic_cache`, `race`, `remove_client_subnet`, `rewrite_ttl`, `speculative`, `timeout` |
| `evaluate` | `tag`, `server`, `client_subnet`, `disable_cache`, `disable_optimistic_cache`, `race`, `remove_client_subnet`, `rewrite_ttl`, `speculative`, `timeout` |
| `respond` | `race` |
| `route-options` | `client_subnet`, `disable_cache`, `disable_optimistic_cache`, `race`, `remove_client_subnet`, `rewrite_ttl`, `timeout` |
| `reject` | `method`, `no_drop`, `race` |
| `predefined` | `answer`, `extra`, `ns`, `race`, `rcode` |

## Условия маршрутизации

Эти условия относятся к соединениям. В `logical` можно потребовать, чтобы совпали все вложенные условия или хотя бы одно из них. [Примеры и проверка](routing.md).

| Выбранный тип или действие | Параметры |
| --- | --- |
| `default` | `network`, `auth_user`, `clash_mode`, `client`, `default_interface_address`, `domain`, `domain_keyword`, `domain_regex`, `domain_suffix`, `inbound`, `interface_address`, `invert`, `ip_cidr`, `ip_is_private`, `ip_version`, `network_interface_address`, `network_is_constrained`, `network_is_expensive`, `network_type`, `package_name`, `package_name_regex`, `port`, `port_range`, `preferred_by`, `process_name`, `process_path`, `process_path_regex`, `protocol`, `rule_set`, `rule_set_ip_cidr_match_source`, `source_hostname`, `source_ip_cidr`, `source_ip_is_private`, `source_mac_address`, `source_port`, `source_port_range`, `user`, `user_id`, `wifi_bssid`, `wifi_ssid` |
| `logical` | `invert`, `mode`, `rules` |

## Действия маршрутизации

Действие `route` направляет соединение на выход. Действие `sniff` даёт следующим правилам дополнительные сведения о соединении. [Примеры и проверка](routing.md).

| Выбранный тип или действие | Параметры |
| --- | --- |
| `route` | `fallback_delay`, `network_strategy`, `outbound`, `override_address`, `override_gateway`, `override_port`, `tls_fragment`, `tls_fragment_fallback_delay`, `tls_record_fragment`, `tls_spoof`, `tls_spoof_method`, `udp_connect`, `udp_disable_domain_unmapping`, `udp_timeout` |
| `route-options` | `fallback_delay`, `network_strategy`, `override_address`, `override_gateway`, `override_port`, `tls_fragment`, `tls_fragment_fallback_delay`, `tls_record_fragment`, `tls_spoof`, `tls_spoof_method`, `udp_connect`, `udp_disable_domain_unmapping`, `udp_timeout` |
| `bypass` | `fallback_delay`, `network_strategy`, `outbound`, `override_address`, `override_gateway`, `override_port`, `tls_fragment`, `tls_fragment_fallback_delay`, `tls_record_fragment`, `tls_spoof`, `tls_spoof_method`, `udp_connect`, `udp_disable_domain_unmapping`, `udp_timeout` |
| `reject` | `method`, `no_drop` |
| `hijack-dns` | Дополнительных полей нет |
| `sniff` | `sniffer`, `timeout` |
| `resolve` | `server`, `client_subnet`, `disable_cache`, `disable_optimistic_cache`, `rewrite_ttl`, `strategy`, `timeout` |

## Наборы правил

Укажите условия прямо в форме, выберите файл на сервере или загрузку по ссылке. В правиле понадобится тег набора. [Примеры и проверка](routing.md).

| Выбранный тип или действие | Параметры |
| --- | --- |
| `inline` | `tag`, `rules` |
| `local` | `tag`, `format`, `path` |
| `remote` | `tag`, `format`, `http_client`, `initial_path`, `update_interval`, `url` |

## Транспорт

Транспорт должен совпадать на обоих концах. В таблице указаны поля самого транспорта. Имя сервера TLS находится в отдельном блоке. Для V2Ray QUIC ядро этой версии принимает только тип. Параметры QUIC у TUIC и Hysteria настраиваются в самих протоколах. [Примеры и проверка](tls.md).

| Выбранный тип или действие | Параметры |
| --- | --- |
| `http` | `headers`, `host`, `idle_timeout`, `method`, `path`, `ping_timeout` |
| `ws` | `early_data_header_name`, `headers`, `max_early_data`, `path` |
| `quic` | Дополнительных полей нет |
| `grpc` | `idle_timeout`, `permit_without_stream`, `ping_timeout`, `service_name` |
| `httpupgrade` | `headers`, `host`, `path` |
| `mkcp` | `congestion`, `downlink_capacity`, `header_type`, `mtu`, `read_buffer_size`, `seed`, `tti`, `uplink_capacity`, `write_buffer_size` |
| `xhttp` | `congestion_controller`, `download`, `headers`, `host`, `mode`, `no_grpc_header`, `no_sse_header`, `path`, `sc_max_buffered_posts`, `sc_max_each_post_bytes`, `sc_min_posts_interval_ms`, `sc_stream_up_server_secs`, `seq_key`, `seq_placement`, `server_max_header_bytes`, `session_id_length`, `session_id_table`, `session_key`, `session_placement`, `trusted_x_forwarded_for`, `uplink_chunk_size`, `uplink_data_key`, `uplink_data_placement`, `uplink_http_method`, `x_padding_bytes`, `x_padding_header`, `x_padding_key`, `x_padding_method`, `x_padding_obfs_mode`, `x_padding_placement`, `xmux` |
| `xhttp → xmux` | `c_max_reuse_times`, `h_keep_alive_period`, `h_max_request_times`, `h_max_reusable_secs`, `max_concurrency`, `max_connections` |
| `xhttp → download` | `server`, `server_port`, `tls`, `detour`, `congestion_controller`, `headers`, `host`, `no_grpc_header`, `no_sse_header`, `path`, `sc_max_buffered_posts`, `sc_max_each_post_bytes`, `sc_min_posts_interval_ms`, `sc_stream_up_server_secs`, `seq_key`, `seq_placement`, `server_max_header_bytes`, `session_key`, `session_placement`, `trusted_x_forwarded_for`, `uplink_chunk_size`, `uplink_data_key`, `uplink_data_placement`, `uplink_http_method`, `x_padding_bytes`, `x_padding_header`, `x_padding_key`, `x_padding_method`, `x_padding_obfs_mode`, `x_padding_placement`, `xmux` |

Если поставщик профиля XHTTP задал `session_id_table`, заполните и `session_id_length`. Без этих настроек ядро использует UUID. Для HTTP/3 выберите `congestion_controller`. Устаревшие `cwnd` и `domain_strategy` могут встречаться в импорте, но этот транспорт их не использует.

## Поставщики сертификатов

Поставщик выпускает или получает сертификат. После настройки выберите его в серверном профиле TLS. [Примеры и проверка](tls.md).

| Выбранный тип или действие | Параметры |
| --- | --- |
| `acme` | `tag`, `account_key`, `alternative_http_port`, `alternative_tls_port`, `data_directory`, `default_server_name`, `disable_http_challenge`, `disable_tls_alpn_challenge`, `dns01_challenge`, `domain`, `email`, `external_account`, `http_client`, `key_type`, `profile`, `provider` |
| `cloudflare-origin-ca` | `tag`, `api_token`, `data_directory`, `domain`, `http_client`, `origin_ca_key`, `request_type`, `requested_validity` |
| `tailscale` | `tag`, `endpoint` |

## Проверка DNS-01

Ядро добавляет временную запись в DNS-зону для подтверждения права на домен. Выберите своего оператора и укажите данные доступа только к нужной зоне. [Примеры и проверка](tls.md).

| Выбранный тип или действие | Параметры |
| --- | --- |
| `alidns` | `access_key_id`, `access_key_secret`, `override_domain`, `propagation_delay`, `propagation_timeout`, `region_id`, `resolvers`, `security_token`, `ttl` |
| `cloudflare` | `api_token`, `override_domain`, `propagation_delay`, `propagation_timeout`, `resolvers`, `ttl`, `zone_token` |
| `acmedns` | `username`, `password`, `override_domain`, `propagation_delay`, `propagation_timeout`, `resolvers`, `server_url`, `subdomain`, `ttl` |

## Сетевые пространства имён

Используйте, если часть подключений должна видеть другую таблицу маршрутизации и интерфейсы. Прежде чем привязывать выход, проверьте наличие нужной сети в системе. [Примеры и проверка](core.md).

| Выбранный тип или действие | Параметры |
| --- | --- |
| `default` | `tag`, `path` |
| `unshare` | `tag`, `pid_file` |

## Учётные записи протоколов

На входе панель берёт данные из [карточек клиентов](clients.md). У некоторых протоколов, ограничителей и служб собственные списки пользователей. В таблице перечислены поля одной записи.

| Протокол или служба | Поля учётной записи |
| --- | --- |
| AnyTLS | `name`, `password` |
| Ограничение скорости | `name`, `connection_type`, `mode`, `speed`, `strategy` |
| Ограничение числа соединений | `name`, `connection_type`, `count`, `strategy` |
| Hysteria2 | `name`, `password` |
| Hysteria Realm | `name`, `max_realms`, `token` |
| Hysteria | `name`, `auth`, `auth_str` |
| MTProxy | `name`, `secret` |
| Mieru | `name`, `password` |
| Ограничение частоты | `name`, `connection_type`, `count`, `interval`, `strategy` |
| SSH | `name`, `password`, `authorized_keys` |
| ShadowTLS | `name`, `password` |
| Shadowsocks | `name`, `password` |
| Snell | `name`, `userkey` |
| TUIC | `name`, `password`, `uuid` |
| Ограничение объёма | `name`, `mode`, `strategy`, `total` |
| Trojan | `name`, `password` |
| TrustTunnel | `name`, `password` |
| Имя и пароль | `username`, `password` |
| VLESS | `name`, `uuid`, `flow` |
| VMess | `name`, `uuid`, `alterId` |
| VPN | `address`, `key` |

## Вложенные блоки

Если в таблице у протокола указано `tls`, выберите ниже «TLS сервера» для входа или «TLS клиента» для выхода. Для `multiplex` действует тот же принцип.

| Раздел или часть профиля | Параметры |
| --- | --- |
| [Журнал](core.md) | `disabled`, `level`, `output`, `timestamp` |
| [Синхронизация времени](core.md) | [Соединение](#общие-поля-соединения), `server`, `server_port`, `enabled`, `interval`, `write_to_system` |
| [Файл кэша](core.md) | `cache_id`, `enabled`, `path`, `store_dns`, `store_fakeip`, `store_masque_config`, `store_subscriptions`, `store_warp_config` |
| [Экспериментальные функции](core.md) | `cache_file`, `clash_api`, `debug`, `unified_delay`, `v2ray_api` |
| [Clash API](core.md) | `access_control_allow_origin`, `access_control_allow_private_network`, `default_mode`, `external_controller`, `external_ui`, `external_ui_download_detour`, `external_ui_download_url`, `secret` |
| [V2Ray API](core.md) | `listen`, `stats` |
| [Счётчики V2Ray](core.md) | `users`, `outbounds`, `enabled`, `inbounds` |
| [Измерение задержки](core.md) | `enabled` |
| [Диагностика](core.md) | `listen`, `gc_percent`, `max_stack`, `max_threads`, `memory_limit`, `panic_on_fault`, `trace_back` |
| [HTTP-клиент](core.md) | [Соединение](#общие-поля-соединения), `tag`, `tls`, `connection_receive_window`, `disable_path_mtu_discovery`, `disable_version_fallback`, `engine`, `headers`, `idle_timeout`, `initial_packet_size`, `keep_alive_period`, `max_concurrent_streams`, `stream_receive_window`, `version` |
| [Общие настройки DNS](dns.md) | `cache_capacity`, `client_subnet`, `disable_cache`, `disable_expire`, `final`, `optimistic`, `reverse_mapping`, `rules`, `servers`, `strategy`, `timeout` |
| [Общие настройки маршрутов](routing.md) | `auto_detect_interface`, `default_domain_resolver`, `default_fallback_delay`, `default_fallback_network_type`, `default_http_client`, `default_interface`, `default_mark`, `default_network_strategy`, `default_network_type`, `dhcp_lease_files`, `final`, `find_neighbor`, `find_process`, `override_android_vpn`, `rule_set`, `rules` |
| [Разрешение домена](dns.md) | `server`, `client_subnet`, `disable_cache`, `disable_optimistic_cache`, `rewrite_ttl`, `strategy`, `timeout` |
| [TLS сервера](tls.md) | `alpn`, `certificate`, `certificate_path`, `certificate_provider`, `cipher_suites`, `client_authentication`, `client_certificate`, `client_certificate_path`, `client_certificate_public_key_sha256`, `curve_preferences`, `ech`, `enabled`, `handshake_timeout`, `insecure`, `kernel_rx`, `kernel_tx`, `key`, `key_path`, `max_version`, `min_version`, `reality`, `server_name` |
| [TLS клиента](tls.md) | `alpn`, `certificate`, `certificate_path`, `certificate_public_key_sha256`, `cipher_suites`, `client_certificate`, `client_certificate_path`, `client_key`, `client_key_path`, `curve_preferences`, `disable_sni`, `ech`, `enabled`, `engine`, `fragment`, `fragment_fallback_delay`, `handshake_timeout`, `insecure`, `kernel_rx`, `kernel_tx`, `max_version`, `min_version`, `reality`, `record_fragment`, `server_name`, `spoof`, `spoof_method`, `utls` |
| [REALITY на сервере](tls.md) | `enabled`, `handshake`, `max_time_difference`, `private_key`, `short_id` |
| [REALITY на клиенте](tls.md) | `enabled`, `public_key`, `short_id`, `support_x25519mlkem768` |
| [Сервер рукопожатия](tls.md) | [Соединение](#общие-поля-соединения), `server`, `server_port` |
| [Сервер ECH](tls.md) | `enabled`, `key`, `key_path` |
| [Клиент ECH](tls.md) | `config`, `config_path`, `enabled`, `query_server_name` |
| [uTLS](tls.md) | `enabled`, `fingerprint` |
| [Мультиплексирование на входе](tls.md) | `brutal`, `enabled`, `padding` |
| [Мультиплексирование на выходе](tls.md) | `brutal`, `enabled`, `max_connections`, `max_streams`, `min_streams`, `padding`, `protocol` |
| [Brutal](tls.md) | `down_mbps`, `enabled`, `up_mbps` |
| [Внешняя учётная запись ACME](tls.md) | `key_id`, `mac_key` |
| [Пир WireGuard](tunnels.md) | `address`, `allowed_ips`, `persistent_keepalive_interval`, `port`, `pre_shared_key`, `public_key` |
| [AmneziaWG](tunnels.md) | `content_padding_addition`, `disable_cookies`, `h1`, `h2`, `h3`, `h4`, `header_protection_key`, `i1`, `i2`, `i3`, `i4`, `i5`, `jc`, `jmax`, `jmin`, `keepalive_timeout`, `max_handshake_attempts`, `random_trailers`, `reject_after_time`, `rekey_after_time`, `rekey_timeout`, `s1`, `s2`, `s3`, `s4` |
| [WARP с Amnezia](tunnels.md) | `content_padding_addition`, `disable_cookies`, `i1`, `i2`, `i3`, `i4`, `i5`, `jc`, `jmax`, `jmin`, `keepalive_timeout`, `max_handshake_attempts`, `random_trailers`, `reject_after_time`, `rekey_after_time`, `rekey_timeout` |
| [Проверка узлов провайдера](outbounds.md) | `enabled`, `interval`, `timeout`, `url` |
| [Выбор USB-устройства](services.md) | `bus_id`, `product_id`, `serial`, `vendor_id` |
| [Связи DERP](services.md) | [Соединение](#общие-поля-соединения), `server`, `server_port`, `tls`, `host` |
| [База контроллера](services.md) | `driver`, `dsn` |
| [Доступ из браузера к менеджеру](services.md) | `allowed_origins`, `exposed_headers`, `max_age` |
| [Профиль Cloudflare](tunnels.md) | `detour`, `auth_token`, `id`, `license_key`, `private_key`, `recreate` |
| [Участник Bond](outbounds.md) | `count`, `download_ratio`, `outbound`, `upload_ratio` |
| [Cookie для Call](connections.md) | `name`, `value` |
| [Ссылка на HTTP-клиент](core.md) | [Соединение](#общие-поля-соединения), `tls`, `connection_receive_window`, `disable_path_mtu_discovery`, `disable_version_fallback`, `engine`, `headers`, `idle_timeout`, `initial_packet_size`, `keep_alive_period`, `max_concurrent_streams`, `stream_receive_window`, `version` |
| [Прокси системы для TUN](tunnels.md) | `server`, `server_port`, `bypass_domain`, `enabled`, `match_domain` |
| [Условия внутри набора правил](routing.md) | `type`, `network`, `default_interface_address`, `domain`, `domain_keyword`, `domain_regex`, `domain_suffix`, `invert`, `ip_cidr`, `mode`, `network_interface_address`, `network_is_constrained`, `network_is_expensive`, `network_type`, `package_name`, `package_name_regex`, `port`, `port_range`, `process_name`, `process_path`, `process_path_regex`, `query_type`, `rules`, `source_ip_cidr`, `source_port`, `source_port_range`, `wifi_bssid`, `wifi_ssid` |
| [Hysteria2, вход через Realm](connections.md) | `http_client`, `ip_version`, `port_mapping`, `realm_id`, `server_url`, `stun_domain_resolver`, `stun_servers`, `token` |
| [Hysteria2, подключение к Realm](connections.md) | `http_client`, `ip_version`, `port_mapping`, `realm_id`, `server_url`, `stun_servers`, `token` |
| [Hysteria2, перенаправление порта Realm](connections.md) | `enabled`, `lifetime`, `timeout` |
| [MASQUE, защита TLS](outbounds.md) | `cipher_suites`, `curve_preferences`, `fragment`, `fragment_fallback_delay`, `insecure`, `kernel_rx`, `kernel_tx`, `record_fragment`, `server_name` |
| [Вложенное условие DNS](dns.md) | `type`, `network`, `auth_user`, `clash_mode`, `default_interface_address`, `domain`, `domain_keyword`, `domain_regex`, `domain_suffix`, `inbound`, `interface_address`, `invert`, `ip_accept_any`, `ip_cidr`, `ip_is_private`, `ip_version`, `match_response`, `mode`, `network_interface_address`, `network_is_constrained`, `network_is_expensive`, `network_type`, `package_name`, `package_name_regex`, `port`, `port_range`, `preferred_by`, `process_name`, `process_path`, `process_path_regex`, `protocol`, `query_client_subnet`, `query_dnssec`, `query_type`, `response_answer`, `response_extra`, `response_ns`, `response_rcode`, `rule_set`, `rule_set_ip_cidr_match_source`, `rules`, `source_hostname`, `source_ip_cidr`, `source_ip_is_private`, `source_mac_address`, `source_port`, `source_port_range`, `user`, `user_id`, `wifi_bssid`, `wifi_ssid` |
| [Вложенное условие маршрута](routing.md) | `type`, `network`, `auth_user`, `clash_mode`, `client`, `default_interface_address`, `domain`, `domain_keyword`, `domain_regex`, `domain_suffix`, `inbound`, `interface_address`, `invert`, `ip_cidr`, `ip_is_private`, `ip_version`, `mode`, `network_interface_address`, `network_is_constrained`, `network_is_expensive`, `network_type`, `package_name`, `package_name_regex`, `port`, `port_range`, `preferred_by`, `process_name`, `process_path`, `process_path_regex`, `protocol`, `rule_set`, `rule_set_ip_cidr_match_source`, `rules`, `source_hostname`, `source_ip_cidr`, `source_ip_is_private`, `source_mac_address`, `source_port`, `source_port_range`, `user`, `user_id`, `wifi_bssid`, `wifi_ssid` |
| [OpenConnect, проверка CSD](tunnels.md) | `wrapper_path` |
| [OpenConnect, поле формы входа](tunnels.md) | `name`, `form_id`, `promote`, `submission_key`, `value` |
| [OpenConnect, проверка устройства Fortinet](tunnels.md) | `check_virtual_desktop`, `hostcheck` |
| [OpenConnect, сведения об устройстве HIP](tunnels.md) | `wrapper_path` |
| [OpenConnect, мобильное устройство](tunnels.md) | `device_type`, `device_unique_id`, `platform_version` |
| [OpenConnect, защита TLS](tunnels.md) | `certificate_authority`, `certificate_authority_path`, `client_certificate`, `client_certificate_path`, `client_key`, `client_key_password`, `client_key_path`, `insecure`, `mca_certificate`, `mca_certificate_path`, `mca_key`, `mca_key_password`, `mca_key_path`, `peer_fingerprint`, `server_name`, `system_trust_disabled` |
| [OpenConnect, сертификат TNCC](tunnels.md) | `certificate`, `certificate_path` |
| [OpenConnect, проверка TNCC](tunnels.md) | `certificates`, `device_id`, `machine_identification_enabled`, `user_agent`, `wrapper_path` |
| [OpenConnect, одноразовый код](tunnels.md) | `password`, `counter`, `device_id`, `mode`, `pin`, `secret`, `secret_path` |
| [OpenVPN, защита канала управления у клиента](tunnels.md) | `type`, `direction`, `key`, `key_path` |
| [OpenVPN, защита канала управления у сервера](tunnels.md) | `type`, `direction`, `force_cookie`, `key`, `key_path` |
| [OpenVPN, TLS на сервере](tunnels.md) | `certificate`, `certificate_path`, `certificate_profile`, `cipher`, `client_certificate`, `client_certificate_path`, `client_name`, `client_name_type`, `control_wrap`, `crl_path`, `groups`, `key`, `key_path`, `ns_certificate_type`, `peer_fingerprint`, `remote_certificate_eku`, `remote_certificate_ku`, `remote_certificate_tls`, `verify_client_certificate`, `version_max`, `version_min` |
| [OpenVPN, TLS на клиенте](tunnels.md) | `certificate`, `certificate_path`, `certificate_profile`, `cipher`, `client_certificate`, `client_certificate_path`, `client_key`, `client_key_path`, `control_wrap`, `crl_path`, `groups`, `ns_certificate_type`, `peer_fingerprint`, `remote_certificate_eku`, `remote_certificate_ku`, `remote_certificate_tls`, `server_name`, `server_name_type`, `version_max`, `version_min` |
| [OpenVPN, отбор полученных параметров](tunnels.md) | `action`, `text` |
| [OpenVPN, передаваемый DNS-сервер](tunnels.md) | `transport`, `addresses`, `dnssec`, `priority`, `resolve_domains`, `sni` |
| [OpenVPN, настройки для клиентов](tunnels.md) | `block_outside_dns`, `dhcp_options`, `dns`, `dns_servers`, `ping_interval`, `ping_restart`, `redirect_gateway`, `redirect_gateway_flags`, `routes`, `search_domains` |
| [OpenVPN, удалённый узел](tunnels.md) | `server`, `server_port`, `network` |
| [SSH, удостоверяющий центр](connections.md) | `private_key`, `private_key_passphrase`, `private_key_path` |
| [SSH, запасной сервер](connections.md) | [Соединение](#общие-поля-соединения), `server`, `server_port`, `ca`, `client_version`, `host_key`, `host_key_algorithms`, `host_key_path`, `issue_ca` |
| [Адрес сервера](outbounds.md) | `server`, `server_port` |
| [ShadowTLS, рукопожатие](connections.md) | [Соединение](#общие-поля-соединения), `server`, `server_port` |
| [Shadowsocks, назначение](connections.md) | `name`, `server`, `server_port`, `password` |
| [Sudoku, параметры HTTP](connections.md) | `tls`, `multiplex`, `enabled`, `host`, `mode`, `path_root` |
| [TrustTunnel, объединение потоков](tls.md) | `enabled`, `max_connections`, `max_streams`, `min_streams` |
| [TUN, настройки системы](tunnels.md) | `http_proxy` |

### Внутри отдельных полей

Например, если Tailscale нужен только для сети и вход по SSH не требуется, оставьте `ssh_server` выключенным. Если служба уже включена и разрешает вход, отдельно проверьте права на терминал, пересылку соединений и работу с файлами.

| Поле и выбранный режим | Содержимое |
| --- | --- |
| [Доверенные сертификаты](core.md#каким-сертификатам-доверяет-ядро) · `certificate` | `certificate`, `certificate_directory_path`, `certificate_path`, `store` |
| Границы диапазона, например для [AmneziaWG](tunnels.md#что-означают-параметры-amneziawg) | `from`, `to` |
| [Кэш DNS](dns.md) · `optimistic` | `enabled`, `timeout` |
| [SSH в Tailscale](tunnels.md) · `ssh_server` | `disable_forwarding`, `disable_pty`, `disable_sftp`, `enabled` |
| [Ответ Hysteria2](connections.md) · `masquerade → file` | `type`, `directory` |
| [Ответ Hysteria2](connections.md) · `masquerade → proxy` | `type`, `rewrite_host`, `url` |
| [Ответ Hysteria2](connections.md) · `masquerade → string` | `type`, `content`, `headers`, `status_code` |
| [Hysteria2](connections.md) · `obfs → salamander` | `type`, `password` |
| [Hysteria2](connections.md) · `obfs → gecko` | `type`, `password`, `max_packet_size`, `min_packet_size` |
| [UDP через TCP для Naive, Shadowsocks или SOCKS](outbounds.md) · `udp_over_tcp` | `enabled`, `version` |
| [Веб-клиент API ядра](services.md) · `dashboard` | `download_url`, `enabled`, `http_client`, `path`, `update_interval` |
| [STUN для DERP](services.md) · `stun` | [Приём](#общие-поля-соединения), `enabled` |
| [Проверка клиентов DERP](services.md) · `verify_client_url` | [Соединение](#общие-поля-соединения), `tag`, `tls`, `connection_receive_window`, `disable_path_mtu_discovery`, `disable_version_fallback`, `engine`, `headers`, `idle_timeout`, `initial_packet_size`, `keep_alive_period`, `max_concurrent_streams`, `stream_receive_window`, `url`, `version` |

## Разделы конфигурации

В полном файле конфигурации значения распределены по разделам. Если ошибка указывает на один из них, начните с соответствующей главы.

| Поле верхнего уровня | Что определяет |
| --- | --- |
| `inbounds` | [Как сервер принимает подключения](connections.md) |
| `outbounds` | [Как сервер выходит в сеть](outbounds.md) |
| `providers` | [Откуда берутся списки выходов](outbounds.md) |
| `endpoints` | [Как подключены туннели и VPN](tunnels.md) |
| `services` | [Какие службы работают в ядре](services.md) |
| `dns` | [Как разрешаются домены](dns.md) |
| `route` | [Как выбирается маршрут](routing.md) |
| `certificate_providers` | [Кто выпускает сертификаты](tls.md) |
| `certificate` | [Каким сертификатам доверяет ядро](core.md) |
| `ntp` | [Откуда брать точное время](core.md) |
| `log` | [Куда писать сообщения и насколько подробно](core.md) |
| `http_clients` | [Профили для HTTP-запросов ядра](core.md) |
| `network_namespaces` | [Как разделены сети процессов](core.md) |
| `experimental` | [Как работают кэш, вспомогательные API и диагностика](core.md) |
