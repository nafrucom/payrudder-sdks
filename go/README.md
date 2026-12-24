# Payrudder Go SDK

Go client for the Payrudder tenant API (`/v1/*`, authenticated with an API key) and a verifier for webhook deliveries.
Standard library only; Go 1.23 or newer.

It covers the tenant API only: not `/admin/v1` (operator) and not `/app/v1` or `/auth` (console sessions).

## Install

```sh
go get github.com/nafrucom/payrudder-sdks/go
```

The import path is `github.com/nafrucom/payrudder-sdks/go`; the package is named
`payrudder`.

Runnable programs (send a usage event, create a customer, list invoices, verify a webhook) are in [`examples/`](examples/README.md).

## Quickstart

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	payrudder "github.com/nafrucom/payrudder-sdks/go"
)

func main() {
	// WithAPIKey and WithBaseURL default to $PAYRUDDER_API_KEY and $PAYRUDDER_BASE_URL
	// (then http://localhost:42800). A prk_test_ key acts on the sandbox, a prk_live_ key on the live tenant.
	client, err := payrudder.New(payrudder.WithAPIKey("prk_test_..."))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	cust, err := client.Customers.CreateCustomer(ctx, &payrudder.CreateCustomerRequest{
		ExternalID: "cus_42", Name: "Acme Ltd", Email: "billing@acme.example",
	})
	if err != nil {
		log.Fatal(err)
	}

	results, err := client.Events.Ingest(ctx, []payrudder.IncomingEvent{{
		CustomerExternalID: cust.ExternalID,
		MeterCode:          "ai_tokens",
		Quantity:           "1500",
		EventTime:          time.Now(),
		Properties:         map[string]string{"model": "gpt-x"},
	}})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(results[0].Status) // accepted | duplicate | rejected
}
```

### Client options

| Option | Default |
|---|---|
| `WithAPIKey(key)` | `$PAYRUDDER_API_KEY`, required |
| `WithBaseURL(url)` | `$PAYRUDDER_BASE_URL`, else `http://localhost:42800` |
| `WithTimeout(d)` | 30 s per attempt |
| `WithMaxRetries(n)` | 2 |
| `WithRetryBackoff(base, max)` | 500 ms, 8 s |
| `WithTransport(rt)` | `http.DefaultTransport`; any `http.RoundTripper`, handy in tests |
| `WithUserAgent(ua)` | `payrudder-go/<Version>` |

A `Client` is safe for concurrent use. Redirects are never followed, so the key cannot leak to another host.

### Methods

Each operation of `api/openapi/v1.yaml` under `/v1` is one method on a namespace named after the first path segment:
`client.Customers`, `client.Events`, `client.Invoices`, `client.Subscriptions`, `client.WebhookEndpoints`, ... The method
name is the `operationId` in PascalCase (`createCustomer` becomes `Customers.CreateCustomer`). Arguments are always

```
(ctx, path parameters..., request body, query parameters, ...RequestOption)
```

with the body and the query struct omitted when the operation has none, and both may be `nil`. Responses are typed
structs; CSV and file downloads return `[]byte`; operations without a body return only `error`.

Per call you can add `WithIdempotencyKey`, `WithRequestHeader`, `WithRequestTimeout` and `WithRequestMaxRetries`.

### Money, decimals and optional fields

- `*_minor` amounts and every `int64` travel as JSON **strings**. They are the type `payrudder.Int64`
  (`type Int64 int64`), read from a string or a number and written as a string, so no amount ever passes through a float.
  Convert with `int64(x)`.
- Usage quantities are `payrudder.Decimal` (a string such as `"1.250"`); the text is sent exactly as given.
- In request structs, optional numbers, booleans, times and objects are pointers so that `0` and `false` can be sent;
  use `payrudder.Ptr(25)`. Optional strings are plain strings and are left out when empty. Response structs use plain
  values; a field the server leaves out is the zero value (nullable fields are pointers).
- Response structs follow the spec's `required` lists: a field the API always sends is a plain value, a timestamp or nested object that is not set is `null`
  and therefore a pointer. A request object that is also a response has a twin without the server-filled fields (`AddressInput`, `CouponInput`, `PriceInput`,
  ...): pass the twin where you create or replace one, read the plain type back.
- `Subscriptions.CancelSubscription` always returns `{Subscription, CreditedMinor}`; `CreditedMinor` is `0` unless `credit_unused` credited something.
- Enumerations are plain strings; the allowed values are listed in the field comments.

## Errors

Every failure is a `*payrudder.Error`, found with `errors.As`:

