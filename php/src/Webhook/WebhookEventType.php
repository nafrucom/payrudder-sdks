<?php

declare(strict_types=1);

namespace Payrudder\Webhook;

/**
 * The event types a delivery can carry (docs/16-webhooks.md). `ping` is sent by the test button of an endpoint.
 */
final class WebhookEventType
{
    public const PING = 'ping';
    public const INVOICE_FINALIZED = 'invoice.finalized';
    public const INVOICE_PAID = 'invoice.paid';
    public const INVOICE_PAYMENT_FAILED = 'invoice.payment_failed';
    public const INVOICE_VOIDED = 'invoice.voided';
    public const INVOICE_UNCOLLECTIBLE = 'invoice.uncollectible';
    public const E_INVOICE_ISSUED = 'e_invoice.issued';
    public const E_INVOICE_FAILED = 'e_invoice.failed';
    public const E_INVOICE_CANCELLED = 'e_invoice.cancelled';
    public const CREDIT_NOTE_CREATED = 'credit_note.created';
    public const CREDIT_NOTE_REFUNDED = 'credit_note.refunded';
    public const CREDIT_NOTE_REFUND_FAILED = 'credit_note.refund_failed';
    public const SUBSCRIPTION_CREATED = 'subscription.created';
    public const SUBSCRIPTION_CHANGED = 'subscription.changed';
    public const SUBSCRIPTION_CHANGE_SCHEDULED = 'subscription.change_scheduled';
    public const SUBSCRIPTION_CANCELLED = 'subscription.cancelled';
    public const SUBSCRIPTION_CANCELLATION_SCHEDULED = 'subscription.cancellation_scheduled';
    public const SUBSCRIPTION_CANCELLATION_WITHDRAWN = 'subscription.cancellation_withdrawn';
    public const SUBSCRIPTION_PAUSED = 'subscription.paused';
    public const SUBSCRIPTION_RESUMED = 'subscription.resumed';
    public const SUBSCRIPTION_MOVED_TO_PROVIDER = 'subscription.moved_to_provider';
    public const SUBSCRIPTION_TRIAL_WILL_END = 'subscription.trial_will_end';
    public const SUBSCRIPTION_UPDATED = 'subscription.updated';
    public const PAYMENT_LINK_CREATED = 'payment_link.created';
    public const PAYMENT_LINK_PAID = 'payment_link.paid';
    public const PAYMENT_LINK_EXPIRED = 'payment_link.expired';
    public const PAYMENT_DISPUTED = 'payment.disputed';
    public const DEBT_RECORDED = 'debt.recorded';
    public const ACCOUNT_PAYMENT_RECEIVED = 'account_payment.received';
    public const STORE_ORDER_PLACED = 'store_order.placed';
    public const STORE_ORDER_PAID = 'store_order.paid';
    public const STORE_ORDER_PREPARING = 'store_order.preparing';
    public const STORE_ORDER_SHIPPED = 'store_order.shipped';
    public const STORE_ORDER_TRACKING_CHANGED = 'store_order.tracking_changed';
    public const STORE_ORDER_DELIVERED = 'store_order.delivered';
    public const STORE_ORDER_CANCELLED = 'store_order.cancelled';
    public const STORE_ORDER_EXPIRED = 'store_order.expired';
    public const STORE_ORDER_RETURN_ASKED = 'store_order.return_asked';
    public const STORE_ORDER_RETURN_ACCEPTED = 'store_order.return_accepted';
    public const STORE_ORDER_RETURN_REFUSED = 'store_order.return_refused';
    public const STORE_ORDER_RETURN_RECEIVED = 'store_order.return_received';
    public const STORE_ORDER_REFUNDED = 'store_order.refunded';
    public const STORE_ORDER_REFUND_FAILED = 'store_order.refund_failed';
    public const OFFER_SENT = 'offer.sent';
    public const OFFER_SEEN = 'offer.seen';
    public const OFFER_ACCEPTED = 'offer.accepted';
    public const OFFER_DECLINED = 'offer.declined';
    public const OFFER_EXPIRED = 'offer.expired';
    public const OFFER_DEPOSIT_PAID = 'offer.deposit_paid';
    public const OFFER_WORK_DONE = 'offer.work_done';
    public const OFFER_REST_DUE = 'offer.rest_due';
    public const OFFER_PAID = 'offer.paid';
    public const OFFER_CANCELLED = 'offer.cancelled';
    public const OFFER_REFUNDED = 'offer.refunded';
    public const OFFER_REFUND_FAILED = 'offer.refund_failed';
    public const CREDITS_PURCHASED = 'credits.purchased';
    public const CREDITS_LOW = 'credits.low';
    public const CREDITS_OVER_QUOTA = 'credits.over_quota';
    public const CUSTOMER_BLOCKED = 'customer.blocked';
    public const CUSTOMER_UNBLOCKED = 'customer.unblocked';
    public const ENTITLEMENT_UPDATED = 'entitlement.updated';
    public const PRICE_CHANGE_SCHEDULED = 'price_change.scheduled';
    public const CAMPAIGN_STARTED = 'campaign.started';
    public const CAMPAIGN_ENDED = 'campaign.ended';
    public const CONTRACT_ACCEPTED = 'contract.accepted';
    public const CONTRACT_VERSION_PUBLISHED = 'contract.version_published';
    public const CONTRACT_WITHDRAWAL_REQUESTED = 'contract.withdrawal_requested';
    public const CONTRACT_WITHDRAWAL_DECIDED = 'contract.withdrawal_decided';
    public const PLAN_CREATED = 'plan.created';
    public const PLAN_VERSION_PUBLISHED = 'plan.version_published';

