"""Verify and parse webhook deliveries (docs/16-webhooks.md).

Every delivery carries ``Payrudder-Signature: t=<unix>,v1=<hex>[,v1=<hex>]`` where each ``v1`` is
``HMAC-SHA256(secret, "<t>.<raw body>")``. Verify against the **raw** request bytes, before parsing the JSON.
"""

from __future__ import annotations

import hashlib
import hmac
import json
import time
from typing import Any, Literal, TypedDict

from . import _wire
from .errors import WebhookSignatureError
from .models import ChangeQuote, Coupon, Plan, PlanVersion, PromotionCode, Subscription

SIGNATURE_HEADER = "Payrudder-Signature"
EVENT_ID_HEADER = "Payrudder-Event-Id"
EVENT_TYPE_HEADER = "Payrudder-Event-Type"
DELIVERY_ATTEMPT_HEADER = "Payrudder-Delivery-Attempt"
DEFAULT_TOLERANCE = 300


class EventType:
    """The event type names a delivery's ``type`` can have."""

    INVOICE_FINALIZED = "invoice.finalized"
    INVOICE_PAID = "invoice.paid"
    INVOICE_PAYMENT_FAILED = "invoice.payment_failed"
    INVOICE_VOIDED = "invoice.voided"
    INVOICE_UNCOLLECTIBLE = "invoice.uncollectible"
    E_INVOICE_ISSUED = "e_invoice.issued"
    E_INVOICE_FAILED = "e_invoice.failed"
    E_INVOICE_CANCELLED = "e_invoice.cancelled"
    CREDIT_NOTE_CREATED = "credit_note.created"
    CREDIT_NOTE_REFUNDED = "credit_note.refunded"
    CREDIT_NOTE_REFUND_FAILED = "credit_note.refund_failed"
    SUBSCRIPTION_CREATED = "subscription.created"
    SUBSCRIPTION_CHANGED = "subscription.changed"
    SUBSCRIPTION_CHANGE_SCHEDULED = "subscription.change_scheduled"
    SUBSCRIPTION_CANCELLED = "subscription.cancelled"
    SUBSCRIPTION_CANCELLATION_SCHEDULED = "subscription.cancellation_scheduled"
    SUBSCRIPTION_CANCELLATION_WITHDRAWN = "subscription.cancellation_withdrawn"
    SUBSCRIPTION_PAUSED = "subscription.paused"
    SUBSCRIPTION_RESUMED = "subscription.resumed"
    SUBSCRIPTION_MOVED_TO_PROVIDER = "subscription.moved_to_provider"
    SUBSCRIPTION_TRIAL_WILL_END = "subscription.trial_will_end"
    SUBSCRIPTION_UPDATED = "subscription.updated"
    PAYMENT_LINK_CREATED = "payment_link.created"
    PAYMENT_LINK_PAID = "payment_link.paid"
    PAYMENT_LINK_EXPIRED = "payment_link.expired"
    PAYMENT_DISPUTED = "payment.disputed"
    DEBT_RECORDED = "debt.recorded"
    ACCOUNT_PAYMENT_RECEIVED = "account_payment.received"
    STORE_ORDER_PLACED = "store_order.placed"
    STORE_ORDER_PAID = "store_order.paid"
    STORE_ORDER_PREPARING = "store_order.preparing"
    STORE_ORDER_SHIPPED = "store_order.shipped"
    STORE_ORDER_TRACKING_CHANGED = "store_order.tracking_changed"
    STORE_ORDER_DELIVERED = "store_order.delivered"
    STORE_ORDER_CANCELLED = "store_order.cancelled"
    STORE_ORDER_EXPIRED = "store_order.expired"
    STORE_ORDER_RETURN_ASKED = "store_order.return_asked"
    STORE_ORDER_RETURN_ACCEPTED = "store_order.return_accepted"
    STORE_ORDER_RETURN_REFUSED = "store_order.return_refused"
    STORE_ORDER_RETURN_RECEIVED = "store_order.return_received"
    STORE_ORDER_REFUNDED = "store_order.refunded"
    STORE_ORDER_REFUND_FAILED = "store_order.refund_failed"
    OFFER_SENT = "offer.sent"
    OFFER_SEEN = "offer.seen"
    OFFER_ACCEPTED = "offer.accepted"
    OFFER_DECLINED = "offer.declined"
    OFFER_EXPIRED = "offer.expired"
    OFFER_DEPOSIT_PAID = "offer.deposit_paid"
    OFFER_WORK_DONE = "offer.work_done"
    OFFER_REST_DUE = "offer.rest_due"
    OFFER_PAID = "offer.paid"
    OFFER_CANCELLED = "offer.cancelled"
    OFFER_REFUNDED = "offer.refunded"
    OFFER_REFUND_FAILED = "offer.refund_failed"
    CREDITS_PURCHASED = "credits.purchased"
    CREDITS_LOW = "credits.low"
    CREDITS_OVER_QUOTA = "credits.over_quota"
    CUSTOMER_BLOCKED = "customer.blocked"
    CUSTOMER_UNBLOCKED = "customer.unblocked"
    ENTITLEMENT_UPDATED = "entitlement.updated"
    PRICE_CHANGE_SCHEDULED = "price_change.scheduled"
    CAMPAIGN_STARTED = "campaign.started"
    CAMPAIGN_ENDED = "campaign.ended"
    CONTRACT_ACCEPTED = "contract.accepted"
    CONTRACT_VERSION_PUBLISHED = "contract.version_published"
    CONTRACT_WITHDRAWAL_REQUESTED = "contract.withdrawal_requested"
    CONTRACT_WITHDRAWAL_DECIDED = "contract.withdrawal_decided"
    PLAN_CREATED = "plan.created"
    PLAN_VERSION_PUBLISHED = "plan.version_published"
    PING = "ping"  # sent by POST /v1/webhook-endpoints/{id}/test


