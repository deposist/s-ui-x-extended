# Nodes, Master and Slave

[All topics](../INSTRUCTIONS-EN.md) · [Panel settings](fields.md) · [Core options](options.md) · [Glossary](glossary.md)

Use **Nodes** to offer a second server in an existing client’s subscription. Master owns the client records and assignments. Slave runs the inbounds and applies the assigned access locally. Pairing two panels and adding a server to a [core manager](services.md#manage-core-nodes) are separate workflows. Nodes is still a beta feature.

## Pair two panels

1. Update and back up both panels. Check that Slave can open the full HTTPS address of Master, including the panel path. The server must present the complete certificate chain. Keep the clocks on both servers correct.
2. Open **Nodes** on the panel where you manage clients. Choose **Use this panel as Master** and create a pairing code. Copy the invitation privately. It works once and expires after ten minutes.
3. On the second panel, paste the invitation, select **Read invitation** and check the address. For manual entry, supply the code and full URL, such as `https://panel.example.org/app/`. Choose **Pair as Slave**.
4. Create or select an inbound on Slave. For a first check, try VLESS over TCP with a [TLS profile](tls.md). Make sure the public port is reachable.
5. Set **Address for clients** to the second server’s domain or IP, for example `east.example.org`. Omit the scheme, path and port. The inbound supplies its port.
6. Return to Master. Wait for the first exchange. Check the node’s last contact and reported inbounds before assigning anyone.

If Master opens on your laptop but Slave reports a certificate error, check the chain from Slave. Your laptop may already have a missing intermediate certificate. Also compare the panel path and proxy routing.

## Add a second location for one client

Open **Clients** on the node row in Master. Choose an inbound, find the client and select **Add**. Review the preview before applying the assignment. Wait for confirmation, look for **Link published** in client diagnostics, then refresh the app.

For a bulk change, choose the page, group or all matching results. Check the affected and skipped counts. If another operator changes assignments, reopen the preview. Removing a client from one node leaves the other assignments in place.

Each server counts IP addresses, speed, simultaneous connections, traffic and expiry locally. A client with two allowed IP addresses on each server can use different addresses on each. Check the usage, remaining quota and report time for the server in question. Both panels and the selected format must support the protocol and any delayed start or automatic quota reset policy.

## The node is online but a link is missing

| Status or symptom | What to check |
| --- | --- |
| No public address | Save a client-facing domain or IP on Slave. The administrator URL is a different address. |
| Inbound unavailable | Check that the inbound still exists, the build supports it, the core is running and the port is free. |
| Incompatible policy | Compare the client’s limits with the protocol and both panel versions. Review the effect before changing a restriction. |
| Waiting for confirmation | Check the last request and the apply error on Slave. Adding the same assignment again will not restore contact. |
| Access expired | Restore communication with Master, compare the clocks and wait for a renewed deadline. |
| Disabled or disconnecting | Check whether the node was suspended or an unlink operation is pending. |
| Link published but absent in the app | Compare [subscription formats](subscriptions.md#a-connection-is-missing) and refresh the profile. |

Updated Slaves close managed connections if the five-minute access lease expires without renewal. If several servers fail together, check the HTTPS route to Master. Overview shows incidents and [Telegram](telegram.md#alerts-and-a-morning-report) can notify you.

## Check a connection

For a published VLESS TCP inbound, set `SUI_NODE_PROBE_URL` on Master to a trusted HTTPS endpoint that returns a 2xx status without a login. With a private CA, provide `SUI_NODE_PROBE_CA_FILE`. Choose the inbound on Master and click **Check connection**.

S-UI briefly reloads that inbound to add and remove a temporary account. If the proxy connection fails, check the public address, port and VLESS settings. A certificate error can refer to the check website itself. An unexpected HTTPS status means the destination answered, but the check did not get 2xx. A successful probe confirms the tested path. A particular client may still have an expired quota or an old profile.

## Add a node manually

Use **Add manually** for a server registered with the core’s manager. Enter its name, enabled state, client address and inbounds. Pick limiters available on that server. If the manager is unavailable, check the build and the active manager service. Normal Master and Slave panel synchronization can continue independently.

## Disconnect a server

While Slave is reachable, disconnect it on Master and wait for confirmation. New subscriptions stop advertising its links. Refresh the apps. A forced disconnect removes links without that confirmation. Downloaded profiles can still be on devices. Check the lease deadline and unlink or disable access on the server itself if necessary, particularly with older Slaves.