    /**
     * Every type an endpoint can subscribe to (all but `ping`).
     *
     * @return list<string>
     */
    public static function all(): array
    {
        return [
            self::INVOICE_FINALIZED,
            self::INVOICE_PAID,
            self::INVOICE_PAYMENT_FAILED,
            self::INVOICE_VOIDED,
            self::INVOICE_UNCOLLECTIBLE,
            self::E_INVOICE_ISSUED,
            self::E_INVOICE_FAILED,
            self::E_INVOICE_CANCELLED,
            self::CREDIT_NOTE_CREATED,
            self::CREDIT_NOTE_REFUNDED,
            self::CREDIT_NOTE_REFUND_FAILED,
            self::SUBSCRIPTION_CREATED,
            self::SUBSCRIPTION_CHANGED,
            self::SUBSCRIPTION_CHANGE_SCHEDULED,
            self::SUBSCRIPTION_CANCELLED,
            self::SUBSCRIPTION_CANCELLATION_SCHEDULED,
            self::SUBSCRIPTION_CANCELLATION_WITHDRAWN,
            self::SUBSCRIPTION_PAUSED,
            self::SUBSCRIPTION_RESUMED,
            self::SUBSCRIPTION_MOVED_TO_PROVIDER,
            self::SUBSCRIPTION_TRIAL_WILL_END,
            self::SUBSCRIPTION_UPDATED,
            self::PAYMENT_LINK_CREATED,
            self::PAYMENT_LINK_PAID,
            self::PAYMENT_LINK_EXPIRED,
            self::PAYMENT_DISPUTED,
            self::DEBT_RECORDED,
            self::ACCOUNT_PAYMENT_RECEIVED,
            self::STORE_ORDER_PLACED,
            self::STORE_ORDER_PAID,
            self::STORE_ORDER_PREPARING,
            self::STORE_ORDER_SHIPPED,
            self::STORE_ORDER_TRACKING_CHANGED,
            self::STORE_ORDER_DELIVERED,
            self::STORE_ORDER_CANCELLED,
            self::STORE_ORDER_EXPIRED,
            self::STORE_ORDER_RETURN_ASKED,
            self::STORE_ORDER_RETURN_ACCEPTED,
            self::STORE_ORDER_RETURN_REFUSED,
            self::STORE_ORDER_RETURN_RECEIVED,
            self::STORE_ORDER_REFUNDED,
            self::STORE_ORDER_REFUND_FAILED,
            self::OFFER_SENT,
            self::OFFER_SEEN,
            self::OFFER_ACCEPTED,
            self::OFFER_DECLINED,
            self::OFFER_EXPIRED,
            self::OFFER_DEPOSIT_PAID,
            self::OFFER_WORK_DONE,
            self::OFFER_REST_DUE,
            self::OFFER_PAID,
            self::OFFER_CANCELLED,
            self::OFFER_REFUNDED,
            self::OFFER_REFUND_FAILED,
            self::CREDITS_PURCHASED,
            self::CREDITS_LOW,
            self::CREDITS_OVER_QUOTA,
            self::CUSTOMER_BLOCKED,
            self::CUSTOMER_UNBLOCKED,
            self::ENTITLEMENT_UPDATED,
            self::PRICE_CHANGE_SCHEDULED,
            self::CAMPAIGN_STARTED,
            self::CAMPAIGN_ENDED,
            self::CONTRACT_ACCEPTED,
            self::CONTRACT_VERSION_PUBLISHED,
            self::CONTRACT_WITHDRAWAL_REQUESTED,
            self::CONTRACT_WITHDRAWAL_DECIDED,
            self::PLAN_CREATED,
            self::PLAN_VERSION_PUBLISHED,
        ];
    }
}
