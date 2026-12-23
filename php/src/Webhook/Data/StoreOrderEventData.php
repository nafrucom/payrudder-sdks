<?php

declare(strict_types=1);

namespace Payrudder\Webhook\Data;

use Payrudder\Internal\Cast;

/**
 * The `data` of `store_order.*` events: one step of a store order. Read it with `WebhookEvent::dataAs(StoreOrderEventData::class)`, and the buyer, the address and the
 * items with `$client->store->getStoreOrder()`. Money is an int of minor units.
 */
final class StoreOrderEventData implements EventData
{
    /**
     * @param string $status where the order stood after the step
     * @param string $linkId its payment link: the link_id of `payment_link.paid` and `invoice.paid`
     * @param string $customerExternalId your customer when you made the order; empty for one placed in the store
     * @param ?string $returnId the return a `store_order.return_*` event is about
     * @param ?int $amountMinor what was given back, on `store_order.refunded` and `store_order.refund_failed`
     */
    public function __construct(
        public readonly string $orderId,
        public readonly string $orderNumber,
        public readonly string $status,
        public readonly string $linkId,
        public readonly string $customerExternalId,
        public readonly string $currency,
        public readonly int $totalMinor,
        public readonly ?string $returnId = null,
        public readonly ?int $amountMinor = null,
        public readonly ?string $carrier = null,
        public readonly ?string $tracking = null,
        public readonly ?string $trackingUrl = null,
        public readonly ?string $note = null,
    ) {}

    /**
     * @param array<string,mixed> $data
     */
    public static function fromArray(array $data): self
    {
        return new self(
            orderId: Cast::string($data['order_id'] ?? null) ?? '',
            orderNumber: Cast::string($data['order_number'] ?? null) ?? '',
            status: Cast::string($data['status'] ?? null) ?? '',
            linkId: Cast::string($data['link_id'] ?? null) ?? '',
            customerExternalId: Cast::string($data['customer_external_id'] ?? null) ?? '',
            currency: Cast::string($data['currency'] ?? null) ?? '',
            totalMinor: Cast::int($data['total_minor'] ?? null) ?? 0,
            returnId: Cast::string($data['return_id'] ?? null),
            amountMinor: Cast::int($data['amount_minor'] ?? null),
            carrier: Cast::string($data['carrier'] ?? null),
            tracking: Cast::string($data['tracking'] ?? null),
            trackingUrl: Cast::string($data['tracking_url'] ?? null),
            note: Cast::string($data['note'] ?? null),
        );
    }
}
