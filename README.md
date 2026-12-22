## S-UI-X Extended

[English](README.md) | [Русский](README-RU.md)

<p align="center">
  <img width="492" height="450" alt="S-UI-X Extended logo" src="https://raw.githubusercontent.com/deposist/s-ui-x-extended/refs/heads/main/docs/592996937-cfc9da97-f8ea-4c68-961c-2bf164932272.png" />
</p>
<p align="center">
  <a href="https://github.com/deposist/s-ui-x-extended/releases/latest">
    <img src="https://img.shields.io/github/v/release/deposist/s-ui-x-extended?style=for-the-badge&label=release" alt="Release">
  </a>
  <a href="https://github.com/deposist/s-ui-x-extended/releases">
    <img src="https://img.shields.io/github/downloads/deposist/s-ui-x-extended/total?style=for-the-badge&label=downloads" alt="Total downloads">
  </a>
  <a href="https://github.com/deposist/s-ui-x-extended/blob/main/LICENSE">
    <img src="https://img.shields.io/github/license/deposist/s-ui-x-extended?style=for-the-badge" alt="License">
  </a>
  <a href="https://github.com/deposist/s-ui-x-extended/stargazers">
    <img src="https://img.shields.io/github/stars/deposist/s-ui-x-extended?style=for-the-badge" alt="Stars">
  </a>
</p>

<p align="center">
  <img width="1024" alt="S-UI-X Extended panel screenshots" src="https://github.com/deposist/s-ui-x-extended/blob/main/docs/screen1.png" />
</p>

<p align="center">
  <img width="1024" alt="Support S-UI-X Extended development" src="docs/support-s-ui-x.png" />
</p>

## Support S-UI-X Extended

S-UI-X Extended is open source. Donations pay for development, security work, testing, and release preparation.