```go
cust, err := client.Customers.GetCustomer(ctx, "cus_404")
var perr *payrudder.Error
if errors.As(err, &perr) {
	switch perr.Kind {
	case payrudder.KindNotFound:
		// no such customer
	case payrudder.KindRateLimit:
		time.Sleep(perr.RetryAfter) // the client already retried; this is what is left
	default:
		log.Printf("%v (status %d, key %q, request %s)", err, perr.Status, perr.Key, perr.RequestID)
	}
}
// Or by sentinel: errors.Is(err, payrudder.ErrNotFound)
```

An `Error` carries `Status`, `Code` (`INVALID_ARGUMENT`), `Key` (the stable, translatable key such as
`billing.credit_note.nothing_to_refund`: branch on this, not on `Message`), `Message`, `Details` (offending fields),
`RequestID` (envelope or `X-Request-Id`) and `RetryAfter`. The kinds, also available as `errors.Is` sentinels, are:

| Kind | Sentinel | HTTP |
|---|---|---|
| `KindAuthentication` | `ErrAuthentication` | 401 |
| `KindPermission` | `ErrPermission` | 403 |
| `KindNotFound` | `ErrNotFound` | 404 |
| `KindValidation` | `ErrValidation` | 400, 422 |
| `KindConflict` | `ErrConflict` | 409 |
| `KindRateLimit` | `ErrRateLimit` | 429 |
| `KindServer` | `ErrServer` | 5xx |
| `KindConnection` | `ErrConnection` | no answer: network failure or timeout (`Timeout` is true for a deadline; the cause is wrapped) |
| `KindAPI` | | any other status, such as 413 |

## Retries and idempotency

A failed call is repeated up to `maxRetries` times (default 2) with exponential backoff and jitter (500 ms doubling to
8 s):

- network errors and timeouts, `429` (the `Retry-After` seconds are used; more than 60 s is not waited for and comes back
  in `Error.RetryAfter`), `502`, `503` and `504`: always;
- `500`: only for `GET`, `PUT`, `DELETE`, and for a `POST` that carries an idempotency key;
- every other `4xx`: never.

The body and the `Idempotency-Key` are the same in every attempt. Where the API supports the header (payment links, upload
sessions), pass `payrudder.WithIdempotencyKey("...")`. Network errors are retried for every method, so give a `POST`
that must not run twice an idempotency key.

## Ingesting events

```go
results, err := client.Events.Ingest(ctx, events) // any number of events
```

`Ingest` splits the input into valid batches (at most 500 events and 1 MiB each), gives every event without an
`IdempotencyKey` a generated one (live keys require it; it is fixed before the first attempt, so retries cannot double
count), and returns one `EventResult` per input event, **in input order**. A rejected event is a result with
`Status == "rejected"` and an `ErrorCode`, not an error. If a whole batch fails, the results of the batches before it are
returned together with the error. An event that alone exceeds 1 MiB is reported as rejected with
`payrudder.ErrCodeEventTooLarge` without being sent. The caller's slice is not modified. `Events.IngestEvents` sends one
raw batch.

## Pagination

List operations that take `page_token` have an iterator next to the single-page call, named with the suffix `All`
(Go 1.23 range-over-func):

```go
for cust, err := range client.Customers.ListCustomersAll(ctx, &payrudder.ListCustomersParams{PageSize: payrudder.Ptr(100)}) {
	if err != nil {
		return err // yielded once, ends the loop
	}
	fmt.Println(cust.ExternalID)
}
```

`break` stops fetching. Page by hand with `ListCustomers` and `NextPageToken` when you need the cursor.

## Webhooks

```go
func handler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20)) // the raw bytes, not re-encoded JSON
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	ev, err := payrudder.ConstructEvent(body, r.Header.Get(payrudder.WebhookSignatureHeader), os.Getenv("PAYRUDDER_WEBHOOK_SECRET"), 0)
	if err != nil {
		http.Error(w, "bad signature", http.StatusBadRequest) // errors.Is(err, payrudder.ErrWebhookSignature | ErrWebhookTimestamp | ErrWebhookHeader)
		return
	}
	switch ev.Type {
	case payrudder.EventInvoicePaid:
		var d payrudder.InvoiceEventData
		if err := ev.DecodeData(&d); err != nil { /* ... */ }
		// d.TotalMinor is an Int64; deliveries repeat, so deduplicate on ev.ID
	}
	w.WriteHeader(http.StatusNoContent)
}
```

