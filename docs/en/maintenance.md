# Maintenance and troubleshooting

[All topics](../INSTRUCTIONS-EN.md) · [Panel settings](fields.md) · [Core options](options.md) · [Glossary](glossary.md)

Open **System → Settings → Maintenance**. If you cannot reach the panel, start with [Recover access](#recover-access).

## Save a backup

Use **Backup & Restore** to download the S-UI database when you need to move the panel, preserve client records or prepare for an upgrade. A sing-box configuration export shows what the core will run. It cannot restore the administrators, billing records or all panel settings.

1. Decide whether you need history as well as current records. Read the exclusion list carefully. Checked items are omitted.
2. For an encrypted backup, keep the passphrase with your recovery materials. Opening the file later requires the passphrase used at creation. For a plain database, limit file access as you would for a password store.
3. Save certificate files, external rule files and the original [server keys](server.md#keys-to-keep-when-moving-a-server). Back up each paired panel separately.
4. Test a restore away from the live panel and record the version that produced the file.

## Restore a database

Restoring replaces the destination’s data. Download a fresh copy of the destination first. For a rehearsal, use a separate data directory with compatible keys and the same version. Isolate that copy from production bots and paired nodes to avoid duplicate messages or changes.

Choose an S-UI database in **Restore backup**. Selecting a plain database starts the upload. For an encrypted file, supply the original passphrase and confirm the restore. Wait for the service to reload. The sign-in address and credentials now come from the restored database. Use `./sui uri` if the old URL stops working.

Compare client counts, limits, inbounds, certificates, node assignments and core status. Refresh a test subscription, then try a connection. Only one instance should handle production integrations. If the panel identifies a 3x-ui database, use the import wizard instead.

## Move from 3x-ui

Make a consistent copy of the source database. Keep the source running independently until you have checked the result. Open the migration wizard and review the plan. Inspect unsupported records, conflicting tags, occupied ports and the administrator account policy. Decide how conflicts should be handled before applying changes.

### Preview an import from the console

For a review from the console, use the following dry run with your own source and report paths.

```sh
./sui import-xui --src /srv/import/x-ui.db --dry-run --strategy skip --report /srv/import/preview.json
```

Keep the report private. Compare the planned counts with the source and check how each transport and TLS setting maps to the destination. After applying, test several clients with different protocols. Avoid running both instances on the same listening ports. If you need to undo the import, use the migration rollback while it is available or restore the S-UI copy you made first.

## Update the panel

Select `updateChannel`. **Main** checks stable releases and **Beta** includes prereleases. Changing the channel checks availability. Review the release notes and choose when to install. Re-enter your password if asked. A restart interrupts active connections.

The updater checks the downloaded binary against the release checksum. A failed download or verification needs investigation before you retry. If the new binary repeatedly fails to start, the updater can restore the earlier binary. That recovery is separate from restoring the pre-upgrade database. Keep both.

For containers, change the image tag in your existing [Compose setup](server.md#docker) and recreate the service with its current volumes. On paired installations, upgrade both panels and check the link status on Master.

## Find the cause of a failure

Run **Config Doctor** under **Maintenance** to check the current configuration. For one person, open **Diagnose** in the client list. The default outbound check uses `https://www.gstatic.com/generate_204`. If that site is unreachable, you can still see the client's expiry, limits and assigned inbounds. To test a different site, enter a public HTTPS URL. Clear the field to use the default again.

| Symptom | First check | Next check |
| --- | --- | --- |
| The sign-in page will not open | Run `./sui uri` and check the service status. | Compare listener, path, domain, reverse proxy and certificate. |
| Login immediately returns to the form | Check HTTPS and the secure cookie setting. | Try a private window and inspect the public address and forwarded scheme. |
| Settings were saved but could not be applied | Find the first core error and the tag it names. | Edit that record. Look for a missing reference, unsupported option, occupied port or unreadable file. Avoid creating a duplicate. |
| A subscription returns 404 | Check the format switch, secret and path. | Try the main path with `?format=json` and check proxy forwarding. |
| A subscription returns 429 | Check the request rate and the address recorded by the panel. | Check the refresh schedule and trusted proxy list. |
| The profile imports but sites do not load | Compare inbound address, port, credentials, TLS name and transport with the app. | Check usage, expiry, DNS and the route applied to a specific request. |
| A remote link is missing | Open the node status and client diagnostics. | Verify the public host, assignment confirmation, protocol and lease. |
| A restored integration stops working | Check the original external keys, certificate paths and file ownership. | Confirm the bot or provider is served by only one instance. |

For a systemd installation, inspect `sudo journalctl -u s-ui -n 100 --no-pager`. For Docker, use `docker compose logs --tail=100 s-ui`. Remove credentials, personal URLs and identifiable client data before sharing log excerpts.

## Recover access

### Find the address or administrator name

Use the console of the server running S-UI and the same database environment as the service. From its installation directory, inspect the current address and administrators.

```sh
./sui uri
./sui setting -show
./sui admin -show
```

The last command shows the first administrator's name. The old password cannot be displayed. If you need to reset that account, use `./sui admin -h` to check the options for your version in a private console. Keep passwords out of shared history and support messages. If the command shows an unfamiliar database or an empty list, check the service's database directory before changing anything.

### Correct a port or path

If you accidentally changed the listener path or port, first check that port 2095 is free. The example below resets those two values. It leaves the domain restriction, address, reverse proxy and certificate settings in place.

```sh
./sui setting -port 2095 -path /app/
```

Restart the service and try the corrected URL.

### The domain or certificate is unavailable

Check where the domain points, when the certificate expires and whether the service can read its files. If a reverse proxy terminates HTTPS, check the certificate at that proxy. Restore the last working files or correct the DNS record, then test from outside the server. A port change alone leaves the domain and certificate restrictions in place.