EVENT_TYPES: tuple[str, ...] = tuple(v for k, v in vars(EventType).items() if k.isupper())


class _InvoiceEventDataRequired(TypedDict):
    invoice_id: str
    total_minor: int


class InvoiceEventData(_InvoiceEventDataRequired, total=False):
    """``data`` of ``invoice.*`` events."""

    number: str
    customer_id: str
    customer_external_id: str
    period_id: str
    currency: str
    status: str
    environment: str
    tax_minor: int  # invoice.paid only
    net_minor: int  # invoice.paid only: the total less its TAX lines
    order_ref: str  # your order number, when the payment link has one
    link_id: str  # with order_ref: the payment link the invoice came from
    next_attempt_at: str  # invoice.payment_failed only: when it is tried again by itself; absent when it is not
    claim: bool  # True for a debt that is no invoice (debt.recorded)
    account_payment_id: str  # invoice.paid from the customer's account: payment_id of account_payment.received


class _EInvoiceEventDataRequired(TypedDict):
    e_invoice_id: str
    kind: str
    invoice_id: str
    number: str
    status: str
    document_type: str
    provider: str
    environment: str
    legal_number: str


class EInvoiceEventData(_EInvoiceEventDataRequired, total=False):
    """``data`` of ``e_invoice.*`` events: what became of a legal e-document.

    ``number`` is Payrudder's invoice or credit note number, ``legal_number`` that of the legal document (empty when it
    was never issued); ``error_key`` is set on ``e_invoice.failed``.
    """

    credit_note_id: str
    error_key: str


class _CreditNoteEventDataRequired(TypedDict):
    credit_note_id: str
    total_minor: int


class CreditNoteEventData(_CreditNoteEventDataRequired, total=False):
    """``data`` of ``credit_note.*`` events."""

    number: str
    invoice_id: str
    invoice_number: str
    customer_id: str
    customer_external_id: str
    currency: str
    reason: str
    disposition: Literal["credit", "refund"]
    refund_state: str
    refund_error: str


class _SubscriptionEventDataRequired(TypedDict):
    subscription: Subscription


class SubscriptionEventData(_SubscriptionEventDataRequired, total=False):
    """``data`` of ``subscription.*`` events."""

    previous_subscription_id: str
    quote: ChangeQuote
    to_provider: str
    credited_minor: int


class _PaymentLinkEventDataRequired(TypedDict):
    link_id: str


class PaymentLinkEventData(_PaymentLinkEventDataRequired, total=False):
    """``data`` of ``payment_link.*`` events."""

    kind: str
    invoice_id: str
    invoice_number: str
    amount_minor: int
    total_minor: int
    currency: str
    description: str
    customer_external_id: str
    single_use: bool
    expires_at: str
    paid_count: int
    order_ref: str  # payment_link.paid only, when the link has one: your order number


class _StoreOrderEventDataRequired(TypedDict):
    order_id: str
    order_number: str
    status: str
    link_id: str
    customer_external_id: str
    currency: str
    total_minor: int