- WEB: [https://web.tribute.tg/d/LRJ](https://web.tribute.tg/d/LRJ)
- Telegram: [https://t.me/tribute/app?startapp=dLRJ](https://t.me/tribute/app?startapp=dLRJ)

| Network | Address |
| ------- | ------- |
| TON | `UQB5-DZ3q5vjXGf3_tVUeOHPNuXMLh8lfY0MPW3uGzjdOzke` |
| ETH | `0x0e67e1b4363a163c36943Ef4F9227c3126bB952B` |
| SOL | `BtFm5E1BrUjpoaDNwv3emc2qbyvqkn6ECnDzwhgRn7Df` |
| TRX | `TFqEbp1Z82ZQebzDdsW1MbytMvVsHJGpPd` |
| BTC | `bc1qn86mfmsnackfwvjd4czjaalv75sh830fws7xc9` |

S-UI-X Extended is a web panel built on the project's own [`sing-box-extended`](https://github.com/deposist/sing-box-extended) fork. The core is based on [`shtorm-7/sing-box-extended`](https://github.com/shtorm-7/sing-box-extended) and `SagerNet/sing-box`.

This repository is based on `alireza0/s-ui` from `v1.4.1`. It keeps parity with upstream s-ui-x `v1.5.10-beta7` and runs on the `sing-box-extended` core.

You can use the published install scripts, or fork the repository and build it yourself.

> Disclaimer: this project is intended only for personal learning and knowledge sharing. Do not use it for illegal purposes.

## Releases

Configuration and usage guides:

- English guide: [`docs/INSTRUCTIONS-EN.md`](docs/INSTRUCTIONS-EN.md)
- Russian guide: [`docs/INSTRUCTIONS-RU.md`](docs/INSTRUCTIONS-RU.md)

Release history and upgrade notes:

- English changelog: [`CHANGELOG-EN.md`](CHANGELOG-EN.md)
- Russian changelog: [`CHANGELOG-RU.md`](CHANGELOG-RU.md)
- Simplified Chinese changelog: [`CHANGELOG-ZH.md`](CHANGELOG-ZH.md)
- Latest stable notes: [`docs/releases/v1.1.1.md`](docs/releases/v1.1.1.md)
- Latest beta notes: [`docs/releases/v1.1.2-beta13.md`](docs/releases/v1.1.2-beta13.md)
- Upstream parity reference: [`docs/releases/v1.5.10-beta7.md`](docs/releases/v1.5.10-beta7.md)

## How this fork differs from `alireza0/s-ui`

<details>
  <summary>Show details</summary>

This fork is built to stay compatible with existing 1.x installs. You can replace the binary on an existing server, and the panel runs database migrations on first start. Protocol behavior stays close to upstream; most changes are in security, operations, observability, release handling, and the admin UI.

- Fresh installs create a random first admin password. Passwords use bcrypt, browser sessions use hardened cookies, mutating browser API calls require CSRF protection, and API tokens are hashed with `admin`, `read`, `write`, or `observability` scopes.
- Telegram credentials, proxy credentials, install salt, and other sensitive settings are encrypted at rest with secretbox. Telegram messages, audit details, backup captions, and change history are redacted before they leave the panel.
- Network-facing inputs have stricter checks. `X-Forwarded-For` is ignored unless trusted proxies are configured. External subscription fetches validate URLs and resolved IPs, block private and loopback targets by default, cap responses at 4 MiB, and re-check IPs at dial time.
- Subscriptions support per-client secrets for link, JSON, and Clash formats. Legacy name-based subscription URLs still work while `subSecretRequired=false`. Subscription responses sanitize headers, apply per-IP rate limits, support gzip, and cache successful output briefly.
- [Nodes](#nodes-master-and-slave) is in beta. The section manages remote servers, their reported inbounds and client assignments.
- sing-box runs as an embedded Go library rather than a subprocess. Saves for clients, TLS, inbounds, outbounds, endpoints, and services hot-apply the affected object where possible. A full restart is used only when a change requires it or hot apply cannot keep the running config safe.
- Routing includes panel-managed outbound groups and provider-backed membership. Selector, URLTest, fallback, and failover groups include tag validation, previews, and capability metadata. The panel-managed `failover` type checks members over HTTPS, moves new connections away from a failed active member, and supports explicit all-down policies.
- The panel can update itself from Settings. Admins can check stable or beta releases, verify the downloaded binary against the release SHA-256, apply the update, and roll back automatically if the new binary repeatedly fails to start. The action is audited and requires password re-entry.
- Backup and import flows are more defensive. Imports enforce a 64 MiB cap, SQLite magic checks, staging, read-only integrity checks, schema migrations, and rollback to the previous database on failure. Local unencrypted database export streams the prepared SQLite file instead of buffering the whole backup in memory.
- Audit and observability are built in. The panel stores audit events with retention cleanup, exposes a scoped and paginated audit API, keeps bounded logs, samples bounded observability buckets, and publishes realtime events through a hardened WebSocket path with single-use tokens and Origin checks.
- Client IP history uses salted hashes by default. Raw IP display is opt-in, retention is configurable, and enforce mode rejects only new over-limit connections instead of closing active ones.
- Panel and subscription HTTP servers use read, write, header, and idle timeouts. TLS uses `MinVersion = 1.2`. Security headers are enabled, and subscription responses are marked no-store. If a saved listen IP no longer exists on the host, fallback stays restricted instead of silently widening exposure.
- Nexus is the main panel interface. Shared pages still reuse existing components where practical, settings show defaults and help text, update release notes render as safe Markdown, and route-based code splitting keeps heavy views out of the initial page load.
- Performance work covers daily operations: optimized stats queries and chart downsampling, batched stats writes, less duplicated settings reads in `/api/load`, parallel reads for independent load data, one marshal per WebSocket broadcast, and split frontend vendor chunks for browser caching.
- The panel, install script, and terminal menu include English, Russian, and Chinese localization.

</details>

## Nodes: Master and Slave

In the beta interface, go to **Proxy → Nodes → Panel pairing and roles**. On an empty page, **Pair panels** opens the same settings. **Add server manually** is for servers that connect to the sing-box fleet manager.

1. On the panel that manages clients and subscriptions, select **Use this panel as Master** and then **Create pairing code**. Open Master over HTTPS to copy the invitation. The code works once and expires in ten minutes.
2. Install the panel on the second server. Before pairing, move any local clients to Master and disconnect active child nodes. Paste the invitation under **Slave**, check the address and select **Pair as Slave**. You can also enter the code and the full Master HTTPS address, including its panel path, by hand. The Slave must trust the certificate chain served by Master.
3. On Slave, configure the inbounds, outbounds, routing and TLS. Save the public DNS name or IP clients will use, without a scheme or port. Master lists the inbounds after the next sync.
4. On Master, select **Clients** beside the node and choose an inbound. Select clients, review the proposed changes and choose **Apply assignments**. Refresh the subscription once Slave confirms access. Client diagnostics show whether the link was published.
5. To remove a reachable node, use **Disconnect** on Master. Forced removal immediately hides its links from new subscriptions. Updated Slaves stop managed access when the lease expires. Older panels may require local unlinking.

**Check connection** runs an optional test through a published VLESS TCP inbound. Set `SUI_NODE_PROBE_URL` on Master to a trusted HTTPS endpoint that returns a 2xx response. The panel reloads the selected inbound to install and remove a temporary credential.

Paired nodes publish links from the Slave's announced inbound configuration. Protocol and transport availability depends on the builds and the subscription format. IP limits, connection limits, upload and download speed limits, traffic quotas and access expiry are enforced independently on each VPS. The Slave persists quota usage locally. Updated panels support delayed-start and auto-reset policies when those policies can be enforced on the Slave. Existing manually managed nodes keep their own limiter configuration.

Re-pair a Slave after rolling it back to beta9 if it previously used confirmed leases with the Master. Mixed versions use the common protocols and policies. Configure `SUI_NODE_PROBE_CA_FILE` on Master when the HTTPS control endpoint uses a private CA.

## Supported protocols

<details>
  <summary>Show supported protocols</summary>

This list follows the repository capability matrix. Some protocols, endpoints, and services require builds with the matching core tags.

### Inbound protocols

| Protocol | Notes |
| :--- | :--- |
| Socks | |
| HTTP | |
| Mixed | Socks + HTTP on one port |
| Shadowsocks | AEAD ciphers, 2022 methods |
| VMess | UUID auth, xudp/gRPC/WS |
| VLESS | Reality / TLS transport |
| Trojan | HTTPS camouflage, fallback |
| Naive | Chromium network stack |
| Hysteria | QUIC transport |
| Hysteria2 | QUIC transport |
| TUIC | QUIC transport |
| AnyTLS | |
| ShadowTLS | Detour to hidden protocol |
| Mieru | Stealth protocol |
| Sudoku | HTTP mask obfuscation; automatic per-client split-key delivery |
| TrustTunnel | QUIC tunnel |
| SSH | SSH server emulation |
| MTProxy | Telegram proxy, FakeTLS, delivered as `tg://proxy` |
| Direct | Port forward / relay |
| Tun | Virtual network interface |
| Redirect | Linux redirect transparent proxy |
| TProxy | Linux transparent proxy |
| Bond | Native core aggregate inbound |
| Core failover | Native core failover inbound |

### Outbound protocols

| Protocol | Notes |
| :--- | :--- |
| Direct | Raw traffic, no proxy |
| Block | Silently drop traffic |
| Socks | |
| HTTP | |
| Shadowsocks | |
| VMess | |
| VLESS | |
| Trojan | |
| Naive | |
| Tor | SOCKS5 to Tor daemon |
| SSH | |
| ShadowTLS | |
| AnyTLS | |
| Mieru | |
| TrustTunnel | |
| Sudoku | |
| MASQUE | |
| OpenVPN | |
| Hysteria | |
| Hysteria2 | |
| TUIC | |
| Core failover | Native core dial-time failover |

### Outbound groups

| Type | Managed by | Notes |
| :--- | :--- | :--- |
| Selector | Core | Manual switch, operator picks member |
| URLTest | Core | Auto-select lowest-latency member |
| Fallback | Core | Connect-time failover |
| Failover | Panel | Periodic health checks and all-down policies; affects new connections |

### Providers

| Type | Notes |
| :--- | :--- |
| Inline | Hand-written members in panel |
| Local | Local file provider |
| Remote | Remote subscription provider |

### Endpoints

| Type | Notes |
| :--- | :--- |
| WireGuard | Requires WireGuard-enabled core build |
| Tailscale | Requires Tailscale-enabled core build |
| VPN | WARP/VPN client and server endpoint |

### Core services

| Service | Notes |
| :--- | :--- |
| resolved | DNS resolver service |
| ssm-api | SSM API service |
| derp | DERP service |
| ccm | Requires CCM-enabled core build |
| ocm | Requires OCM-enabled core build |
| oom-killer | Requires oom-killer-enabled core build |
| profiler | Development profiling service |

</details>

## Supported platforms

| Platform | Architecture | Status |
|----------|--------------|---------|
| Linux | amd64, arm64, armv7, armv6, armv5, 386, s390x | Supported |
| Windows | amd64, 386, arm64 | Supported |
| macOS | amd64, arm64 | Experimental support |

## Default installation information

- Panel port: 2095
- Panel path: /app/
- Subscription port: 2096
- Subscription path: /sub/
- Changes to the per-IP subscription request limit (`subRateLimitPerIP`) take effect on the next request.
- Username: admin
- On a fresh install, the panel saves the initial password in a private file beside the database. Look for `initial admin password saved to` in the startup output or `journalctl -u s-ui` on Linux to find the path. Change the password at first sign-in and remove the file if it remains.

## Subscription formats

Use the same client secret for all formats. The default subscription listener is on port `2096`. The admin panel uses `2095`.

| Format | Default URL path | Request header on `/sub/<secret>` |
| --- | --- | --- |
| Links | `/sub/<secret>` | `Accept: text/plain` or no preference |
| sing-box JSON | `/json/<secret>` or `/sub/<secret>?format=json` | `Accept: application/json` |
| Clash YAML | `/clash/<secret>` or `/sub/<secret>?format=clash` | `Accept: application/yaml` or `Accept: text/yaml` |

A format in the path takes priority over the query, then the server checks `Accept`. If no supported type is selected, a user agent starting with `Clash` gets YAML by default. Other clients get links. A disabled format returns HTTP 404.

If `?format=json` works but `/json/` returns 404, check which paths the reverse proxy forwards to the subscription listener. When only `/sub/` is forwarded, use the query above or `/sub/json/<secret>` and `/sub/clash/<secret>`. Preserve the path and query when proxying. For per-client IP limits behind a proxy, list its IP addresses or CIDRs in `SUI_TRUSTED_PROXIES` and have it set `X-Forwarded-For`.

## Install or upgrade

The installer handles new installations and upgrades. Existing installations keep
their settings, users, inbounds, outbounds, clients, TLS configuration, services,
and tokens. Database migrations run on the first start after an upgrade.

| Channel | Version | Notes |
| --- | --- | --- |
| Stable | [`v1.1.1`](docs/releases/v1.1.1.md) | Recommended for production. Includes the full 1.1.1 series: sing-box-extended 1.14 core, AmneziaWG 3.1 random trailers and disable-cookies, OpenVPN endpoints, structured core forms, and installer and failover memory leak fixes. |
| Beta | [`v1.1.2-beta13`](docs/releases/v1.1.2-beta13.md) | Restores missing invoice references for older CryptoBot orders during upgrades. |

### Upgrade to the current stable release

This command installs or upgrades the server to `v1.1.1`:

```sh
curl -fLsS \
  https://raw.githubusercontent.com/deposist/s-ui-x-extended/v1.1.1/install.sh \
  | sudo bash -s -- v1.1.1
```

The version argument matters. If you run a tagged `install.sh` without an
argument, the installer queries GitHub for the latest stable release. It does
not infer the release from the script URL.

### Upgrade to the current beta release

```sh
curl -fLsS \
  https://raw.githubusercontent.com/deposist/s-ui-x-extended/v1.1.2-beta13/install.sh \
  | sudo bash -s -- v1.1.2-beta13
```

If you are already running as `root`, the equivalent short form is:

```sh
bash <(curl -fLsS \
  https://raw.githubusercontent.com/deposist/s-ui-x-extended/v1.1.2-beta13/install.sh) \
  v1.1.2-beta13
```

After the upgrade, check the installed version and service state:

```sh
/usr/local/s-ui/sui -v
systemctl is-active s-ui
```

The first command should report the selected version. The second should print `active`.

### Local clone

```sh
git clone --branch v1.1.1 --depth 1 \
  https://github.com/deposist/s-ui-x-extended.git
cd s-ui-x-extended
sudo bash install.sh v1.1.1
```
For the beta release, use `v1.1.2-beta13` in both the clone command and the installer argument.


### Windows

- Stable: download [`v1.1.1`](https://github.com/deposist/s-ui-x-extended/releases/tag/v1.1.1), extract the matching ZIP archive, and run `install-windows.bat` as Administrator.
- Beta: download [`v1.1.2-beta13`](https://github.com/deposist/s-ui-x-extended/releases/tag/v1.1.2-beta13), extract the matching ZIP archive, and run `install-windows.bat` as Administrator.

Upgrade and rollback notes are in the changelogs:
[EN](CHANGELOG-EN.md), [RU](CHANGELOG-RU.md), and [中文](CHANGELOG-ZH.md).

## Manual installation

<details>
  <summary>Show manual installation steps</summary>

### Linux/macOS

1. Download the latest S-UI-X Extended version for your system and architecture from GitHub: [https://github.com/deposist/s-ui-x-extended/releases/latest](https://github.com/deposist/s-ui-x-extended/releases/latest)
2. Optional: download `s-ui.sh` from the same release tag as the archive.
3. Optional: copy `s-ui.sh` to `/usr/bin/` and run `chmod +x /usr/bin/s-ui`.
4. Extract the S-UI-X Extended tar.gz archive to your chosen directory and enter the extracted folder.
5. Copy the `*.service` files to `/etc/systemd/system/`, then run `systemctl daemon-reload`.
6. Run `systemctl enable s-ui --now` to enable autostart and start the `s-ui` service used by S-UI-X Extended.
7. Run `systemctl enable sing-box --now` to start the sing-box service.

### Windows

1. Download the latest Windows version from GitHub: [https://github.com/deposist/s-ui-x-extended/releases/latest](https://github.com/deposist/s-ui-x-extended/releases/latest)
2. Download the appropriate Windows package, for example `s-ui-windows-amd64.zip`.
3. Extract the ZIP file to your chosen directory.
4. Run `install-windows.bat` as Administrator.
5. Follow the installation wizard.
6. Open the panel: http://localhost:2095/app

</details>

## Uninstall S-UI-X Extended

```sh
sudo -i

systemctl disable s-ui  --now

rm -f /etc/systemd/system/sing-box.service
systemctl daemon-reload

rm -fr /usr/local/s-ui
rm /usr/bin/s-ui
```

## Docker installation

<details>
   <summary>Show details</summary>

### Usage

> **Linux host only:** this Compose configuration uses `network_mode: host`. Docker host networking is supported on Linux hosts; it is not a portable configuration for Docker Desktop on Windows or macOS. Run it on a Linux Docker host, or provide an alternative bridge-network deployment before using Docker Desktop.
>
> The default service has no extra Linux capabilities. nftables/transparent-proxy features need `NET_ADMIN`; opt in only when required with `docker compose -f docker-compose.yml -f docker-compose.nftables.yml --profile nftables up -d`. The opt-in file grants only `NET_ADMIN`; it does not add a TUN device.

Step 1: install Docker

```shell
curl -fsSL https://get.docker.com | sh
```

Step 2: install S-UI-X Extended

Docker Compose option:

```shell
services:
  s-ui:
    image: ghcr.io/deposist/s-ui-x-extended:v1.1.2-beta13
    container_name: s-ui
    hostname: "s-ui"
    network_mode: host
    volumes:
      - "./db:/app/db"
      - "./cert:/app/cert"
    tty: true
    restart: unless-stopped
    entrypoint: "./entrypoint.sh"
```

`docker compose up -d`

Direct Docker run:

```shell
mkdir s-ui-x-extended && cd s-ui-x-extended

docker run -itd \
    --network host \
    -v $PWD/db/:/app/db/ \
    -v $PWD/cert/:/root/cert/ \
    --name s-ui \
    --restart=unless-stopped \
    ghcr.io/deposist/s-ui-x-extended:v1.1.2-beta13
```
These Docker examples use the beta release. Use `v1.1.1` for the stable release.


Build the image yourself:

```shell
git clone https://github.com/deposist/s-ui-x-extended
docker build -t s-ui-x-extended .
```

</details>

## Manual run for development and contributions

<details>
   <summary>Show details</summary>

### Build and run the full project

```shell
./runSUI.sh
```

### Clone the repository

```shell
git clone https://github.com/deposist/s-ui-x-extended
```

### Frontend

The frontend code is in the [frontend](frontend) directory.

### Backend

Build the frontend at least once before building the backend.

Build the backend:

```shell
rm -fr web/html/*
cp -R frontend/dist/ web/html/
go build -o sui main.go
```

Run the backend from the repository root:

```shell
./sui
```

</details>

## Languages

- English
- Persian
- Vietnamese
- Simplified Chinese
- Traditional Chinese
- Russian

## Environment variables

<details>
  <summary>Show details</summary>

### Usage

| Variable | Type | Default |
| -------------- | :--------------------------------------------: | :------------ |
| SUI_LOG_LEVEL | `"debug"` \| `"info"` \| `"warn"` \| `"error"` | `"info"` |
| SUI_DEBUG | `boolean` | `false` |
| SUI_BIN_FOLDER | `string` | `"bin"` |
| SUI_DB_FOLDER | `string` | `"db"` |
| SINGBOX_API | `string` | - |
| SUI_TRUSTED_PROXIES | comma-separated CIDRs or IPs | none, XFF ignored |
| SUI_ALLOW_PRIVATE_SUB_URLS | `boolean` | `false` |
| SUI_SECRETBOX_KEY | `string` | none, falls back to `settings.secret` |

For systemd installs run by `install.sh`, S-UI-X Extended generates a stable `SUI_SECRETBOX_KEY` once in `/etc/s-ui/secretbox.env`, shows the generated value once, and loads the file through a systemd drop-in. Keep that file private and preserve the same key across updates and restores.

</details>

## SSL certificates

<details>
  <summary>Show details</summary>

### Certbot

```bash
snap install core; snap refresh core
snap install --classic certbot
ln -s /snap/bin/certbot /usr/bin/certbot

certbot certonly --standalone --register-unsafely-without-email --non-interactive --agree-tos -d <your domain>
```

</details>

#### Credits

- Original panel project: [alireza0/s-ui](https://github.com/alireza0/s-ui)
- Extended core: [deposist/sing-box-extended](https://github.com/deposist/sing-box-extended)
- Upstream extended core: [shtorm-7/sing-box-extended](https://github.com/shtorm-7/sing-box-extended)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=deposist/s-ui-x-extended&type=date&theme=dark" />
  <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=deposist/s-ui-x-extended&type=date" />
  <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=deposist/s-ui-x-extended&type=date" />
</picture>
