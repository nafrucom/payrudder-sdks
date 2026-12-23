<?php

declare(strict_types=1);

namespace Payrudder\Webhook\Data;

use Payrudder\Internal\Cast;

/**
 * The `data` of `e_invoice.*` events: what became of a legal e-document. Read it with `WebhookEvent::dataAs(EInvoiceEventData::class)`.
 */
final class EInvoiceEventData implements EventData
{
    /**
     * @param string $number Payrudder's invoice or credit note number
     * @param string $legalNumber the number of the legal document; empty when it was never issued
     * @param ?string $errorKey why it failed, on `e_invoice.failed`
     */
    public function __construct(
        public readonly string $eInvoiceId,
        public readonly string $kind,
        public readonly string $invoiceId,
        public readonly string $number,
        public readonly string $status,
        public readonly string $documentType,
        public readonly string $provider,
        public readonly string $environment,
        public readonly string $legalNumber,
        public readonly ?string $creditNoteId = null,
        public readonly ?string $errorKey = null,
    ) {}

    /**
     * @param array<string,mixed> $data
     */
    public static function fromArray(array $data): self
    {
        return new self(
            eInvoiceId: Cast::string($data['e_invoice_id'] ?? null) ?? '',
            kind: Cast::string($data['kind'] ?? null) ?? '',
            invoiceId: Cast::string($data['invoice_id'] ?? null) ?? '',
            number: Cast::string($data['number'] ?? null) ?? '',
            status: Cast::string($data['status'] ?? null) ?? '',
            documentType: Cast::string($data['document_type'] ?? null) ?? '',
            provider: Cast::string($data['provider'] ?? null) ?? '',
            environment: Cast::string($data['environment'] ?? null) ?? '',
            legalNumber: Cast::string($data['legal_number'] ?? null) ?? '',
            creditNoteId: Cast::string($data['credit_note_id'] ?? null),
            errorKey: Cast::string($data['error_key'] ?? null),
        );
    }
}
