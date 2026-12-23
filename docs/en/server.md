# Server startup settings

[All topics](../INSTRUCTIONS-EN.md) · [Panel settings](fields.md) · [Core options](options.md) · [Glossary](glossary.md)

Set these options in the environment of the process that runs S-UI. Changing a variable in an unrelated terminal will not change a running service. Keep a server console open when changing the database location, keys or listener.

## First sign-in and database location

On a fresh installation, check the installer output or the service log for the first administrator password file. Sign in locally, change the password and remove the temporary file. If a familiar server suddenly asks for first-time setup, stop and check the data directory and volumes before creating new records.

| Variable | Purpose |
| --- | --- |
| `SUI_DB_FOLDER` | Database directory, without the file name. The default is `db` beside the executable. The usual Linux database path is `/usr/local/s-ui/db/s-ui.db`. |
| `SUI_DB_MAX_OPEN_CONNS` | Maximum open database connections. Start with 8. A larger pool cannot make SQLite perform simultaneous writes. |
| `SUI_DB_MAX_IDLE_CONNS` | Idle connections to keep, normally 4. Zero disables the reserve. This number cannot exceed the open connection limit. |
| `SUI_BIN_FOLDER` | Directory containing the old `config.json` for migration. The default is `bin`. The embedded core version comes with the panel. |
| `SUI_LANG` | Installer and terminal menu language, `ru`, `en` or `zh`. Choose the web interface language separately. |

## Keys to keep when moving a server

The systemd installer uses the restricted file `/etc/s-ui/secretbox.env`. Also check any service overrides or container secrets you supplied. Keep keys in protected storage separate from the database. Do not paste them into screenshots or issue reports.

- `SUI_SECRETBOX_KEY` protects stored credentials such as integration tokens. It is a random 32-byte key encoded in Base64. Once settings have been migrated to this key, you need it to read them on the new host.
- `SUI_COOKIE_KEY` protects browser sessions. Each Base64 value must decode to at least 32 bytes. For a planned rotation, put the new key first in a comma-separated list. The remaining keys can still verify existing sessions. Removing old keys may sign people out.
- `AWG_KEY_ENC` protects AmneziaWG device secrets. Keep the original 32-byte Base64-encoded key to access existing device data.
- `SUI_SECRETBOX_ENV_FILE` tells the service where to read or create the AWG key entry if the environment lacks it. The usual Linux path is `/etc/s-ui/secretbox.env`. On Windows choose a file the service can access or supply the key through the service environment.

Installations without external settings or session keys can use the database secret for compatibility. The old name `SUI_SECRET` does not supply the keys above. Keep the [encrypted backup passphrase](telegram.md#encrypted-database-backups) separately too.

## Record the client address

Without `SUI_TRUSTED_PROXIES` S-UI uses the address of the direct connection. Behind a proxy this can make all visitors share one rate limit. Identify the addresses from which the proxy actually connects to S-UI. List only those addresses or their CIDRs, separated by commas. Configure the proxy to replace untrusted forwarding headers and supply `X-Forwarded-For` and `X-Forwarded-Proto`. S-UI walks the address chain from the right until it finds an untrusted address.

### A systemd example

For a proxy on IPv4 loopback, run `sudo systemctl edit s-ui` and add the following service override.

```ini
[Service]
Environment="SUI_TRUSTED_PROXIES=127.0.0.1"
Environment="SUI_LOG_LEVEL=info"
```

Reload the service settings at a time when you can interrupt connections. Test a login through the proxy and compare the address in the audit log with the expected visitor address.

```sh
sudo systemctl daemon-reload
sudo systemctl restart s-ui
sudo systemctl status s-ui
sudo journalctl -u s-ui -n 50 --no-pager
```

`SUI_FORCE_COOKIE_SECURE=true` requires HTTPS for the cookie. An actual HTTPS connection or an HTTPS `webURI` can also enable a secure cookie. Check the external address if sign-in loops.

## Logging, networking and checks

| Variable | When to use it |
| --- | --- |
| `SUI_LOG_LEVEL` | Panel log level, normally `info`. Choose `debug`, `warn` or `error` as needed. [Core logging](core.md#logging-and-time) is separate. |
| `SUI_DEBUG=true` | Temporarily enable debug mode. Remove it after diagnosis to limit detailed logs. |
| `SUI_SIGHUP_TIMEOUT_SECONDS` | Delay the reload signal after a database replacement by 1–60 seconds. The default is 3. Consider it if the connection closes before the reply arrives. |
| `SUI_ALLOW_PRIVATE_SUB_URLS=true` | Allow the subscription downloader to reach internal destinations. Keep the default restriction unless you control and require that source. |
| `SUI_NODE_PROBE_URL` | A trusted HTTPS endpoint returning 2xx for the [Master connection check](nodes.md#check-a-connection). |
| `SUI_NODE_PROBE_CA_FILE` | Path to the trusted CA certificate for a private check endpoint. |
| `SUI_NODE_PROBE_LOOPBACK=1` | Allow local test addresses for an isolated node check. Leave it off when testing reachability between actual servers. |
| `SUI_ACME_DIR_URL` | Override the ACME directory when testing IP certificate issuance. Leave it unset for regular use. |

## Docker

The [Compose example](../../docker-compose.yml) uses host networking on Linux. The panel, subscriptions and inbounds occupy ports on the host. Pick an image for Linux AMD64 or ARM64. The release archives cover additional architectures.

- `SUI_IMAGE` selects the tagged image. Keep existing volumes and the Compose project name when upgrading.
- `SUI_HEALTHCHECK_URL` defaults to `http://127.0.0.1:2095/app/login`. Update it when you change the port, scheme or path. Check that the container can reach the login page using this URL.
- `SUI_MIGRATE_ONLY=1` runs the database migration and exits. Remove it to start the panel.
- The example mounts `s-ui-db` at `/app/db`, `s-ui-certs` at `/app/cert` and `s-ui-logs` at `/app/logs`. The service runs as an unprivileged user. Check access to mounted files and provide a persistent AWG key or a writable, persistent key file.

If a container starts empty after an update, compare the volume names and mounts with the previous container. Leave the old volume intact while you investigate.

## Maintenance commands

Run `./sui -v` to see both versions and `./sui -h` for available commands. `./sui uri` and `./sui setting -show` help recover a lost address. For administrator recovery, see [Recover access](maintenance.md#recover-access).

Use `./sui ip-cert status` to inspect issuance. The `issue`, `renew` and `disable` actions change the certificate setup. Back up first. `./sui migrate` updates the database, `./sui import-xui` handles a 3x-ui import, and `./sui decrypt-backup` creates a plain database from an encrypted backup. Check the source and destination before running them.
