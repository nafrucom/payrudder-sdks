<?php

declare(strict_types=1);

namespace Payrudder\Webhook\Data;

use Payrudder\Internal\Cast;

/**
 * The `data` of `account_payment.received`: money came for a customer's account. One event for each payment, whatever it paid.
 * Read it with `WebhookEvent::dataAs(AccountPaymentReceivedEventData::class)`. Money is an int of minor units.
 */
final class AccountPaymentReceivedEventData implements EventData
{
    /**
     * @param string $method cash, bank_transfer, other or online
     * @param int $creditMinor what is left of it as the customer's credit
     * @param list<array<string,mixed>> $paid the debts it paid, in full or in part: invoice_id, number and amount_minor (a decimal string)
     */
    public function __construct(
        public readonly string $paymentId,
        public readonly string $number,
        public readonly string $customerId,
        public readonly string $customerExternalId,
        public readonly string $method,
        public readonly int $amountMinor,
        public readonly string $currency,
        public readonly string $receivedTime,
        public readonly string $reference,
        public readonly int $creditMinor,
        public readonly array $paid,
        public readonly string $environment,
    ) {}

    /**
     * @param array<string,mixed> $data
     */
    public static function fromArray(array $data): self
    {
        $paid = [];
        foreach (Cast::list($data['paid'] ?? null) ?? [] as $item) {
            $map = Cast::map($item);
            if ($map !== null) {
                $paid[] = $map;
            }
        }

        return new self(
            paymentId: Cast::string($data['payment_id'] ?? null) ?? '',
            number: Cast::string($data['number'] ?? null) ?? '',
            customerId: Cast::string($data['customer_id'] ?? null) ?? '',
            customerExternalId: Cast::string($data['customer_external_id'] ?? null) ?? '',
            method: Cast::string($data['method'] ?? null) ?? '',
            amountMinor: Cast::int($data['amount_minor'] ?? null) ?? 0,
            currency: Cast::string($data['currency'] ?? null) ?? '',
            receivedTime: Cast::string($data['received_time'] ?? null) ?? '',
            reference: Cast::string($data['reference'] ?? null) ?? '',
            creditMinor: Cast::int($data['credit_minor'] ?? null) ?? 0,
            paid: $paid,
            environment: Cast::string($data['environment'] ?? null) ?? '',
        );
    }
}
