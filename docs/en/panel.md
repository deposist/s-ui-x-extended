# Panel, sign-in and administrators

[All topics](../INSTRUCTIONS-EN.md) · [Panel settings](fields.md) · [Core options](options.md) · [Glossary](glossary.md)

## Where the panel listens

Suppose you want to open `https://panel.example.org/app/`. First decide which program will accept connections from the internet. If a reverse proxy already handles HTTPS, let it forward requests to S-UI over a local connection. If S-UI accepts HTTPS itself, give it the certificate and private key.

| Setting | What to enter |
| --- | --- |
| `webListen` and `webPort` | A local address and a free port. Port `2095` is the default. Use `127.0.0.1` for a proxy on the same host. An empty address accepts connections on all interfaces. |
| `webPath` | The path after the host and port, normally `/app/`. Include it when you sign in. |
| `webDomain` | The host name S-UI will accept. Filling this in can prevent you from signing in by IP. Test the domain first. |
| `webURI` | The full address the browser uses, including the path. An HTTPS address also affects how the browser sends the login cookie. |
| `webCertFile` and `webKeyFile` | Paths on the server to the certificate chain and matching private key in PEM format. Clear both when the panel itself serves HTTP. |
| `sessionMaxAge` | Sign-in duration in minutes. Zero leaves the end of the session to the browser. |
| `trafficAge` | Days to retain traffic statistics. The default is 30. Restart the panel after changing it. |
| `timeLocation` | A time zone such as `Europe/London`. Check it before scheduling reports and backups. |

Keep your server console open. Record the new address, save, restart if prompted and test in a private browser window. If you lose the sign-in page, check the [recovery steps](maintenance.md#recover-access).

## Behind a reverse proxy

For a proxy on the same machine, try `http://127.0.0.1:2095/app/` from the server. Then try the public address from another device. If the first opens and the second returns 404, compare the paths at both ends. Forward the original host, path, query, scheme and WebSocket upgrade headers. A container has its own loopback address unless it shares the host network.

Use [trusted proxy settings](server.md#record-the-client-address) when S-UI should recognize the original visitor. Confirm the client address in the panel. Requests for the subscription server go to [its own listener](subscriptions.md#subscription-server-address).

## Session security and history

- Enable `forceCookieSecure` once every sign-in uses HTTPS. A browser will withhold a secure cookie on plain HTTP. If sign-in succeeds and immediately returns to the login page, check this setting and the public URL.
- `sessionSameSiteStrict` limits when a browser sends the cookie after a link from another site. A user following a bookmark or an external link may have to sign in again.
- `ipShowRaw` stores actual client IP addresses. Leave it off when a hash is enough to distinguish addresses. Turning it off does not erase earlier records.
- `auditRetentionDays` and `ipHistoryRetentionDays` control cleanup of administrator actions and client IP history. Zero turns off automatic deletion. A longer IP history affects how many distinct addresses the [client limit](clients.md#one-phone-several-addresses) can count.
- `observabilityMemoryCapMB` sets aside 1–1024 MB for monitoring history. It does not cap memory for the whole process.

## A certificate for a public IP

Use this when people open the panel by public IP and S-UI terminates TLS. For a domain, see [TLS and certificates](tls.md). If another server handles HTTPS, install its certificate there.

1. Enter the bare public IPv4 or IPv6 address in `ipCertTargetIP`. Leave off the port and IPv6 brackets. `ipCertEmail` is an optional contact address.
2. The certificate authority starts [HTTP-01 validation](https://letsencrypt.org/docs/challenge-types/#http-01-challenge) on public TCP port 80. If the local `ipCertChallengePort` is `8080`, route public port 80 to it.
3. Choose `ipCertApplyTarget`. The panel target replaces the panel certificate paths and restarts S-UI. A TLS profile affects every inbound using that profile. The subscription listener has its own certificate settings.
4. Turn on `ipCertEnabled` and save. Open the HTTPS address and inspect the certificate’s address and expiry date. A saved form alone does not confirm issuance.

S-UI checks every 12 hours. It requests a certificate when one is missing, the address changes or fewer than 72 hours remain.

## Give a colleague or an application access

Create a separate administrator account for a colleague. Enter their new credentials and your current password to confirm. Removing an administrator also removes that account’s API tokens.

For an application, create an API token with an expiry and the narrowest scope it needs. Choose `read` for reading data, `observability` for monitoring, `write` for permitted changes or `admin` for full administration. Check the proposed scope before saving. A lifetime of zero means no expiry. Copy the token when you create it. If it leaks, revoke it and give the application a replacement.
