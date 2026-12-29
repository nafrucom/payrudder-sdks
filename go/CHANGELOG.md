# Changelog

All notable changes to the Payrudder Go SDK and to the `payrudder` command line (`cmd/payrudder`, in the same module). The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), the version numbers follow [Semantic Versioning](https://semver.org/).
The four SDKs and the command line share one version number and are released together.

## [Unreleased]

### Added
- Registering a webhook endpoint and creating a customer take an idempotency key: for 24 hours a repeat with the same key and body creates nothing.
- Webhook events for each step of a store order (`store_order.*`) and of an offer (`offer.*`), with their data types `StoreOrderEventData` and `OfferEventData`.
- Webhook events `invoice.payment_failed` (with `next_attempt_at`) and `e_invoice.issued`, `e_invoice.failed` and `e_invoice.cancelled` (`EInvoiceEventData`).
- A `customer` filter on the lists of store orders and of offers.
- `order_ref` on the data of `invoice.*` and `payment_link.*` events, and `link_id` on that of `invoice.*`.
- `direction` and `reversed_at` on bank entries and `reversed` on the result of a statement import: credits the bank took back.
- `also_paid` on the bank transfer of an invoice: payments of the same invoice another way.
- On store products `image_choices` (the photo of a choice) and `option_translations`; on the store's look `translations`; on store orders `discount_minor` and `awaits_transfer`; a `search` on the list of store orders and its status `transfer`.
- On a subscription read by its id `next_renewal_time` and `price_minor` (what one period costs); `hide_replaced` on the list of subscriptions leaves out the ones a plan change ended.

### Changed
- **Breaking:** customers: the list of customers takes a `page_size` up to 200 (was 500) and gives 50 when none is given (was 100). `block_time`, `blocked_until`, `tax_id_validated_at` and `decide_time` are always there, `null` when not set. A field the API does not know (`actor`, `external_id` in the body of a block) is refused with 400.
- **Breaking:** the `state` of a webhook delivery is `pending`, `delivered` or `failed`, the words the `state` filter takes (was `WEBHOOK_DELIVERY_STATE_PENDING` and so on).

## [0.2.2] - 2026-11-24

### Added
- Credit holds: `ReserveCredits` sets credits aside for work that has started, `CommitCreditHold` consumes what the work used (one ledger row per line, with its units) and gives the rest back, `ReleaseCreditHold` gives a hold back whole; `GetCreditHold` and `ListCreditHolds` read them. A hold that is not settled in time expires.
- `GetCreditBalance` answers `reserved` and `available` (balance less what holds set aside); a lot and a ledger entry may have the source `plan`, and a ledger entry names its `hold_id` and `units`.
- A plan version's `included_credits` and `credit_rollover_cap`.

## [0.2.0] - 2026-11-23

### Added
- `connect`: creates or updates a customer by your own id (an organisation with its signed-in member) and returns the link to its customer page.
- `access`: subscription, payment and limits in one check, with `allowed`, `reason` and `notices` to show in your app.
- The client's cache option: `access`, `record_usage`/`recordUsage` and `handle_webhook`/`handleWebhook` on the client go through a `PayrudderCache`, which gains `access` and an access TTL (default 5 s).

### Changed
- `PayrudderCache` also invalidates the customer on `invoice.paid`, `invoice.uncollectible` and `invoice.voided`.

## [0.1.0] - 2026-11-20

### Added
- A client for every operation of the tenant API (`/v1/*`): retries with backoff, typed errors, `iter.Seq2` pagination, a batching `Events.Ingest`, and webhook verification (`VerifyWebhook`, `ConstructEvent`). Standard library only; Go 1.23 or newer.
- `NewCache`: entitlement checks and the catalog kept in a store your instances share (`CacheStore`, three methods; `NewMemoryStore`, and a go-redis adapter in the README), invalidated by webhooks through `HandleWebhook`, with usage recorded through it counted into the cache. `Client.Environment` says whether the key is a test or a live one.
- The `payrudder` command line (`go install github.com/nafrucom/payrudder-sdks/go/cmd/payrudder`): `login`, `events send`, `events tail`, `webhooks listen`, `webhooks trigger ping`, `webhooks deliveries`, `webhooks list`, `customers list`, `invoices list`.
- `payrudder webhooks create`, `meters create`, `subscriptions create` and `plans publish -f version.json` (the file is the body of the publish request; an unknown field is refused before anything is sent). The three calls with no idempotency key and no unique key are not retried by the command.

### Security
- `payrudder login` writes the stored key to a new file with a random name (created exclusively, mode 0600) and renames it over `config.json`; it no longer writes through `config.json.tmp`, so a link planted at that name is not followed.
- The command line refuses to send a live key (`prk_live_`) over plain `http://` to any host but this machine (`localhost`, `127.0.0.1`, `::1`), at login and at every command; use `https://`.
