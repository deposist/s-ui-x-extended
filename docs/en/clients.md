# Clients, limits and devices

[All topics](../INSTRUCTIONS-EN.md) · [Panel settings](fields.md) · [Core options](options.md) · [Glossary](glossary.md)

A client is the record that ties a person’s credentials to inbounds, limits and a subscription. An administrator signs in to the panel. A client normally receives a link and never needs an administrator password.

## Create an account

In **Proxy → Clients**, add an enabled client with a unique name. Select at least one compatible [inbound](connections.md). Check the generated credentials on the protocol tab and save. Send a [subscription link](subscriptions.md#which-link-to-send) in a format the app can import. Open a site through the connection and check the traffic counter.

Use one account per person when their quotas or deadlines differ. If someone needs two locations, assign both inbounds to the same account. Use [Nodes](nodes.md) for a second server. A label or group helps you find the record later. It grants no access on its own.

## Give someone 30 days

Choose the start and reset modes before entering a period. Switching modes can reset the number of days in the form.

| What you promised | How to set it up | How to check |
| --- | --- | --- |
| Access until a fixed date | Disable delayed start and automatic reset. Set the expiry date. | A person who starts next week has less time left. |
| 30 days from first use | Enable delayed start, keep automatic reset off and enter `30` days. | The expiry appears after the first recorded traffic. |
| 100 GB every 30 days | Set a 100 GB limit, turn on automatic reset and enter `30` days. | Check the next reset. A 30-day period can drift relative to a calendar month. |
| Start the quota cycle on first use | Enable both options, then enter the quota and reset period. | Check the next reset after the first transfer. Set a separate end date if access must eventually stop. |

Downloading a subscription or displaying its QR code does not start the proxy traffic counter. Allow time for statistics to refresh after the first request.

Reset usage only when you want to give back the volume already consumed. A scheduled quota reset can re-enable a local account. To suspend access for longer, review automatic reset and assignments on other servers as well.

## One phone, several addresses

A phone can use the home router’s address in the morning and a mobile network address later. Several devices behind the same router can also share one address. The IP count includes retained history, so it cannot tell you how many phones are online right now.

1. Start in `monitor` mode. Review first and last use over a few typical days.
2. Check [IP retention](panel.md#session-security-and-history) and compare the history with the networks the person uses. Remove stale entries only after checking them.
3. Choose `enforce` and a positive limit to refuse new connections over the limit. Existing sessions can keep working. A missing source address can also prevent a new connection in this mode.

If you suspect a leaked profile, replace the relevant access credentials and review the subscription secret. Merely removing an address from history lets it appear again.

## Speed and connection count

A traffic quota controls total volume. A speed limit controls transfer rate. A connection limit counts simultaneous flows, and a single browser can open many of them. Use a shared speed setting or separate download and upload values. Zero removes the speed or connection limit.

If a website loads but a large download stalls, check volume remaining, transfer rate and current connection count separately. Each [paired server](nodes.md) enforces its own limits. A two-address allowance on each of two servers is not a two-address limit across the whole group.

## Credentials and links

A protocol can use a UUID, password, key or a combination. Check the fields on the tab for the selected inbound. With Snell, keep per-client keys distinct. Shared-key mode is for a listener without assigned clients. Disabling the last managed client does not open that listener to anyone who knows the old shared key.

A single connection link is a snapshot. A subscription lets the app fetch later changes. Refresh the app after editing a port, TLS name or password. If a copied connection still works after you replace a subscription URL, see [what to revoke](subscriptions.md#if-a-link-leaks).

## Edit several clients

Filter the list first. Search, sorting and filters apply to the whole list, even when only one page is visible. Check whether the selection contains the current page or all matching records. Open the bulk editor, change only the intended values and check the count before saving. If the request fails, inspect the error and reload the records before retrying. Check one changed account and one outside the selection.
