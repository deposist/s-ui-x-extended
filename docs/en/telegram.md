# Telegram for administrators

[All topics](../INSTRUCTIONS-EN.md) · [Panel settings](fields.md) · [Core options](options.md) · [Glossary](glossary.md)

The administrator bot sends alerts, reports and encrypted backups to a chat you choose. To give customers their own links or take orders, configure a separate [client bot](billing.md).

## Receive the first notification

1. Create a bot with BotFather. Enter its token in `telegramBotToken` and enable `telegramEnabled`. Use the pencil to replace a saved token. A masked value means the panel already has one.
2. Open the intended chat and send the bot `/start` or a message. Click **Detect** and check `telegramChatID`. It is the numeric user, group or chat ID. Check the recipient before enabling reports or backups.
3. Save and send a test message. Confirm it arrives in the intended chat. If another service also reads messages using this token, stop it or give S-UI its own bot.

## Choose a connection

Select `telegramTransportMode` based on how the server reaches Telegram.

| Situation | Configuration | What can go wrong |
| --- | --- | --- |
| The server already has access | Choose Proxy and leave `telegramProxyURL` empty for a direct connection. | Test from the server. The browser may be on another network. |
| An HTTP, HTTPS or SOCKS5 proxy is required | Enter the URL with its scheme, without credentials. Use `telegramProxyUsername` and `telegramProxyPassword` separately. | Verify the proxy address, port and account. |
| An existing outbound should carry the requests | Choose Outbound and set `telegramOutboundTag` to a working exit. | Alerts sent through the embedded core may stop when the core stops. |

If you rely on notifications during a core outage, test an independent connection first.

## Alerts and a morning report

Enable `telegramNotifyCpu` and choose `telegramCpuThreshold` for a CPU alert. Compare the threshold with a typical busy period before lowering it. Turn on `telegramNotifyNodes` for incidents reported in [Nodes](nodes.md). A successful test message confirms delivery. An alert also needs the corresponding event.

For a daily report, enable `telegramReport` and put `0 9 * * *` in `telegramReportCron`. An empty schedule disables timed reports. Check the panel’s [time zone](panel.md#where-the-panel-listens) if a message arrives several hours early.

### Read a schedule

The five positions are minute, hour, day of month, month and day of week. An asterisk allows every value in that position.

| Schedule | When it runs |
| --- | --- |
| `0 9 * * *` | Daily at 09:00 |
| `30 8 * * 1-5` | Weekdays at 08:30 |
| `0 3 * * 0` | Sundays at 03:00 |
| `0 */6 * * *` | At midnight, 06:00, noon and 18:00 |
| `*/15 * * * *` | At minutes 00, 15, 30 and 45 of each hour |

## Encrypted database backups

Set `telegramBackupPassphrase` first. Keep it separately from the backup and from Telegram. Each file requires the passphrase in use when that file was created. Changing it does not change older files.

Turn on `telegramBackupEnabled` and send a manual backup before configuring `telegramBackupCron`. In `telegramBackupExcludeTables` a checked item is **left out**. If the file is too large, consider excluding old history you do not need. Keep a complete backup elsewhere. `telegramBackupMaxSizeMB` sets the delivery limit from 1 to 50 MB, with a default of 45 MB. S-UI skips an oversized encrypted file.

### Test recovery

Download one file to a private directory. To test decryption without replacing the live database, use the server command below with the actual file name and a new output path.

```sh
./sui decrypt-backup --in s-ui-backup-20261220-030000Z.db.aes --out restored-check.db
```

Enter the passphrase when prompted. Protect the resulting database as you would the live database. For a full check, [restore it on an isolated instance](maintenance.md#restore-a-database). Confirm that the clients, assignments and settings you expect are present.

## No message arrived

Check the destination chat, send a test, then check the selected connection. If tests arrive but reports do not, check the switch, schedule and time zone. For a missing backup, inspect the log for size or encryption errors. Never include a bot token, database file or recovery passphrase in a screenshot of the problem.