class StoreOrderEventData(_StoreOrderEventDataRequired, total=False):
    """``data`` of ``store_order.*`` events: one step of a store order.

    ``status`` is where the order stood after the step; ``customer_external_id`` is empty for an order placed in the
    store; ``return_id`` is set on ``store_order.return_*`` and ``amount_minor`` (what was given back) on
    ``store_order.refunded`` and ``store_order.refund_failed``. Read the buyer, the address and the items with
    ``client.store.get_store_order``.
    """

    return_id: str
    amount_minor: int
    carrier: str
    tracking: str
    tracking_url: str
    note: str


class _OfferEventDataRequired(TypedDict):
    offer_id: str
    offer_number: str
    status: str
    customer_external_id: str
    currency: str
    total_minor: int
    deposit_minor: int


class OfferEventData(_OfferEventDataRequired, total=False):
    """``data`` of ``offer.*`` events: one step of an offer.

    ``status`` is where the offer stood after the step; ``customer_external_id`` may be empty until somebody accepts
    an offer made to a name; ``amount_minor`` is what was paid, is due now or was given back, by the event's type.
    Read the customer, the items and the invoices with ``client.offers.get_offer``.
    """

    amount_minor: int
    note: str


class _CreditsPurchasedEventDataRequired(TypedDict):
    customer_id: str
    credits: str
    balance: str


class CreditsPurchasedEventData(_CreditsPurchasedEventDataRequired, total=False):
    """``data`` of ``credits.purchased``."""

    customer_external_id: str
    bonus_credits: str
    quantity: int
    pack_id: str
    pack_name: str
    link_id: str
    invoice_id: str
    invoice_number: str
    currency: str
    amount_minor: int
    expires_at: str


class _CreditsLowEventDataRequired(TypedDict):
    customer_id: str
    balance: str
    threshold: str


class CreditsLowEventData(_CreditsLowEventDataRequired, total=False):
    """``data`` of ``credits.low``."""

    customer_external_id: str


class _CreditsOverQuotaEventDataRequired(TypedDict):
    customer_id: str
    meter_code: str
    window_id: str
    credits_per_unit: str
    available: str


class CreditsOverQuotaEventData(_CreditsOverQuotaEventDataRequired, total=False):
    """``data`` of ``credits.over_quota``: the customer used a hard limit of the meter and its credits started
    paying for the usage over it (once per meter and quota window)."""

    customer_external_id: str


class _PaymentDisputedEventDataRequired(TypedDict):
    invoice_id: str
    invoice_number: str
    customer_external_id: str
    provider: str
    dispute_id: str
    payment_ref: str
    amount_minor: int
    currency: str
    outcome: str
    formal: bool
    reason: str
    provider_status: str


class PaymentDisputedEventData(_PaymentDisputedEventDataRequired, total=False):
    """``data`` of ``payment.disputed``: one step of a case a customer opened with their bank about a payment.

    ``dispute_id`` is the provider's reference of the case, the same in every event about it; ``outcome`` is where it
    stands (``open``, ``won`` or ``lost``); ``formal`` is true for a chargeback, which takes the money back, and false
    for an inquiry or a warning ahead of one; ``reason`` is the cardholder's, in the provider's words, and may be empty.
    ``evidence_due_time`` (RFC 3339) is set when the provider gives a date.
    """

    evidence_due_time: str


class _DebtRecordedEventDataRequired(TypedDict):
    invoice_id: str
    number: str
    customer_id: str
    customer_external_id: str
    currency: str
    amount_minor: int
    description: str
    environment: str


class DebtRecordedEventData(_DebtRecordedEventDataRequired, total=False):
    """``data`` of ``debt.recorded``: a debt that is no invoice was brought into a customer's account.

    Its later events are ``invoice.*``, with the same ``invoice_id``. ``due_on`` (YYYY-MM-DD) and ``reference``, your
    own, are absent when none was given.
    """

    due_on: str
    reference: str


class PaidDebtEventData(TypedDict):
    """One debt an ``account_payment.received`` paid, in full or in part."""

    invoice_id: str
    number: str
    amount_minor: int


class AccountPaymentReceivedEventData(TypedDict):
    """``data`` of ``account_payment.received``: money came for a customer's account, one event for each payment.

    ``method`` is ``cash``, ``bank_transfer``, ``other`` or ``online``; ``credit_minor`` is what is left of the payment
    as the customer's credit.
    """

    payment_id: str
    number: str
    customer_id: str
    customer_external_id: str
    method: str
    amount_minor: int
    currency: str
    received_time: str
    reference: str
    credit_minor: int
    paid: list[PaidDebtEventData]
    environment: str


class _CustomerBlockEventDataRequired(TypedDict):
    customer_id: str


