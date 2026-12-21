<?php

declare(strict_types=1);

namespace Payrudder\Webhook\Data;

use Payrudder\Internal\Cast;

/**
 * The `data` of `credits.over_quota`: the customer used a hard limit of the meter and its credits started paying for the usage over it (once per meter and
 * quota window). Credit amounts are decimal strings.
 * Read it with `WebhookEvent::dataAs(CreditsOverQuotaEventData::class)`.
 */
final class CreditsOverQuotaEventData implements EventData
{
    public function __construct(
        public readonly string $customerId,
        public readonly string $meterCode,
        public readonly string $windowId,
        public readonly string $creditsPerUnit,
        public readonly string $available,
        public readonly ?string $customerExternalId = null,
    ) {}

    /**
     * @param array<string,mixed> $data
     */
    public static function fromArray(array $data): self
    {
        return new self(
            customerId: Cast::string($data['customer_id'] ?? null) ?? '',
            meterCode: Cast::string($data['meter_code'] ?? null) ?? '',
            windowId: Cast::string($data['window_id'] ?? null) ?? '',
            creditsPerUnit: Cast::string($data['credits_per_unit'] ?? null) ?? '',
            available: Cast::string($data['available'] ?? null) ?? '',
            customerExternalId: Cast::string($data['customer_external_id'] ?? null),
        );
    }
}
