<?php

declare(strict_types=1);

namespace Payrudder\Webhook\Data;

use Payrudder\Internal\Cast;

/**
 * The `data` of `offer.*` events: one step of an offer. Read it with `WebhookEvent::dataAs(OfferEventData::class)`, and the customer, the items and the invoices with
 * `$client->offers->getOffer()`. Money is an int of minor units.
 */
final class OfferEventData implements EventData
{
    /**
     * @param string $status where the offer stood after the step
     * @param string $customerExternalId may be empty until somebody accepts an offer made to a name
     * @param ?int $amountMinor what was paid, is due now or was given back, by the event's type
     */
    public function __construct(
        public readonly string $offerId,
        public readonly string $offerNumber,
        public readonly string $status,
        public readonly string $customerExternalId,
        public readonly string $currency,
        public readonly int $totalMinor,
        public readonly int $depositMinor,
        public readonly ?int $amountMinor = null,
        public readonly ?string $note = null,
    ) {}

    /**
     * @param array<string,mixed> $data
     */
    public static function fromArray(array $data): self
    {
        return new self(
            offerId: Cast::string($data['offer_id'] ?? null) ?? '',
            offerNumber: Cast::string($data['offer_number'] ?? null) ?? '',
            status: Cast::string($data['status'] ?? null) ?? '',
            customerExternalId: Cast::string($data['customer_external_id'] ?? null) ?? '',
            currency: Cast::string($data['currency'] ?? null) ?? '',
            totalMinor: Cast::int($data['total_minor'] ?? null) ?? 0,
            depositMinor: Cast::int($data['deposit_minor'] ?? null) ?? 0,
            amountMinor: Cast::int($data['amount_minor'] ?? null),
            note: Cast::string($data['note'] ?? null),
        );
    }
}