class CustomerBlockEventData(_CustomerBlockEventDataRequired, total=False):
    """``data`` of ``customer.blocked`` and ``customer.unblocked``.

    ``category`` (fraud, chargeback, abuse, request, other, or empty), ``reason`` (the seller's own note) and
    ``blocked_until`` (an RFC 3339 time, absent when the
    block lasts until it is lifted) are set on ``customer.blocked`` only, and so is ``suspend_service`` (the block also
    suspended the customer's service; absent means false).
    """

    customer_external_id: str
    category: str
    reason: str
    blocked_until: str
    suspend_service: bool


class EntitlementUpdatedEventData(TypedDict):
    """``data`` of ``entitlement.updated``: what the customer may use of a meter changed.

    A cached entitlement is stale. An empty ``meter_code`` means every meter of the customer.
    """

    customer_external_id: str
    meter_code: str


class _WebhookPriceChangeRequired(TypedDict):
    id: str
    plan_code: str
    from_version: int
    to_version: int
    notice_days: int
    effective_time: str
    state: str
    create_time: str


class WebhookPriceChange(_WebhookPriceChangeRequired, total=False):
    """A price change in an event: as the API returns it, without the fields at their zero value. Times are RFC 3339.

    ``effective_time`` is the first date a customer's price changes and ``effective_from`` (when present) the date the
    seller chose it to start from; ``state`` is ``open`` or ``withdrawn``;
    ``scheduled``, ``applied``, ``withdrawn`` and ``skipped`` count the subscriptions waiting, moved, withdrawn and left
    out.
    """

    effective_from: str
    created_by: str
    withdraw_time: str
    withdrawn_by: str
    scheduled: int
    applied: int
    withdrawn: int
    skipped: int


class PriceChangeScheduledEventData(TypedDict):
    """``data`` of ``price_change.scheduled``: a run of a price change scheduled at least one subscription.

    ``scheduled`` and ``skipped`` are what that run did.
    """

    price_change: WebhookPriceChange
    scheduled: int
    skipped: int


class CampaignEventData(TypedDict):
    """``data`` of ``campaign.started`` and ``campaign.ended``: the campaign's promotion code and its coupon."""

    promotion_code: PromotionCode
    coupon: Coupon


class PlanCreatedEventData(TypedDict):
    """``data`` of ``plan.created``: the plan as the API returns it."""

    plan: Plan


class PlanVersionPublishedEventData(TypedDict):
    """``data`` of ``plan.version_published``: the version as the API returns it."""

    plan_version: PlanVersion


class _ContractAcceptedItem(TypedDict):
    acceptance_id: str
    kind: str
    audience: str
    version_id: str
    version: int
    sha256: str
    locale: str


class _ContractContext(TypedDict):
    kind: str
    ref: str


class _ContractAcceptedEventDataRequired(TypedDict):
    group_id: str
    source: str
    accepted_at: str
    snapshot_sha256: str
    immediate_start_consent: bool
    withdrawal_waiver_acknowledged: bool
    context: _ContractContext
    items: list[_ContractAcceptedItem]


class ContractAcceptedEventData(_ContractAcceptedEventDataRequired, total=False):
    """``data`` of ``contract.accepted``: one event for the versions a customer accepted together."""

    customer_id: str  # absent for a guest payment
    customer_external_id: str


class ContractVersionPublishedEventData(TypedDict):
    """``data`` of ``contract.version_published``."""

    version_id: str
    kind: str
    audience: str
    number: int
    material: bool
    sha256: str
    locales: list[str]
    published_at: str


class ContractWithdrawalRequestedEventData(TypedDict):
    """``data`` of ``contract.withdrawal_requested``."""

    withdrawal_id: str
    customer_id: str
    customer_external_id: str
    subscription_id: str
    invoice_id: str
    source: str
    received_at: str


class ContractWithdrawalDecidedEventData(TypedDict):
    """``data`` of ``contract.withdrawal_decided``."""

    withdrawal_id: str
    customer_id: str
    customer_external_id: str
    subscription_id: str
    invoice_id: str
    status: str
    decided_by: str
    decided_at: str
    note: str