`VerifyWebhook(payload, header, secret, tolerance)` implements the scheme of `docs/16-webhooks.md`: HMAC-SHA256 over
`"<t>.<raw body>"`, constant-time comparison, any of several `v1=` signatures (a rotated secret keeps signing for 24 hours),
timestamps more than `tolerance` from the clock refused (`0` means five minutes). `WebhookEventTypes` and the `Event*`
constants list the event type names; `InvoiceEventData`, `CreditNoteEventData`, `SubscriptionEventData`,
`PaymentLinkEventData` and `CreditsEventData` type the payloads. Answer `2xx` within 10 seconds.

## Connecting customers and checking access

`connect` creates the customer by your own id, or updates its name, e-mail and language when they changed, and returns the link to its customer page (valid for a day: ask for one at every visit). The customer chooses a plan, pays and cancels there; your code never manages a subscription. With a plan, the page opens with that plan chosen. For an organisation, pass your organisation id and the signed-in person as the member: the first member manages payment, and the others get no link (`url` is null, `billing_owner` false).

`access` answers whether the customer may use the service now: `allowed`, the `reason` that decided (`ok`, `trialing`, `past_due`, or `no_subscription`, `awaiting_payment`, `unpaid`, `limit_reached`, ...), the subscription and the meters asked for (name none to check every hard limit). For an organisation, ask with the organisation id: every member gets the same answer. `notices` is what to show the customer, ready for a banner, most serious first:

```go
client, _ := payrudder.New(payrudder.WithCache(payrudder.CacheOptions{})) // optional: answer most checks from a store

session, err := client.Connect(ctx, payrudder.ConnectParams{ID: user.ID, Name: user.Name, Email: user.Email})
// redirect to *session.URL

access, err := client.Access(ctx, user.ID, []string{"api_calls"})
if !access.Allowed {
	http.Error(w, access.Reason, http.StatusPaymentRequired)
}
for _, n := range access.Notices {
	banner(n.Severity, n.Code, n.MeterCode, n.At)
}
```

| `code` | `severity` | |
|---|---|---|
| `suspended` | critical | you suspended the customer's service |
| `payment_required` | critical | the first payment is not made, or an invoice became uncollectible |
| `payment_overdue` | warning | a renewal is being retried |
| `trial_ending` | info | the trial ends within 7 days (`at`) |
| `subscription_ending` | info | cancelled at the end of the paid period (`at` when known) |
| `limit_reached` | critical | a hard limit of `meter_code` is reached and no credits pay for more: offer credits (when the meter has `credits_per_unit`) or a bigger plan |
| `limit_on_credits` | warning | a hard limit of `meter_code` is used and the customer's credits pay for the usage over it |
| `limit_exceeded` | warning | a notify limit of `meter_code` is passed |
| `limit_near` | warning | 80 % of the limit of `meter_code` is used |

With `WithCache`, `Access`, `RecordUsage` and `HandleWebhook` on the client go through the cache below (`AccessTTL` defaults to 5 s); `WithMember(userID)` also checks membership.

## Prepaid credits: reserve, then commit or release

Work whose cost is only known at the end sets its estimate aside first, so two runs at once cannot spend the same credits. The hold takes from `Available` (the balance
less what other holds set aside); a direct `ConsumeCredits` cannot touch it, and its credits stay its own even if their lot expires meanwhile.

```go
res, err := client.Customers.ReserveCredits(ctx, "cus_42", &payrudder.CreditReserveInput{
	Credits: 500, IdempotencyKey: "run-" + runID, Reason: "campaign run", TTLSeconds: payrudder.Ptr(3600),
})
if err != nil {
	return err // a *payrudder.Error with key billing.credits.insufficient when too few are available
}
if workErr := run(ctx); workErr != nil {
	_, err := client.CreditHolds.ReleaseCreditHold(ctx, res.Hold.ID) // nothing is consumed
	return errors.Join(workErr, err)
}
// Each line is a consume row of the ledger; what the lines leave is given back.
_, err = client.CreditHolds.CommitCreditHold(ctx, res.Hold.ID, &payrudder.CreditCommitInput{Lines: []payrudder.CreditHoldLine{
	{Credits: 120, Units: payrudder.Ptr[payrudder.Int64](40), Reason: "enrichment"},
	{Credits: 30, Units: payrudder.Ptr[payrudder.Int64](30), Reason: "send"},
}})
```

A repeated reserve with the same key returns the first hold; a repeated commit returns the first result. A hold left alone past `TTLSeconds` expires and its credits
come back. `GetCreditBalance` answers `Balance`, `Reserved` and `Available`.

## Caching entitlements and the catalog

