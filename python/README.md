# payrudder (Python SDK)

Python client for the [Payrudder](https://payrudder.com) tenant API (`/v1/*`) and for verifying webhook deliveries.

Install: `pip install payrudder` (or, from this repository, `pip install -e ./sdk/python[dev]` to work on it).

- Python 3.10+, fully typed (`py.typed`, checked with `mypy --strict`).
- A sync client (`Payrudder`) and an async client (`AsyncPayrudder`) with the same methods.
- One runtime dependency: [`httpx`](https://www.python-httpx.org/).
- Models are `TypedDict`s with the wire's snake_case names; money (`*_minor`) is a Python `int`. A key the API always sends is required in a response model,
  a timestamp or nested object that is not set is `None`; a request object that is also a response has a twin without the server-filled fields
  (`AddressInput`, `CouponInput`, `PriceInput`, ...).

Scope: the tenant API authenticated with an API key (`prk_test_...` for the sandbox, `prk_live_...` for live). The operator
(`/admin/v1`) and console (`/app/v1`, `/auth`) routes are not part of this SDK.

Runnable programs (send a usage event, create a customer, list invoices, verify a webhook) are in [`examples/`](examples/README.md).

## Quickstart

```python
from payrudder import Payrudder

client = Payrudder(api_key="prk_test_...", base_url="http://localhost:42800")
# or set PAYRUDDER_API_KEY and PAYRUDDER_BASE_URL and call Payrudder()

client.customers.create_customer({"external_id": "cus_42", "name": "Acme", "email": "billing@acme.test"})

results = client.events.ingest(
    [
        {
            "customer_external_id": "cus_42",
            "meter_code": "ai_tokens",
            "quantity": "1500",
            "event_time": "2026-11-03T10:15:00Z",
        }
    ]
)
print(results[0]["status"])  # accepted | duplicate | rejected

usage = client.customers.get_customer_usage("cus_42", period="2026-11")
```

Async:

```python
import asyncio
from payrudder import AsyncPayrudder


async def main() -> None:
    async with AsyncPayrudder() as client:
        invoice = await client.invoices.get_invoice("0192...")
        async for customer in client.customers.iter_customers(page_size=200):
            print(customer["external_id"])


asyncio.run(main())
```

### Client options

| Option | Default | |
|---|---|---|
| `api_key` | `PAYRUDDER_API_KEY` | required one way or the other |
| `base_url` | `PAYRUDDER_BASE_URL`, else `http://localhost:42800` | |
| `timeout` | `30` seconds | per request |
| `max_retries` | `2` | see [Retries](#retries) |
| `http_client` / `transport` | | your own `httpx.Client` / `httpx.AsyncClient`, or a transport (tests, proxy, mTLS) |
| `user_agent` | `payrudder-python/0.0.0` | |
| `default_headers` | | sent on every request |

Every method also takes `options={"timeout": ..., "max_retries": ..., "idempotency_key": ..., "headers": {...}}`.
Use the client as a context manager (`with` / `async with`) or call `close()` / `await aclose()`.

## Methods

One method per `operationId` of the Payrudder OpenAPI spec, named `snake_case(operationId)` and grouped
under the first path segment: `POST /v1/customers` (`createCustomer`) is `client.customers.create_customer(...)`,
`GET /v1/e-invoices/{id}` (`getEInvoice`) is `client.e_invoices.get_e_invoice(id)`. Path parameters are positional, a JSON
body is the next positional argument (a `TypedDict` from `payrudder.models`), query parameters are keyword-only (`from` is
`from_`). Responses are the typed dicts of the spec; a CSV export returns `str`, the inbox file `bytes`, a `204` `None`.

A test (`tests/test_spec_sync.py`) parses the OpenAPI file and fails if an operation has no method or a method has no
operation, so the SDK cannot drift. The models, the resources and the int64 table are generated:

```sh
python tools/generate.py          # rewrite src/payrudder/{models,resources,_wire_tables,_opids}.py
python tools/generate.py --check  # what the test and CI run
```

### Money and decimals

`*_minor` values are int64 strings on the wire and `int` in Python, in both directions (never a float). Quantities and
prices are decimal strings: pass a `str`, `int` or `Decimal`; a `float` is refused with `TypeError`. `datetime` / `date`
are accepted where the API takes a timestamp or a date (a naive `datetime` is taken as UTC).

### Ingesting events

`client.events.ingest(events)` takes any number of events, splits them into valid batches (1 to 500 events, under 1 MiB),
fills a missing `idempotency_key` with a generated one, and returns one result per event in input order. A single rejected
event is `{"status": "rejected", "error_code": ...}` in the list, not an exception; a whole-batch failure (401, 429, 503, ...)
raises. `client.events.ingest_events({"events": [...]})` is the raw one-request call.

Live keys require an `idempotency_key` per event, and the generated one is stable across the automatic retries of a batch.
If you need to resume a half-done multi-batch call safely, pass your own keys.

### Pagination

Every list operation that returns `next_page_token` has a lazy generator next to the raw call:

```python
page = client.invoices.list_invoices(page_size=100)  # one page, with next_page_token
for invoice in client.invoices.iter_invoices():  # every invoice
    ...
async for payout in client.affiliates.iter_affiliate_payouts():  # async client
    ...
```

## Connecting customers and checking access

`connect` creates the customer by your own id, or updates its name, e-mail and language when they changed, and returns the link to its customer page (valid for a day: ask for one at every visit). The customer chooses a plan, pays and cancels there; your code never manages a subscription. With a plan, the page opens with that plan chosen. For an organisation, pass your organisation id and the signed-in person as the member: the first member manages payment, and the others get no link (`url` is null, `billing_owner` false).

`access` answers whether the customer may use the service now: `allowed`, the `reason` that decided (`ok`, `trialing`, `past_due`, or `no_subscription`, `awaiting_payment`, `unpaid`, `limit_reached`, ...), the subscription and the meters asked for (name none to check every hard limit). For an organisation, ask with the organisation id: every member gets the same answer. `notices` is what to show the customer, ready for a banner, most serious first:

```python
client = Payrudder(cache={})  # optional: answer most checks from a store, e.g. cache={"store": RedisStore(redis)}

session = client.connect(id=user.id, name=user.name, email=user.email)
# redirect to session["url"]

access = client.access(user.id, "api_calls")
if not access["allowed"]:
    abort(402, access["reason"])
for n in access["notices"]:
    banner(n["severity"], n["code"], n["meter_code"], n["at"])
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

With `cache`, `access`, `record_usage` and `handle_webhook` on the client go through the cache below (`access_ttl_ms` defaults to 5000); `member=` also checks membership. `AsyncPayrudder` has `connect` and `access` without a cache.

## Caching entitlements and the catalog in Redis

`PayrudderCache` keeps entitlement checks and the catalog (plans with their current prices, active credit packs, running campaigns) in a store every instance of your app shares. Pass the redis-py client you already have; without a store it uses a `MemoryStore` in the process. Forward verified webhooks to it, so a change in Payrudder invalidates the cached answers at once.

```python
import redis
from payrudder import PayrudderCache, RedisStore, construct_event

cache = PayrudderCache(client, store=RedisStore(redis.Redis()), on_error=logger.warning)

status = cache.entitlement(customer, "api_calls")  # also cache.entitlements(customer), cache.catalog()
cache.record_usage({"customer_external_id": customer, "meter_code": "api_calls", "quantity": "1", "event_time": now})

# in your webhook view, after verifying the delivery
cache.handle_webhook(construct_event(body, signature, secret))
```

- Entitlements are served for `entitlement_ttl_ms` (default 60 s), the catalog for `catalog_ttl_ms` (default 10 min); with webhooks wired a change shows at once, without them it can be that stale.
- `record_usage` counts the event into the cached entitlement, so a hard limit is enforced without a refetch after every event.
- Keys start with `prefix` (default `payrudder:`) and the key's environment (`client.environment`), so test and live never share entries. A store error never fails a call: it reads through to the API and goes to `on_error`.
- The cache works with the sync `Payrudder` client.

## Errors

```python
from payrudder import APIError, NotFoundError, RateLimitError, ValidationError, APIConnectionError

try:
    client.customers.get_customer("nope")
except NotFoundError as e:
    print(e.status_code, e.code, e.key, e.message, e.request_id)  # 404 NOT_FOUND common.not_found ...
except ValidationError as e:
    print(e.details)  # [{"field": "email", "description": "..."}]
except RateLimitError as e:
    print(e.retry_after)  # seconds, from Retry-After
except APIError as e:  # any other error status
    ...
except APIConnectionError:  # no answer (APITimeoutError is a subclass)
    ...
```

All errors derive from `PayrudderError`. `APIError` carries `status_code`, `code` (gRPC style), `key` (the stable,
translatable error key such as `billing.credit_note.nothing_to_refund`: translate the key, not the message), `message`,
`details`, `request_id`, `retry_after`, `headers` and `body`. Subclasses: `AuthenticationError` (401),
`PermissionDeniedError` (403), `NotFoundError` (404), `ConflictError` (409), `ValidationError` (400, 422),
`RateLimitError` (429), `ServerError` (5xx).

## Retries

Automatic, with exponential backoff (0.5 s doubling, capped at 8 s, jittered):

- network errors: a connection that never opened is always retried; one that may have carried the request (read timeout,
  dropped connection) only when the call can safely repeat;
- `429`, honouring `Retry-After` (a value over 60 s is not waited for: you get the `RateLimitError`);
- `502`, `503`, `504`;
- `500` only for idempotent calls: `GET`, `PUT`, `DELETE`, and a `POST` that carries an idempotency key.

Other `4xx` are never retried. `max_retries=0` turns it all off.

## Idempotency

Pass `options={"idempotency_key": "order-77"}` to send an `Idempotency-Key` header (the API honours it on payment links
and upload sessions, which also accept `idempotency_key` in the body). A POST with a key is retried after a `500`, and the
same key is sent on every attempt. Event ingestion has a key per event (see above).

## Webhooks

Verify the **raw** request body before parsing it (a re-serialised JSON will not match). `construct_event` verifies and
parses; a bad, missing or stale (more than 5 minutes) signature raises `WebhookSignatureError`.

```python
from payrudder import EventType, WebhookSignatureError, construct_event


# Flask
@app.post("/webhooks/payrudder")
def hook():
    try:
        event = construct_event(request.get_data(), request.headers.get("Payrudder-Signature"), WEBHOOK_SECRET)
    except WebhookSignatureError:
        return "", 400
    if event["type"] == EventType.INVOICE_PAID:
        total = event["data"]["total_minor"]  # int
    return "", 200
```

`verify_webhook(payload, header, secret, tolerance=300)` only verifies. A delivery signed while a secret rotates carries two
`v1` signatures and verifies with either the new or the old secret. Deliveries are at least once and unordered: ignore a
repeated `event["id"]`. `EVENT_TYPES` and `EventType` list the event names of the webhook documentation.
`InvoiceEventData`, `CreditNoteEventData`, `SubscriptionEventData`, `PaymentLinkEventData`, `CreditsPurchasedEventData` and
`CreditsLowEventData` type `event["data"]` per event family; narrow with `typing.cast(InvoiceEventData, event["data"])`.

## Development

```sh
python -m venv .venv && .venv/bin/pip install -e '.[dev]'
.venv/bin/ruff check . && .venv/bin/ruff format --check .
.venv/bin/mypy                       # strict
.venv/bin/pytest                     # unit tests against a local fake gateway; no network, no stack needed
PAYRUDDER_API_KEY=prk_test_... .venv/bin/pytest tests/test_integration.py   # optional smoke test against a running stack
.venv/bin/python -m build            # sdist and wheel in dist/
```

## Licence

Apache License 2.0: see [LICENSE](LICENSE).
