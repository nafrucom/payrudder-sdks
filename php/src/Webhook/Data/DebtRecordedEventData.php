<?php

declare(strict_types=1);

namespace Payrudder\Webhook\Data;

use Payrudder\Internal\Cast;

/**
 * The `data` of `debt.recorded`: a debt that is no invoice was brought into a customer's account. Its later events are `invoice.*`, with the same `invoiceId`.
 * Read it with `WebhookEvent::dataAs(DebtRecordedEventData::class)`. Money is an int of minor units.
 */
final class DebtRecordedEventData implements EventData
{
    /**
     * @param ?string $dueOn YYYY-MM-DD, null when no last day to pay was given
     * @param ?string $reference your own reference of the debt, when the list gave one
     */
    public function __construct(
        public readonly string $invoiceId,
        public readonly string $number,
        public readonly string $customerId,
        public readonly string $customerExternalId,
        public readonly string $currency,
        public readonly int $amountMinor,
        public readonly string $description,
        public readonly string $environment,
        public readonly ?string $dueOn = null,
        public readonly ?string $reference = null,
    ) {}

    /**
     * @param array<string,mixed> $data
     */
    public static function fromArray(array $data): self
    {
        return new self(
            invoiceId: Cast::string($data['invoice_id'] ?? null) ?? '',
            number: Cast::string($data['number'] ?? null) ?? '',
            customerId: Cast::string($data['customer_id'] ?? null) ?? '',
            customerExternalId: Cast::string($data['customer_external_id'] ?? null) ?? '',
            currency: Cast::string($data['currency'] ?? null) ?? '',
            amountMinor: Cast::int($data['amount_minor'] ?? null) ?? 0,
            description: Cast::string($data['description'] ?? null) ?? '',
            environment: Cast::string($data['environment'] ?? null) ?? '',
            dueOn: Cast::string($data['due_on'] ?? null),
            reference: Cast::string($data['reference'] ?? null),
        );
    }
}
