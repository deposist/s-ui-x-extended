# Client bot, plans and payments

[All topics](../INSTRUCTIONS-EN.md) · [Panel settings](fields.md) · [Core options](options.md) · [Glossary](glossary.md)

Use the client bot to give customers their own subscription links and manage orders. Administrator alerts and database backups belong to the [administrator bot](telegram.md). Use a different token for each bot so they do not compete for messages.

Check the [Telegram rules for digital goods and services](https://core.telegram.org/bots/payments-stars) before enabling purchases inside Telegram. For a digital service sold inside Telegram, use Stars. The panel’s other payment integrations have separate requirements.

## Connect an existing client

1. Enter the client bot’s BotFather token in `paidSubBotToken` and enable `paidSubEnabled`. `paidSubBotPollSeconds` sets how long a request waits for a message, from 1 to 50 seconds. Start with the default of 25.
2. Select `paidSubTransportMode`. In proxy mode an empty `paidSubProxyURL` means direct access. For a proxy, supply an HTTP, HTTPS or SOCKS5 URL, then enter `paidSubProxyUsername` and `paidSubProxyPassword` separately. In outbound mode select a working `paidSubOutboundTag`. The core must be running for that route.
3. Save. In **Bindings**, associate the client with the owner’s numeric Telegram ID. Check the ID twice. This account will receive the client’s links and QR codes.
4. Send `/start` from that Telegram account. Check `/links` or `/sub`, `/qr` and `/stats` or `/usage`. Use `/help` for the commands available to this account.

Unbinding removes the Telegram connection and leaves the client record intact. If you gave the wrong person access, [replace the exposed link and credentials](subscriptions.md#if-a-link-leaks).

## Offer three days and 2 GB

Pick the inbounds in `paidSubAutoInbounds` before switching on `paidSubAutoRegister`. Every newly registered user will get access to those inbounds. Choose at least one that works. Set `paidSubTrialDays` to `3` and `paidSubTrialVolumeGB` to `2`. The trial starts at registration. Zero days removes the deadline and zero volume removes the traffic limit. Setting both to zero gives an unlimited trial.

Set `paidSubMaxClients` to cap the number of bindings. Zero removes that cap. By contrast, zero in `paidSubStartRateLimitPerMin` blocks registration. Set a positive number for permitted attempts per user per minute. Test `/start` from an unbound account and check the new record’s access, expiry and traffic.

## What a purchase changes

Create a plan with a descriptive name, enable it and choose a sort order. Smaller numbers appear first. For a 30-day, 20 GB plan, enter `30` days and `20` GB. Check the result on a test account before announcing the plan.

| Setting | Result |
| --- | --- |
| Days to add | Five days remaining plus 30 becomes 35. If access expired or had no end date, the new period starts at payment. Zero leaves the date alone. |
| Traffic to add | A positive purchase adds to the allowance, moves current usage to cumulative counters and begins a fresh period. Zero leaves traffic unchanged. |
| AWG device limit | A positive value up to 100 sets the device allowance for that order. Zero adds no purchase-specific limit. Check the most recent paid, unrefunded order. |
| Price | `paidSubCurrency` supplies the default for new plans. Existing plans keep their currency. A zero price hides that payment option. |
| Stars | Enable `paidSubStarsEnabled` and set a positive whole-number Stars price. Stars use XTR and require no payment provider token. |

## Payment methods and order expiry

`paidSubOrderTTLMinutes` allows 1–1440 minutes for payment. After an order expires, check its payment status before creating a replacement.

| Method | Fields and checks |
| --- | --- |
| YooKassa | `paidSubYooKassaEnabled` and `paidSubYooKassaToken`. Use the provider token supplied through BotFather for this integration. |
| Stripe | `paidSubStripeEnabled` and `paidSubStripeToken`. Check that the token belongs to the intended provider and environment. |
| PayMaster | `paidSubPayMasterEnabled` and `paidSubPayMasterToken`. These invoice methods also require a positive monetary price. |
| CryptoBot | `paidSubCryptoBotEnabled` and `paidSubCryptoBotToken`. Use the Crypto Pay app token to create and check invoices. The upgrade restores missing references in older orders. |
| External page | `paidSubExternalEnabled` and `paidSubExternalUrlTemplate`. The customer’s **I paid** action requests a manual check. Confirm the payment before crediting the account. |

In the external page path or query, placeholders can include `{orderId}`, `{clientId}`, `{tariffId}`, `{amount}`, `{currency}` and `{key}`. The amount is in minor units, so 9.99 in a two-decimal currency becomes `999`. The operation key helps identify retries.

## Orders and refunds

Look up the order by client, time and ID. Compare the payment method, amount and external record. While the order is `invoice_creating`, wait for the invoice. A `pending` order awaits confirmation. A `recoverable` CryptoBot invoice is checked again. For `failed` or `expired`, verify whether the customer was charged before retrying. Once `paid`, check access and quota on the client record.

A manual Stars refund asks Telegram to return the Stars. Choose whether to revoke the days and traffic in the confirmation dialog. `paidSubRefundRevoke` applies to Stars refunds the customer requests through the bot. Check that option separately.

Revoking a 30-day, 20 GB order deducts the granted days and allowance. It does not erase recorded usage. Check the remaining access and AWG device limit afterwards. For other payment methods the panel records the refund status. Complete and verify the money transfer with the provider too.

## Greeting and messages

`paidSubGreeting` is what a bound client sees after `/start`. Leave it blank to use the default greeting. Preview a message using your own account and check its links and recipient list before sending a broadcast. Keep access credentials out of announcements.
