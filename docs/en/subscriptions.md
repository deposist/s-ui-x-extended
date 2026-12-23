# Subscriptions and app profiles

[All topics](../INSTRUCTIONS-EN.md) · [Panel settings](fields.md) · [Core options](options.md) · [Glossary](glossary.md)

A subscription is a personal URL the app can refresh. It tells the app which connections are available. The app then contacts an inbound on the address and port in the chosen profile. To load servers from someone else’s subscription into S-UI, use a [Subscription outbound](outbounds.md#use-a-providers-subscription).

## Which link to send

Open the client record and copy the link for their app. Treat the entire URL and its QR code as credentials. The examples below use a placeholder. Always send the actual URL copied from the panel.

| App expects | Example | What to check |
| --- | --- | --- |
| A list of connection links | `https://profiles.example.org/sub/<secret>` | Some apps expect a Base64 list. Others read plain links. |
| A sing-box profile | `https://profiles.example.org/sub/<secret>?format=json` | The app needs support for the protocols and options in the JSON. |
| Clash or Mihomo | `https://profiles.example.org/sub/<secret>?format=clash` | Only connections representable in the exported YAML will appear. |

The path can also select a format, as in `/sub/json/<secret>` or `/sub/clash/<secret>`. The path wins over the query, followed by the HTTP `Accept` header. Without a format, a client whose user agent starts with `Clash` receives YAML. Other clients receive links. A disabled format returns 404.

For Snell, SSH, Mieru, TrustTunnel or Sudoku, start with JSON and a client that implements that extension. For MTProxy, use its Telegram link. An app can support a protocol and still lack a particular transport.

## Subscription server address

Suppose the public address is `https://profiles.example.org/sub/` and a reverse proxy runs alongside S-UI. Listen on `127.0.0.1` with `subListen` and choose an unused `subPort`, normally `2096`. Forward requests to this listener. Keep the path and query. Using the administrator port here may return an HTML sign-in page.

| Field | How to use it |
| --- | --- |
| `subPath`, `subJsonPath`, `subClashPath` | Separate paths for links, JSON and YAML. The defaults are `/sub/`, `/json/` and `/clash/`. Keep them distinct. |
| `subDomain` | Accept only this host name. Leave it empty if the listener must accept several names. |
| `subURI` | Public URL including the base path, without a client secret. Set it when the public host or port differs from the listener. |
| `subJsonURI` and `subClashURI` | Separate public addresses for the two formats. Leave them blank to add a format query to the main URL. |
| `subCertFile` and `subKeyFile` | Matching PEM chain and private key on the server when S-UI itself serves HTTPS. The panel’s own certificate settings are separate. |

After changing an address, copy the new URL and test from outside the server. If `?format=json` works and `/json/` returns 404, check which paths your proxy forwards.

## Who can download a profile

Keep `subSecretRequired` on. Turning it off during a migration allows a person who knows a client name to fetch that client’s subscription. Check that everyone has their secret URL before ending a migration.

- `subLinkEnable`, `subJsonEnable` and `subClashEnable` control which downloads exist. `subEncode` applies Base64 to the link list. Anyone with the list can decode it.
- `subRateLimitPerIP` limits requests per minute from one address. The default is 60. If users behind a proxy all hit the limit at once, check [client IP forwarding](server.md#record-the-client-address).
- `subUpdates` suggests a refresh interval in hours. The default is 12, but the app may have its own schedule. Use a manual refresh when testing.
- `subTitle`, `subSupportUrl`, `subProfileUrl` and `subAnnounce` supply a title, help link, profile page and notice for apps that display them. `subShowInfo` adds remaining time and traffic to connection names. `subNameInRemark` adds the client’s name. Consider who can see the phone screen.

### If a link leaks

Replace the subscription secret, send the new URL privately and check that the old URL fails. Existing downloaded profiles can still contain valid passwords and UUIDs. If a profile leaked too, replace its protocol credentials and revoke affected devices. Test the old and new connections separately.

## JSON profiles

Select only the sections the receiving app needs in `subJsonExt`. These settings run on the client device. A direct rule on the phone can bypass the server entirely. For example, `subJsonDirectRules` uses `geoip-private` and `geosite-private` to keep local destinations such as a home printer on the local network. Check that the app can download the rule sets.

Set DNS and logging for the app separately from [server DNS](dns.md). `subJsonFragment` accepts a JSON object and `subJsonNoises` an array for supported VLESS, VMess and Trojan clients. Leave them blank if the app does not understand them. Use `subJsonMux` only when both ends support SMUX. Change one section at a time and re-import the profile if the app rejects it.

## Clash profiles

Use `subClashExt` to choose which YAML sections to include. If the app already sets local ports, DNS or mode, first try the profile without those overrides. Check the selected group, the names of its members and the last matching rule. Compare a missing item with the same client’s JSON profile. V2Ray QUIC, for example, cannot be exported as a plain TCP connection without changing its behavior.

## A connection is missing

Check that the account is enabled, its quota and expiry are valid, and it is assigned to the inbound. Check the public address and the app’s format. For a [paired node](nodes.md), look at the assignment status and access deadline. If the profile downloads and the connection fails, test the inbound port, certificate name and credentials. Changing the subscription URL alone will not fix those.