`payrudder.NewCache` keeps entitlement checks and the catalog (plans with their current prices, active credit packs, running campaigns) in a store every instance of your app shares. The default is a `MemoryStore` in the process; for Redis, copy this go-redis adapter (the SDK does not import go-redis):

```go
type redisStore struct{ c *redis.Client }

func (s redisStore) Get(ctx context.Context, k string) (string, bool, error) {
	v, err := s.c.Get(ctx, k).Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	}
	return v, err == nil, err
}
func (s redisStore) Set(ctx context.Context, k, v string, ttl time.Duration) error { return s.c.Set(ctx, k, v, ttl).Err() }
func (s redisStore) Delete(ctx context.Context, k string) error                    { return s.c.Del(ctx, k).Err() }
```

(`internal/redisstore` runs this adapter against a real Redis; it is a module of its own so the SDK keeps no dependency.)

```go
cache := payrudder.NewCache(client, payrudder.CacheOptions{Store: redisStore{rdb}, OnError: func(err error) { log.Print(err) }})

status, err := cache.Entitlement(ctx, customer, "api_calls") // also cache.Entitlements, cache.Catalog
_, err = cache.RecordUsage(ctx, payrudder.IncomingEvent{CustomerExternalID: customer, MeterCode: "api_calls", Quantity: "1", EventTime: time.Now()})

// in your webhook handler, after ConstructEvent verified the delivery
cache.HandleWebhook(ctx, event)
```

- Entitlements are served for `EntitlementTTL` (default 60 s), the catalog for `CatalogTTL` (default 10 min); with webhooks wired a change shows at once, without them it can be that stale.
- `RecordUsage` counts the event into the cached entitlement, so a hard limit is enforced without a refetch after every event.
- Keys start with `Prefix` (default `payrudder:`) and the key's environment (`client.Environment()`), so test and live never share entries. A store error never fails a call: it reads through to the API and goes to `OnError`. Concurrent misses of one key share one request.

## Uploads

`Assets.UploadAssets(ctx, []payrudder.AssetFile{...})` builds the multipart request (up to 20 files, 25 MiB each). Larger
files use `CreateUploadSession`, `PresignParts` and `CompleteUploadFile`.

## Command line

`cmd/payrudder` is a command line built on this package (standard library only, so `go install` needs nothing else):

```sh
go install github.com/nafrucom/payrudder-sdks/go/cmd/payrudder@latest

payrudder login                                     # stores the key (0600) in your config directory after the API accepted it
payrudder events send --customer cus_42 --meter api_calls --quantity 3
payrudder events tail --customer cus_42             # follows the usage totals (the API does not list events)
payrudder webhooks trigger ping                     # sends a test event to your endpoint and reports how it answered
payrudder webhooks listen --forward-to http://localhost:3000/webhooks/payrudder --secret whsec_...
payrudder customers list --json
payrudder invoices list --status open
payrudder webhooks create --url https://example.com/hook  # prints the signing secret once
payrudder meters create --code api_calls --aggregation sum --value-property n --unit calls
payrudder plans publish --code pro -f pro-v1.json   # the body of POST /v1/plans/{code}/versions; an unknown field is refused
payrudder subscriptions create --customer cus_42 --plan pro
```

The key comes from `$PAYRUDDER_API_KEY` or the login, the address from `--base-url`, `$PAYRUDDER_BASE_URL` or the login. `webhooks listen` receives deliveries
on `127.0.0.1:4242` (Payrudder has to be able to reach that address: a stack on your own machine can; a hosted one needs a tunnel and `--public-url`, which registers it
as a temporary endpoint and deletes it when the command stops), verifies each with the secret, prints it, and passes it on unchanged. The documentation is in the docs
site ("Command line"); `payrudder help` lists the commands. Versioned with the package.

## Development

The typed part (`types_gen.go`, `services_gen.go`) is generated from `api/openapi/v1.yaml`:

```sh
cd sdk/go && go generate ./...
```

The generator and the contract test live in `internal/contract`, a nested module (it needs a YAML parser; the SDK has no
dependencies). The test fails when an `operationId` under `/v1` has no client method, when a method has no operation,
or when the generated files are stale. Hand-written methods are `Events.IngestEvents`, `Events.Ingest` and
`Assets.UploadAssets`.

```sh
cd sdk/go
GOWORK=off go vet ./... && GOWORK=off go test -race ./...
(cd internal/contract && GOWORK=off go test -race ./...)
PAYRUDDER_API_KEY=prk_test_... go test -run Integration ./...   # optional smoke test against a running stack
```

The unit tests run against a local fake server; no network and no Payrudder stack are needed.

## License

Apache License 2.0: see [`LICENSE`](LICENSE).
