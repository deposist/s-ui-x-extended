# Panel settings by key

[All topics](../INSTRUCTIONS-EN.md) · [Core parameters A–Z](parameters.md) · [By connection type](options.md) · [Glossary](glossary.md)

Search for a key such as `webPort` or a phrase such as “session length”. Select a field name in the second column to open its instructions. Use the same key in the search box under **System → Settings**. Some fields appear only after you enable the feature they control.

[Settings in individual records](#settings-in-individual-records) · [Panel and sign-in](#panel-and-sign-in) · [Subscriptions and apps](#subscriptions-and-apps) · [Telegram for administrators](#telegram-for-administrators) · [Client bot and plans](#client-bot-and-plans) · [Panel updates](#panel-updates) · [Regional rule downloads](#regional-rule-downloads) · [General core settings](#general-core-settings)

## Settings in individual records

| Task | Where to look |
| --- | --- |
| Change the expiry, device count, speed or traffic limit for one person | [Clients](clients.md) and [node assignments](nodes.md) |
| Change the profile the phone receives | [Inbound addresses](connections.md#open-an-inbound), [JSON profiles](subscriptions.md#json-profiles) and [Clash profiles](subscriptions.md#clash-profiles) |
| Select a protocol or change a connection option | [Inbounds](connections.md), [outbounds](outbounds.md), [tunnels](tunnels.md) and [TLS](tls.md) |
| Send a domain to another server or change its resolver | [Routing](routing.md) and [DNS](dns.md) |
| Grant access to a colleague or an app | [Administrators and API tokens](panel.md#give-a-colleague-or-an-application-access) |
| Set the database directory, trusted proxies or encryption keys | [Server startup](server.md) |

## Panel and sign-in

| Search key | Field and instructions | What it changes |
| --- | --- | --- |
| `webListen` | [Panel listening address](panel.md#where-the-panel-listens) | Leave empty to accept connections to the panel on all interfaces. Use 127.0.0.1 for access from this server only. |
| `webPort` | [Panel port](panel.md#where-the-panel-listens) | Choose a port from 1 to 65535 for the panel. The default is 2095. |
| `webPath` | [Base URI](panel.md#where-the-panel-listens) | The part of the panel URL after the host and port. It defaults to /app/. Use the new path after restarting the panel. |
| `webDomain` | [Domain](panel.md#where-the-panel-listens) | Only requests for this domain can reach the panel. Access by IP or another name will be blocked. Leave empty to accept any host name. |
| `webURI` | [Panel URI](panel.md#where-the-panel-listens) | Full public panel URL including its path. An HTTPS URL marks session cookies as secure. |
| `webCertFile` | [SSL Certificate Path](panel.md#where-the-panel-listens) | Path on the server to the panel certificate in PEM format. Include intermediate certificates in the file and set the private key in the other field. Clear both fields for HTTP. |
| `webKeyFile` | [SSL Key Path](panel.md#where-the-panel-listens) | Path on the server to the PEM private key for the panel. Set the matching certificate as well. Clear both fields for HTTP. |
| `sessionMaxAge` | [Session Maximum Age](panel.md#where-the-panel-listens) | Session cookie lifetime in minutes. Use 0 for a browser session cookie. |
| `trafficAge` | [Traffic Maximum Age](panel.md#where-the-panel-listens) | How many days of traffic statistics to keep. Defaults to 30 days. Restart the panel to apply a change. |
| `timeLocation` | [Timezone Location](panel.md#where-the-panel-listens) | Time zone for schedules and event times. Use an IANA name such as Europe/Moscow. |
| `forceCookieSecure` | [Require HTTPS for session cookies](panel.md#session-security-and-history) | Your browser will only send the sign-in cookie over a secure connection. Enable this if you always use HTTPS, including through a reverse proxy. |
| `sessionSameSiteStrict` | [Strict SameSite policy](panel.md#session-security-and-history) | Your browser will omit the session cookie when you follow a link from another site. You may need to sign in again. |
| `ipShowRaw` | [Store full client IP addresses](panel.md#session-security-and-history) | By default the panel stores address hashes. Turning this off leaves previously saved addresses in the history until cleanup. |
| `auditRetentionDays` | [Activity log](panel.md#session-security-and-history) | Delete older administrator activity after this many days. Use 0 to keep entries indefinitely. |
| `ipHistoryRetentionDays` | [IP address history](panel.md#session-security-and-history) | Delete older client IP records after this many days. Set to 0 to turn off automatic cleanup. |
| `observabilityMemoryCapMB` | [Monitoring memory limit](panel.md#session-security-and-history) | Allow 1 to 1024 MB for monitoring history in memory. This limit applies only to monitoring. |
| `ipCertEnabled` | [Issue and renew automatically](panel.md#a-certificate-for-a-public-ip) | Every 12 hours the panel requests a certificate if one is missing, the IP has changed or fewer than three days remain before expiry. |
| `ipCertTargetIP` | [Public IP address](panel.md#a-certificate-for-a-public-ip) | Enter the server’s public IPv4 or IPv6 address without a port or domain. Private and reserved addresses are ineligible. |
| `ipCertEmail` | [Contact email](panel.md#a-certificate-for-a-public-ip) | Optional contact address for your Let’s Encrypt account. |
| `ipCertChallengePort` | [Local challenge port](panel.md#a-certificate-for-a-public-ip) | Forward external TCP port 80 to this local port for HTTP-01 verification. Without forwarding, keep 80. |
| `ipCertApplyTarget` | [Install certificate on](panel.md#a-certificate-for-a-public-ip) | At the next issuance, install the certificate on the web panel or on the selected TLS profile. |

## Subscriptions and apps

| Search key | Field and instructions | What it changes |
| --- | --- | --- |
| `subListen` | [Subscription listening address](subscriptions.md#subscription-server-address) | Leave empty to accept subscription requests on all interfaces. Use 127.0.0.1 for access from this server only. |
| `subPort` | [Subscription port](subscriptions.md#subscription-server-address) | Choose a port from 1 to 65535 for the subscription server. The default is 2096. |
| `subPath` | [Default Path](subscriptions.md#subscription-server-address) | URL path for the list of subscription links. It defaults to /sub/. Use a different path for each subscription format. |
| `subDomain` | [Domain](subscriptions.md#subscription-server-address) | Only subscription links using this domain will work. Links using an IP address or another name will fail. Leave empty to accept any host name. |
| `subCertFile` | [SSL Certificate Path](subscriptions.md#subscription-server-address) | Path on the server to the subscription certificate in PEM format. Include intermediate certificates in the file and set the private key in the other field. Clear both fields for HTTP. |
| `subKeyFile` | [SSL Key Path](subscriptions.md#subscription-server-address) | Path on the server to the PEM private key for subscriptions. Set the matching certificate as well. Clear both fields for HTTP. |
| `subUpdates` | [Automatic Update Time](subscriptions.md#who-can-download-a-profile) | Suggested interval in hours between subscription updates. The default is 12. Client apps may use their own schedules. |
| `subEncode` | [Enable Encoding](subscriptions.md#who-can-download-a-profile) | Encode the link list in Base64. Turn this off to send the links as plain text. |
| `subShowInfo` | [Show remaining traffic and days of access](subscriptions.md#who-can-download-a-profile) | Add remaining traffic and days of access to connection names in the link list. Clients with no limits see “unlimited”. |
| `subSecretRequired` | [Require subscription secret](subscriptions.md#who-can-download-a-profile) | Keep this check on. Turning it off lets anyone who knows a client’s name download their subscription without the secret link. |
| `subRateLimitPerIP` | [Subscription rate limit per IP](subscriptions.md#who-can-download-a-profile) | Allow 1 to 10,000 subscription requests per minute from one IP address. The default is 60. |
| `subLinkEnable` | [Enable raw link subscription](subscriptions.md#who-can-download-a-profile) | Let clients download a list of links. Base64 encoding is a separate setting. |
| `subJsonEnable` | [Enable JSON subscription](subscriptions.md#who-can-download-a-profile) | Let client apps download a sing-box profile in JSON format. |
| `subClashEnable` | [Enable Clash subscription](subscriptions.md#who-can-download-a-profile) | Let client apps download a Clash profile in YAML format. |
| `subURI` | [Subscription URI](subscriptions.md#subscription-server-address) | Public subscription URL including the path. Set this if clients connect through a different host or port. Leave empty to detect the address automatically. |
| `subTitle` | [Subscription title](subscriptions.md#who-can-download-a-profile) | Profile title shown in client apps. Optional. |
| `subSupportUrl` | [Support URL](subscriptions.md#who-can-download-a-profile) | Support URL shown in client apps. Optional. |
| `subProfileUrl` | [Profile URL](subscriptions.md#who-can-download-a-profile) | Profile web-page URL shown in client apps. Optional. |
| `subAnnounce` | [Subscription announcement](subscriptions.md#who-can-download-a-profile) | Announcement text shown in client apps. Optional. |
| `subNameInRemark` | [Put client name in remark](subscriptions.md#who-can-download-a-profile) | Add the client name to each connection name in the subscription to distinguish profiles for different users. |
| `subJsonPath` | [JSON Path](subscriptions.md#subscription-server-address) | URL path for sing-box JSON profiles. It defaults to /json/. Use a different path for each subscription format. |
| `subJsonURI` | [Subscription URI](subscriptions.md#subscription-server-address) | Public URL for JSON subscriptions without the client ID. Leave empty to add ?format=json to the regular subscription link. |
| `subJsonExt` | [Other Options](subscriptions.md#json-profiles) | Optional JSON subscription sections. Recommended: enable only sections that generated clients need. |
| `subJsonFragment` | [Fragmentation (fragment)](subscriptions.md#json-profiles) | JSON object for the fragment option on VLESS, VMess and Trojan profiles. Leave it blank if the client does not support this option. |
| `subJsonNoises` | [Extra packets (noises)](subscriptions.md#json-profiles) | JSON array for the noises option on VLESS, VMess and Trojan profiles. Leave blank to omit this option. |
| `subJsonMux` | [Multiplex connections (SMUX)](subscriptions.md#json-profiles) | Carry multiple streams over a single connection. Enable only when both the client and server support SMUX. |
| `subJsonDirectRules` | [Direct access to local networks](subscriptions.md#json-profiles) | Connect directly to local addresses and domains using the geoip-private and geosite-private rules. |
| `subClashPath` | [Clash Path](subscriptions.md#subscription-server-address) | URL path for Clash YAML profiles. It defaults to /clash/. Use a different path for each subscription format. |
| `subClashURI` | [Subscription URI](subscriptions.md#subscription-server-address) | Public URL for Clash subscriptions without the client ID. Leave empty to add ?format=clash to the regular subscription link. |
| `subClashExt` | [Other Options](subscriptions.md#clash-profiles) | Optional Clash subscription sections. Recommended: enable only sections that generated clients need. |

## Telegram for administrators

| Search key | Field and instructions | What it changes |
| --- | --- | --- |
| `telegramEnabled` | [Enabled](telegram.md#receive-the-first-notification) | Allow alerts, reports and backups to be sent to the selected administrator chat. |
| `telegramBotToken` | [Bot Token](telegram.md#receive-the-first-notification) | Get a token from BotFather. Select the pencil to replace a saved token. |
| `telegramChatID` | [Chat ID](telegram.md#receive-the-first-notification) | Numeric Telegram chat/user/group ID that receives alerts. Click Detect after sending /start or any message to the bot. |
| `telegramTransportMode` | [Transport](telegram.md#choose-a-connection) | How the bot reaches Telegram: Proxy (HTTP/SOCKS URL) or Outbound (route through a sing-box outbound). Default: Proxy. |
| `telegramProxyURL` | [Proxy URL](telegram.md#choose-a-connection) | Enter an HTTP, HTTPS or SOCKS5 proxy URL without credentials. If no proxy is configured, the bot connects directly. |
| `telegramProxyUsername` | [Proxy Username](telegram.md#choose-a-connection) | Username for proxy authentication. Leave blank if the proxy does not require a login. |
| `telegramProxyPassword` | [Proxy Password](telegram.md#choose-a-connection) | Password for the proxy account. The saved value is hidden. Select the pencil to replace it. |
| `telegramOutboundTag` | [Outbound (requires the core to be running)](telegram.md#choose-a-connection) | Send Telegram requests through this outbound. The sing-box core must be running. |
| `telegramCpuThreshold` | [CPU Threshold](telegram.md#alerts-and-a-morning-report) | Send an alert when CPU stays above this percentage. Default: 90. Range 1-100. |
| `telegramNotifyCpu` | [CPU Alert](telegram.md#alerts-and-a-morning-report) | Alert when CPU usage reaches the threshold for several consecutive samples. |
| `telegramNotifyNodes` | [Node incidents](telegram.md#alerts-and-a-morning-report) | Notify you when nodes fail and when they recover. |
| `telegramReport` | [Report](telegram.md#alerts-and-a-morning-report) | Send a summary on a schedule. Set the delivery time in the report schedule field. |
| `telegramReportCron` | [Report Cron](telegram.md#alerts-and-a-morning-report) | 5-field cron schedule for the periodic report, e.g. 0 9 * * * (09:00 daily). Empty disables it. |
| `telegramBackupEnabled` | [Telegram backup](telegram.md#encrypted-database-backups) | Send an encrypted database backup to the administrator chat on the chosen schedule. Set a recovery passphrase first. |
| `telegramBackupCron` | [Backup frequency](telegram.md#encrypted-database-backups) | Send backups manually or schedule them in the panel’s time zone. In cron mode use five fields, starting with minutes. |
| `telegramBackupExcludeTables` | [Excluded tables](telegram.md#encrypted-database-backups) | Checked data is omitted. Clear a checkbox to include that data in the backup. |
| `telegramBackupMaxSizeMB` | [Maximum size](telegram.md#encrypted-database-backups) | Skip the Telegram backup if the encrypted database exceeds this size. Default: 45 MB. Range 1-50. |
| `telegramBackupPassphrase` | [Backup passphrase](telegram.md#encrypted-database-backups) | This passphrase encrypts all backups sent to Telegram and optional manual backups from Backup & Restore. Remember it: without it, Telegram files cannot be restored in the panel or locally. Panel restore: upload the file in Backup & Restore and enter this passphrase. Local decrypt: use the main binary subcommand s-ui decrypt-backup. |

## Client bot and plans

| Search key | Field and instructions | What it changes |
| --- | --- | --- |
| `paidSubAutoRegister` | [Auto-register unknown users](billing.md#offer-three-days-and-2-gb) | On the first /start command the bot creates a client and links it to the Telegram account. Review trial limits before enabling this. |
| `paidSubAutoInbounds` | [Inbounds for new clients](billing.md#offer-three-days-and-2-gb) | Select at least one inbound for new clients. Registration cannot proceed without one. |
| `paidSubTrialDays` | [Trial days](billing.md#offer-three-days-and-2-gb) | Allow 0 to 3650 days from registration. Set to 0 for access without an expiry date. |
| `paidSubTrialVolumeGB` | [Trial traffic (GB, 0 = unlimited)](billing.md#offer-three-days-and-2-gb) | Total traffic allowance for a new client in GB. Set to 0 for unlimited traffic. |
| `paidSubMaxClients` | [Max auto-registered clients](billing.md#offer-three-days-and-2-gb) | Registration stops when the number of Telegram bindings reaches this limit. Set to 0 for no limit. |
| `paidSubStartRateLimitPerMin` | [/start rate limit (per min)](billing.md#offer-three-days-and-2-gb) | How often one user can try to register with /start each minute. A limit of 0 blocks registration. |
| `paidSubEnabled` | [Enable client bot](billing.md#connect-an-existing-client) | The client bot provides subscription links and takes orders. Administrator alerts use the separate Telegram settings. |
| `paidSubBotToken` | [Bot token (separate from admin bot)](billing.md#connect-an-existing-client) | Client bot token from BotFather. Use a dedicated bot so other services do not consume its messages. |
| `paidSubBotPollSeconds` | [Long-poll timeout (s)](billing.md#connect-an-existing-client) | How long each request waits for new Telegram messages. Choose 1 to 50 seconds. The default is 25. |
| `paidSubTransportMode` | [Transport](billing.md#connect-an-existing-client) | Choose a proxy or a sing-box outbound. This choice applies only to the client bot. |
| `paidSubOutboundTag` | [Outbound (sing-box). Requires the core to be running](billing.md#connect-an-existing-client) | Send Telegram requests through this outbound. The sing-box core must be running. |
| `paidSubProxyURL` | [Proxy URL (http/https/socks5, empty = direct)](billing.md#connect-an-existing-client) | Enter an HTTP, HTTPS or SOCKS5 proxy URL without credentials. If no proxy is configured, the bot connects directly. |
| `paidSubProxyUsername` | [Proxy username (optional)](billing.md#connect-an-existing-client) | Username for proxy authentication. Leave blank if the proxy does not require a login. |
| `paidSubProxyPassword` | [Proxy password (optional)](billing.md#connect-an-existing-client) | Password for the proxy account. The saved value is hidden. Select the pencil to replace it. |
| `paidSubCurrency` | [Default currency (e.g. RUB, USD)](billing.md#what-a-purchase-changes) | Default currency for new tariffs. Existing tariffs keep their currency. Stars always use XTR. |
| `paidSubOrderTTLMinutes` | [Pending order TTL (min)](billing.md#payment-methods-and-order-expiry) | Allow 1 to 1440 minutes for payment. After expiry the client needs a new order. |
| `paidSubStarsEnabled` | [Telegram Stars (XTR)](billing.md#what-a-purchase-changes) | Offer Telegram Stars on tariffs with a Stars price above zero. No payment provider token is required. |
| `paidSubYooKassaEnabled` | [YooKassa](billing.md#payment-methods-and-order-expiry) | Offer this payment method in Telegram for tariffs with a monetary price. A payment token is required. |
| `paidSubYooKassaToken` | [YooKassa provider_token (BotFather)](billing.md#payment-methods-and-order-expiry) | Enter the payment provider_token issued for this provider in BotFather. The bot’s own token cannot be used here. |
| `paidSubStripeEnabled` | [Stripe](billing.md#payment-methods-and-order-expiry) | Offer this payment method in Telegram for tariffs with a monetary price. A payment token is required. |
| `paidSubStripeToken` | [Stripe provider_token (BotFather)](billing.md#payment-methods-and-order-expiry) | Enter the payment provider_token issued for this provider in BotFather. The bot’s own token cannot be used here. |
| `paidSubPayMasterEnabled` | [PayMaster](billing.md#payment-methods-and-order-expiry) | Offer this payment method in Telegram for tariffs with a monetary price. A payment token is required. |
| `paidSubPayMasterToken` | [PayMaster provider_token (BotFather)](billing.md#payment-methods-and-order-expiry) | Enter the payment provider_token issued for this provider in BotFather. The bot’s own token cannot be used here. |
| `paidSubCryptoBotEnabled` | [CryptoBot](billing.md#payment-methods-and-order-expiry) | Show clients a CryptoBot invoice link. An app token is needed to create and check the invoice. |
| `paidSubCryptoBotToken` | [CryptoBot API token](billing.md#payment-methods-and-order-expiry) | Crypto Pay application token used for invoices. The previously saved token is hidden. |
| `paidSubExternalEnabled` | [External payment link](billing.md#payment-methods-and-order-expiry) | The bot opens an external payment page and shows an “I paid” button. Payment requires manual verification. |
| `paidSubExternalUrlTemplate` | [Payment page URL](billing.md#payment-methods-and-order-expiry) | Payment page URL. Its path and query can include `{orderId}`, `{clientId}`, `{tariffId}`, `{amount}`, `{currency}` and `{key}`. The amount uses minor currency units such as cents. |
| `paidSubGreeting` | [Custom greeting](billing.md#greeting-and-messages) | Shown to a bound client when they open the bot. Leave empty for the default greeting. |
| `paidSubRefundRevoke` | [Reverse benefits on Stars refunds](billing.md#orders-and-refunds) | When a client requests a Stars refund through the bot, subtract the days and traffic granted by that order. Administrators choose separately for each manual refund. |

## Panel updates

| Search key | Field and instructions | What it changes |
| --- | --- | --- |
| `updateChannel` | [Panel updates](maintenance.md#update-the-panel) | The stable channel offers regular releases. Beta also includes prereleases. Changing channels checks for updates. Installation requires separate confirmation. |

## Regional rule downloads

| Search key | Field and instructions | What it changes |
| --- | --- | --- |
| `ruleSetDownloadMode` | [Download rule-set files via](routing.md#regional-presets) | The panel downloads the .srs files and keeps them on disk, so the core does not fetch them while starting. Pick an outbound if the sources are blocked for this server. |
| `ruleSetDownloadOutbound` | [Download rule-set files via](routing.md#regional-presets) | The panel downloads the .srs files and keeps them on disk, so the core does not fetch them while starting. Pick an outbound if the sources are blocked for this server. |

## General core settings

| Search key | Field and instructions | What it changes |
| --- | --- | --- |
| `log.disabled` | [Logs](core.md#logging-and-time) | Stop sing-box from writing logs. Leave logging on when diagnosing a problem. |
| `log.level` | [Level](core.md#logging-and-time) | Lowest severity to record. Use info for regular operation. Debug and trace produce larger logs and may include connection details. |
| `log.timestamp` | [Enable Timestamp](core.md#logging-and-time) | Include the date and time in each core log entry. |
| `log.output` | [Output](core.md#logging-and-time) | File the sing-box core writes its log to. Leave empty to log to stderr. Example: box.log. |
| `ntp.enabled` | [Time synchronization (NTP)](core.md#clock-synchronization) | Synchronize the core clock with an NTP server for protocols that depend on accurate time. |
| `ntp.server` | [Server Address](core.md#clock-synchronization) | NTP server used to sync the clock. Default: time.apple.com. |
| `ntp.server_port` | [Server Port](core.md#clock-synchronization) | NTP server port. Default: 123. |
| `ntp.interval` | [Update Intervals](core.md#clock-synchronization) | How often the clock is re-synced, in minutes. Default: 30. |
| `ntp.write_to_system` | [Write to system clock](core.md#clock-synchronization) | Allow the core to set the host clock. This requires system permissions. Leave off if the operating system already handles time synchronization. |
| `certificate` | [Certificate Trust](core.md#which-certificates-to-trust) | By default, the core checks server certificates against the operating system’s trusted roots. To add your own authority, select a file, a directory or PEM text. Advanced mode lets you combine sources. |
| `certificate.store` | [Root Store](core.md#which-certificates-to-trust) | Root certificates to load. System uses the operating system’s trust store. None trusts only certificates you supply. |
| `certificate.certificate_path` | [CA file paths](core.md#which-certificates-to-trust) | Absolute paths to trusted certificate files on the server, one per line. |
| `certificate.certificate_directory_path` | [CA directory paths](core.md#which-certificates-to-trust) | Directories on the server containing trusted certificates. Enter one directory per line. |
| `certificate.certificate` | [PEM certificates](core.md#which-certificates-to-trust) | Paste public PEM certificates including the BEGIN CERTIFICATE and END CERTIFICATE lines. Do not include private keys. |
| `experimental.cache_file.enabled` | [Cache File](core.md#what-survives-a-restart) | Keep core state in a file across restarts. Choose which data to write to disk below. |
| `experimental.cache_file.cache_id` | [Cache ID](core.md#what-survives-a-restart) | Optional namespace to isolate this profile's cache. Leave empty for the shared default. |
| `experimental.cache_file.path` | [Path](core.md#what-survives-a-restart) | File the core caches DNS / FakeIP / rejected-domain data to. Default: cache.db. |
| `experimental.cache_file.store_fakeip` | [Store Fake IP](core.md#what-survives-a-restart) | Keep domain-to-FakeIP mappings across restarts. |
| `experimental.cache_file.store_dns` | [Store DNS cache](core.md#what-survives-a-restart) | Save DNS responses on disk. The core manages expiry for each entry. |
| `experimental.unified_delay.enabled` | [Measure delay with a second request](core.md#what-survives-a-restart) | Run two requests per URL test and time the second one. This reduces the effect of connection setup and doubles the request count. |
| `experimental.debug` | [Debug](core.md#diagnostics-and-memory) | Show diagnostic and Go runtime settings. Change them only when troubleshooting a specific problem. |
| `experimental.debug.listen` | [Listen](core.md#diagnostics-and-memory) | Address for the Go pprof debug server (diagnostics only), e.g. 127.0.0.1:8080. |
| `experimental.debug.gc_percent` | [GC percent](core.md#diagnostics-and-memory) | Go garbage-collector target percentage. Leave empty for the Go default (100). |
| `experimental.debug.memory_limit` | [Memory limit](core.md#diagnostics-and-memory) | Soft memory limit for the core, e.g. 256MiB. Leave empty for no limit. |
| `experimental.debug.max_stack` | [Max stack](core.md#diagnostics-and-memory) | Maximum goroutine stack size, in bytes. Leave empty for the Go default. |
| `experimental.debug.max_threads` | [Max threads](core.md#diagnostics-and-memory) | Maximum OS threads the core may use. Leave empty for the Go default. |
| `experimental.debug.panic_on_fault` | [Panic on fault](core.md#diagnostics-and-memory) | Convert certain memory access faults into a Go panic. This diagnostic setting can terminate the process. |
| `experimental.debug.trace_back` | [Traceback](core.md#diagnostics-and-memory) | How much stack information to log after a crash. Single shows the current goroutine, all includes every goroutine. Dumps may contain sensitive data. |
| `experimental.clash_api` | [Clash API](core.md#clash-api) | Allow compatible apps to manage the core through the Clash API. Bind it to a local address and set a secret. |
| `experimental.clash_api.external_ui` | [External UI](core.md#clash-api) | Local directory the Clash dashboard UI is served from. Optional. |
| `experimental.clash_api.external_ui_download_url` | [UI Download URL](core.md#clash-api) | URL to download the Clash dashboard UI from. Optional. |
| `experimental.clash_api.external_ui_download_detour` | [UI Download detour](core.md#clash-api) | Outbound used by the core to download the Clash dashboard files. |
| `experimental.clash_api.default_mode` | [Default Mode](core.md#clash-api) | Default Clash routing mode (e.g. rule). Optional. |
| `experimental.clash_api.access_control_allow_origin` | [Allow Origin](core.md#clash-api) | Allowed CORS origins for the Clash API, comma-separated. |
| `experimental.clash_api.access_control_allow_private_network` | [Allow Private Network](core.md#clash-api) | Allow browser requests to the Clash API on a private network. Enable only for a trusted web dashboard. |
| `experimental.clash_api.external_controller` | [External Controller](core.md#clash-api) | Address the Clash API listens on, e.g. 127.0.0.1:9090. |
| `experimental.clash_api.secret` | [Secret](core.md#clash-api) | Bearer token required to access the Clash API. Set a strong value if it is exposed. |
| `experimental.v2ray_api` | [V2Ray API](core.md#v2ray-api) | Provide core statistics through a V2Ray-compatible gRPC API. Restrict access to trusted applications. |
| `experimental.v2ray_api.listen` | [Listen](core.md#v2ray-api) | Address the V2Ray (gRPC) stats API listens on, e.g. 127.0.0.1:8080. |
| `experimental.v2ray_api.stats.inbounds` | [Inbounds](core.md#v2ray-api) | Select inbounds to track with individual traffic counters. |
| `experimental.v2ray_api.stats.outbounds` | [Outbounds](core.md#v2ray-api) | Select outbounds to track with individual traffic counters. |
| `experimental.v2ray_api.stats.users` | [Clients](core.md#v2ray-api) | Select the clients whose statistics will be exposed through the V2Ray API. |
| `experimental.v2ray_api.stats.enabled` | [Enable Statistics](core.md#v2ray-api) | Collect traffic counters for the selected connections and clients. |
| `experimental.cache_file.store_warp_config` | [Keep WARP profile](core.md#what-survives-a-restart) | Reuse the saved WARP profile after a restart. Restrict access to the cache file. |
| `experimental.cache_file.store_masque_config` | [Keep MASQUE profile](core.md#what-survives-a-restart) | Reuse the saved MASQUE profile after a restart. The cache file can contain credentials. |
| `experimental.cache_file.store_subscriptions` | [Keep remote subscriptions](core.md#what-survives-a-restart) | Cache data from remote providers on disk. This may include server addresses and credentials. |