class WebhookEvent(TypedDict):
    """A delivery's JSON body. ``data`` depends on ``type``; its ``*_minor`` values are ints.

    ``data`` stays a plain dict so one handler can take every type; narrow it with ``typing.cast`` to the
    ``*EventData`` class of the type (``invoice.*`` is ``InvoiceEventData``, ``e_invoice.*`` is
    ``EInvoiceEventData``, ``credit_note.*`` is
    ``CreditNoteEventData``, ``subscription.*`` is ``SubscriptionEventData``, ``payment_link.*`` is
    ``PaymentLinkEventData``, ``payment.disputed`` is ``PaymentDisputedEventData``, ``debt.recorded`` is
    ``DebtRecordedEventData``, ``account_payment.received`` is ``AccountPaymentReceivedEventData``, ``store_order.*`` is
    ``StoreOrderEventData``, ``offer.*`` is ``OfferEventData``, ``credits.purchased`` /
    ``credits.low`` / ``credits.over_quota`` are ``CreditsPurchasedEventData`` /
    ``CreditsLowEventData`` / ``CreditsOverQuotaEventData``, ``customer.blocked`` / ``customer.unblocked`` are
    ``CustomerBlockEventData``,
    ``entitlement.updated`` is ``EntitlementUpdatedEventData``, ``price_change.scheduled`` is
    ``PriceChangeScheduledEventData``, ``campaign.started`` / ``campaign.ended`` are ``CampaignEventData``).
    ``CreditsLowEventData``, ``customer.blocked`` / ``customer.unblocked`` are ``CustomerBlockEventData``;
    ``contract.accepted`` / ``contract.version_published`` /
    ``contract.withdrawal_requested`` / ``contract.withdrawal_decided`` are ``ContractAcceptedEventData`` /
    ``ContractVersionPublishedEventData`` / ``ContractWithdrawalRequestedEventData`` /
    ``ContractWithdrawalDecidedEventData``; ``plan.created`` / ``plan.version_published`` are
    ``PlanCreatedEventData`` / ``PlanVersionPublishedEventData``).
    """

    id: str
    type: str
    created: str
    tenant_id: str
    data: dict[str, Any]


def _parse_header(header: str) -> tuple[int, list[str]]:
    timestamp: int | None = None
    signatures: list[str] = []
    for part in header.split(","):
        name, sep, value = part.strip().partition("=")
        if not sep:
            continue
        if name == "t":
            try:
                timestamp = int(value)
            except ValueError:
                raise WebhookSignatureError("the signature header has a non-numeric timestamp") from None
        elif name == "v1":
            signatures.append(value.strip())
    if timestamp is None:
        raise WebhookSignatureError("the signature header has no timestamp")
    if not signatures:
        raise WebhookSignatureError("the signature header has no v1 signature")
    return timestamp, signatures


def verify_webhook(
    payload: bytes | str,
    header: str | None,
    secret: str | bytes,
    tolerance: float = DEFAULT_TOLERANCE,
    *,
    now: float | None = None,
) -> None:
    """Raise :class:`WebhookSignatureError` unless ``header`` signs ``payload`` with ``secret``.

    Args:
        payload: the raw request body. Pass the bytes exactly as received; a re-serialised JSON will not match.
        header: the value of the ``Payrudder-Signature`` header.
        secret: the endpoint's ``whsec_...`` secret. During a rotation either the new or the old one verifies,
            because the delivery then carries two ``v1`` signatures.
        tolerance: seconds the timestamp may differ from the clock, in either direction (default 300).
        now: the clock, for tests.
    """
    if not header:
        raise WebhookSignatureError("missing Payrudder-Signature header")
    timestamp, signatures = _parse_header(header)
    clock = time.time() if now is None else now
    if abs(clock - timestamp) > tolerance:
        raise WebhookSignatureError("the signature timestamp is outside the tolerance")
    raw = payload.encode() if isinstance(payload, str) else payload
    key = secret.encode() if isinstance(secret, str) else secret
    expected = hmac.new(key, f"{timestamp}.".encode() + raw, hashlib.sha256).hexdigest()
    if not any(hmac.compare_digest(sig.lower(), expected) for sig in signatures):
        raise WebhookSignatureError("no signature matches the payload")


def construct_event(
    payload: bytes | str,
    header: str | None,
    secret: str | bytes,
    tolerance: float = DEFAULT_TOLERANCE,
    *,
    now: float | None = None,
) -> WebhookEvent:
    """Verify the delivery (see :func:`verify_webhook`) and parse it into a :class:`WebhookEvent`."""
    verify_webhook(payload, header, secret, tolerance, now=now)
    try:
        parsed = json.loads(payload)
    except ValueError as exc:
        raise WebhookSignatureError(f"the verified payload is not JSON: {exc}") from exc
    if not isinstance(parsed, dict) or not isinstance(parsed.get("id"), str) or not isinstance(parsed.get("type"), str):
        raise WebhookSignatureError("the verified payload is not an event envelope")
    event: WebhookEvent = _wire.decode(parsed)
    event.setdefault("data", {})
    return event
