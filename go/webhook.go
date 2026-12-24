package payrudder

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Header names of a webhook delivery.
const (
	// WebhookSignatureHeader carries t=<unix>,v1=<hex>[,v1=<hex>].
	WebhookSignatureHeader = "Payrudder-Signature"
	WebhookEventIDHeader   = "Payrudder-Event-Id"
	WebhookEventTypeHeader = "Payrudder-Event-Type"
	WebhookAttemptHeader   = "Payrudder-Delivery-Attempt"

	// DefaultWebhookTolerance is how far the signed timestamp may be from the local clock.
	DefaultWebhookTolerance = 5 * time.Minute
)

// Event types a webhook endpoint can receive (docs/16-webhooks.md).
const (
	EventInvoiceFinalized                = "invoice.finalized"
	EventInvoicePaid                     = "invoice.paid"
	EventInvoicePaymentFailed            = "invoice.payment_failed"
	EventInvoiceVoided                   = "invoice.voided"
	EventInvoiceUncollectible            = "invoice.uncollectible"
	EventEInvoiceIssued                  = "e_invoice.issued"
	EventEInvoiceFailed                  = "e_invoice.failed"
	EventEInvoiceCancelled               = "e_invoice.cancelled"
	EventCreditNoteCreated               = "credit_note.created"
	EventCreditNoteRefunded              = "credit_note.refunded"      //nolint:gosec // an event type
	EventCreditNoteRefundFailed          = "credit_note.refund_failed" //nolint:gosec // an event type
	EventSubscriptionCreated             = "subscription.created"
	EventSubscriptionChanged             = "subscription.changed"
	EventSubscriptionChangeScheduled     = "subscription.change_scheduled"
	EventSubscriptionCancelled           = "subscription.cancelled"
	EventSubscriptionCancellationSet     = "subscription.cancellation_scheduled"
	EventSubscriptionCancellationDropped = "subscription.cancellation_withdrawn"
	EventSubscriptionPaused              = "subscription.paused"
	EventSubscriptionResumed             = "subscription.resumed"
	EventSubscriptionMovedToProvider     = "subscription.moved_to_provider"
	EventSubscriptionTrialWillEnd        = "subscription.trial_will_end"
	EventSubscriptionUpdated             = "subscription.updated"
	EventPaymentLinkCreated              = "payment_link.created"
	EventPaymentLinkPaid                 = "payment_link.paid"
	EventPaymentLinkExpired              = "payment_link.expired"
	EventPaymentDisputed                 = "payment.disputed"
	EventDebtRecorded                    = "debt.recorded"
	EventAccountPaymentReceived          = "account_payment.received"
	EventStoreOrderPlaced                = "store_order.placed"
	EventStoreOrderPaid                  = "store_order.paid"
	EventStoreOrderPreparing             = "store_order.preparing"
	EventStoreOrderShipped               = "store_order.shipped"
	EventStoreOrderTrackingChanged       = "store_order.tracking_changed"
	EventStoreOrderDelivered             = "store_order.delivered"
	EventStoreOrderCancelled             = "store_order.cancelled"
	EventStoreOrderExpired               = "store_order.expired"
	EventStoreOrderReturnAsked           = "store_order.return_asked"
	EventStoreOrderReturnAccepted        = "store_order.return_accepted"
	EventStoreOrderReturnRefused         = "store_order.return_refused"
	EventStoreOrderReturnReceived        = "store_order.return_received"
	EventStoreOrderRefunded              = "store_order.refunded"
	EventStoreOrderRefundFailed          = "store_order.refund_failed"
	EventOfferSent                       = "offer.sent"
	EventOfferSeen                       = "offer.seen"
	EventOfferAccepted                   = "offer.accepted"
	EventOfferDeclined                   = "offer.declined"
	EventOfferExpired                    = "offer.expired"
	EventOfferDepositPaid                = "offer.deposit_paid"
	EventOfferWorkDone                   = "offer.work_done"
	EventOfferRestDue                    = "offer.rest_due"
	EventOfferPaid                       = "offer.paid"
	EventOfferCancelled                  = "offer.cancelled"
	EventOfferRefunded                   = "offer.refunded"
	EventOfferRefundFailed               = "offer.refund_failed"
	EventCreditsPurchased                = "credits.purchased"
	EventCreditsLow                      = "credits.low"
	EventCreditsOverQuota                = "credits.over_quota"
	EventCustomerBlocked                 = "customer.blocked"
	EventCustomerUnblocked               = "customer.unblocked"
	EventEntitlementUpdated              = "entitlement.updated"
	EventPriceChangeScheduled            = "price_change.scheduled"
	EventCampaignStarted                 = "campaign.started"
	EventCampaignEnded                   = "campaign.ended"
	EventContractAccepted                = "contract.accepted"
	EventContractVersionPublished        = "contract.version_published"
	EventContractWithdrawalRequested     = "contract.withdrawal_requested"
	EventContractWithdrawalDecided       = "contract.withdrawal_decided"
	EventPlanCreated                     = "plan.created"
	EventPlanVersionPublished            = "plan.version_published"
	// EventPing is what POST /v1/webhook-endpoints/{id}/test sends.
	EventPing = "ping"
)

// WebhookEventTypes lists every type above except ping, for building an endpoint's subscription list.
var WebhookEventTypes = []string{
	EventInvoiceFinalized, EventInvoicePaid, EventInvoicePaymentFailed, EventInvoiceVoided, EventInvoiceUncollectible,
	EventEInvoiceIssued, EventEInvoiceFailed, EventEInvoiceCancelled,
	EventCreditNoteCreated, EventCreditNoteRefunded, EventCreditNoteRefundFailed,
	EventSubscriptionCreated, EventSubscriptionChanged, EventSubscriptionChangeScheduled, EventSubscriptionCancelled,
	EventSubscriptionCancellationSet, EventSubscriptionCancellationDropped, EventSubscriptionPaused,
	EventSubscriptionResumed, EventSubscriptionMovedToProvider, EventSubscriptionTrialWillEnd, EventSubscriptionUpdated,
	EventPaymentLinkCreated, EventPaymentLinkPaid, EventPaymentLinkExpired, EventPaymentDisputed,
	EventDebtRecorded, EventAccountPaymentReceived,
	EventStoreOrderPlaced, EventStoreOrderPaid, EventStoreOrderPreparing, EventStoreOrderShipped, EventStoreOrderTrackingChanged, EventStoreOrderDelivered, EventStoreOrderCancelled,
	EventStoreOrderExpired, EventStoreOrderReturnAsked, EventStoreOrderReturnAccepted, EventStoreOrderReturnRefused, EventStoreOrderReturnReceived, EventStoreOrderRefunded, EventStoreOrderRefundFailed,
	EventOfferSent, EventOfferSeen, EventOfferAccepted, EventOfferDeclined, EventOfferExpired, EventOfferDepositPaid, EventOfferWorkDone, EventOfferRestDue, EventOfferPaid, EventOfferCancelled, EventOfferRefunded, EventOfferRefundFailed,
	EventCreditsPurchased, EventCreditsLow, EventCreditsOverQuota,
	EventCustomerBlocked, EventCustomerUnblocked,
	EventEntitlementUpdated,
	EventPriceChangeScheduled,
	EventCampaignStarted, EventCampaignEnded,
	EventContractAccepted, EventContractVersionPublished, EventContractWithdrawalRequested, EventContractWithdrawalDecided,
	EventPlanCreated, EventPlanVersionPublished,
}

// Reasons a delivery is refused. Test with errors.Is.
var (
	// ErrWebhookHeader means the signature header is missing or malformed.
	ErrWebhookHeader = errors.New("payrudder: malformed webhook signature header")
	// ErrWebhookTimestamp means the signed time is further from now than the tolerance (a replay, or a wrong clock).
	ErrWebhookTimestamp = errors.New("payrudder: webhook timestamp outside the tolerance")
	// ErrWebhookSignature means no v1 signature matches the payload: wrong secret or a changed body.
	ErrWebhookSignature = errors.New("payrudder: webhook signature does not match")
)

// VerifyWebhook checks the Payrudder-Signature header of a delivery against its raw body: HMAC-SHA256 of
// "<t>.<payload>" with the endpoint secret (whsec_...), compared in constant time. Any of the v1 signatures may match,
// which is how a delivery stays valid while a rotated secret is still accepted. A timestamp more than tolerance from
// the local clock is refused; tolerance 0 means five minutes.
//
// payload must be the exact bytes received, not a re-encoded JSON value.
func VerifyWebhook(payload []byte, header, secret string, tolerance time.Duration) error {
	return VerifyWebhookAt(payload, header, secret, tolerance, time.Now())
}

// VerifyWebhookAt is VerifyWebhook with an explicit clock, for tests.
func VerifyWebhookAt(payload []byte, header, secret string, tolerance time.Duration, now time.Time) error {
	if tolerance <= 0 {
		tolerance = DefaultWebhookTolerance
	}
	ts, sigs, err := parseSignatureHeader(header)
	if err != nil {
		return err
	}
	if diff := now.Sub(time.Unix(ts, 0)); diff > tolerance || diff < -tolerance {
		return ErrWebhookTimestamp
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(ts, 10)))
	mac.Write([]byte{'.'})
	mac.Write(payload)
	want := mac.Sum(nil)
	matched := false
	for _, s := range sigs {
		// Every signature is compared so the time does not tell which one matched.
		if hmac.Equal(s, want) {
			matched = true
		}
	}
	if !matched {
		return ErrWebhookSignature
	}
	return nil
}

func parseSignatureHeader(h string) (int64, [][]byte, error) {
	var ts int64
	haveTS := false
	var sigs [][]byte
	for _, part := range strings.Split(h, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		switch k {
		case "t":
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return 0, nil, fmt.Errorf("%w: bad timestamp", ErrWebhookHeader)
			}
			if !haveTS {
				ts, haveTS = n, true
			}
		case "v1":
			// A value that is not hex cannot match; skip it rather than refuse a header that has another good one.
			if b, err := hex.DecodeString(v); err == nil {
				sigs = append(sigs, b)
			}
		}
	}
	if !haveTS {
		return 0, nil, fmt.Errorf("%w: no t", ErrWebhookHeader)
	}
	if len(sigs) == 0 {
		return 0, nil, fmt.Errorf("%w: no v1 signature", ErrWebhookHeader)
	}
	return ts, sigs, nil
}

// WebhookEvent is the envelope of a delivery.
type WebhookEvent struct {
	// ID identifies the event; deliveries are at least once, so ignore an ID you have handled.
	ID string `json:"id"`
	// Type is one of the Event* constants.
	Type string `json:"type"`
	// Created is when the event happened.
	Created time.Time `json:"created"`
	// TenantID is the tenant (sandbox or live) the event belongs to.
	TenantID string `json:"tenant_id"`
	// Data is the event's payload; read it with DecodeData.
	Data json.RawMessage `json:"data"`
}

// DecodeData reads Data into v, for example *InvoiceEventData.
func (e *WebhookEvent) DecodeData(v any) error {
	if err := json.Unmarshal(e.Data, v); err != nil {
		return fmt.Errorf("payrudder: decode %s data: %w", e.Type, err)
	}
	return nil
}

// ConstructEvent verifies a delivery (see VerifyWebhook) and parses its body.
func ConstructEvent(payload []byte, header, secret string, tolerance time.Duration) (*WebhookEvent, error) {
	if err := VerifyWebhook(payload, header, secret, tolerance); err != nil {
		return nil, err
	}
	var ev WebhookEvent
	if err := json.Unmarshal(payload, &ev); err != nil {
		return nil, fmt.Errorf("payrudder: decode webhook event: %w", err)
	}
	return &ev, nil
}

// InvoiceEventData is the data of invoice.* events.
type InvoiceEventData struct {
	InvoiceID          string `json:"invoice_id"`
	Number             string `json:"number"`
	CustomerID         string `json:"customer_id"`
	CustomerExternalID string `json:"customer_external_id"`
	PeriodID           string `json:"period_id"`
	Currency           string `json:"currency"`
	TotalMinor         Int64  `json:"total_minor"`
	Status             string `json:"status"`
	Environment        string `json:"environment"`
	// TaxMinor and NetMinor are set on invoice.paid: the net is the total less its TAX lines.
	TaxMinor Int64 `json:"tax_minor,omitempty"`
	NetMinor Int64 `json:"net_minor,omitempty"`
	// OrderRef is your order number and LinkID the payment link the invoice came from: set when the link has an order_ref.
	OrderRef string `json:"order_ref,omitempty"`
	LinkID   string `json:"link_id,omitempty"`
	// NextAttemptAt is when the charge of an invoice.payment_failed is tried again by itself (RFC 3339); empty when the customer has to pay, or when it was the last try.
	NextAttemptAt string `json:"next_attempt_at,omitempty"`
	// Claim is true for a debt that is no invoice (debt.recorded).
	Claim bool `json:"claim,omitempty"`
	// AccountPaymentID is set on an invoice.paid that was paid from the customer's account: the PaymentID of account_payment.received, the same for all debts it paid.
	AccountPaymentID string `json:"account_payment_id,omitempty"`
}

// EInvoiceEventData is the data of e_invoice.* events: what became of a legal e-document. Read it with GetEInvoice.
type EInvoiceEventData struct {
	EInvoiceID   string `json:"e_invoice_id"`
	Kind         string `json:"kind"`
	InvoiceID    string `json:"invoice_id"`
	CreditNoteID string `json:"credit_note_id,omitempty"`
	// Number is Payrudder's invoice or credit note number, LegalNumber that of the legal document (empty when it was never issued).
	Number       string `json:"number"`
	LegalNumber  string `json:"legal_number"`
	Status       string `json:"status"`
	DocumentType string `json:"document_type"`
	Provider     string `json:"provider"`
	Environment  string `json:"environment"`
	// ErrorKey is set on e_invoice.failed.
	ErrorKey string `json:"error_key,omitempty"`
}

// CreditNoteEventData is the data of credit_note.* events.
type CreditNoteEventData struct {
	CreditNoteID       string `json:"credit_note_id"`
	Number             string `json:"number"`
	InvoiceID          string `json:"invoice_id"`
	InvoiceNumber      string `json:"invoice_number"`
	CustomerID         string `json:"customer_id"`
	CustomerExternalID string `json:"customer_external_id"`
	Currency           string `json:"currency"`
	TotalMinor         Int64  `json:"total_minor"`
	Reason             string `json:"reason"`
	// Disposition is credit or refund.
	Disposition string `json:"disposition"`
	RefundState string `json:"refund_state,omitempty"`
	RefundError string `json:"refund_error,omitempty"`
}

// SubscriptionEventData is the data of subscription.* events.
type SubscriptionEventData struct {
	Subscription           Subscription    `json:"subscription"`
	PreviousSubscriptionID string          `json:"previous_subscription_id,omitempty"`
	Quote                  json.RawMessage `json:"quote,omitempty"`
	ToProvider             string          `json:"to_provider,omitempty"`
	CreditedMinor          Int64           `json:"credited_minor,omitempty"`
}

// PaymentLinkEventData is the data of payment_link.* events.
type PaymentLinkEventData struct {
	LinkID             string `json:"link_id"`
	Kind               string `json:"kind"`
	InvoiceID          string `json:"invoice_id,omitempty"`
	InvoiceNumber      string `json:"invoice_number,omitempty"`
	AmountMinor        Int64  `json:"amount_minor,omitempty"`
	TotalMinor         Int64  `json:"total_minor,omitempty"`
	Currency           string `json:"currency,omitempty"`
	Description        string `json:"description,omitempty"`
	CustomerExternalID string `json:"customer_external_id,omitempty"`
	SingleUse          bool   `json:"single_use,omitempty"`
	PaidCount          int    `json:"paid_count,omitempty"`
	// ExpiresAt is an RFC 3339 time.
	ExpiresAt string `json:"expires_at,omitempty"`
	// OrderRef is your order number, set on payment_link.paid when the link has one.
	OrderRef string `json:"order_ref,omitempty"`
}

// StoreOrderEventData is the data of store_order.* events: one step of a store order. Read the buyer, the address and the items with GetStoreOrder.
type StoreOrderEventData struct {
	OrderID     string `json:"order_id"`
	OrderNumber string `json:"order_number"`
	// Status is where the order stood after the step.
	Status string `json:"status"`
	// LinkID is its payment link: the link_id of payment_link.paid and invoice.paid.
	LinkID string `json:"link_id"`
	// CustomerExternalID is your customer when you made the order; empty for one placed in the store.
	CustomerExternalID string `json:"customer_external_id"`
	Currency           string `json:"currency"`
	TotalMinor         Int64  `json:"total_minor"`
	// ReturnID is the return a store_order.return_* event is about.
	ReturnID string `json:"return_id,omitempty"`
	// AmountMinor is what was given back, on store_order.refunded and store_order.refund_failed.
	AmountMinor Int64  `json:"amount_minor,omitempty"`
	Carrier     string `json:"carrier,omitempty"`
	Tracking    string `json:"tracking,omitempty"`
	TrackingURL string `json:"tracking_url,omitempty"`
	Note        string `json:"note,omitempty"`
}

// OfferEventData is the data of offer.* events: one step of an offer. Read the customer, the items and the invoices with GetOffer.
type OfferEventData struct {
	OfferID     string `json:"offer_id"`
	OfferNumber string `json:"offer_number"`
	// Status is where the offer stood after the step.
	Status string `json:"status"`
	// CustomerExternalID may be empty until somebody accepts an offer made to a name.
	CustomerExternalID string `json:"customer_external_id"`
	Currency           string `json:"currency"`
	TotalMinor         Int64  `json:"total_minor"`
	DepositMinor       Int64  `json:"deposit_minor"`
	// AmountMinor is what was paid, is due now or was given back, by the event's type.
	AmountMinor Int64  `json:"amount_minor,omitempty"`
	Note        string `json:"note,omitempty"`
}

// CreditsEventData is the data of credits.purchased, credits.low and credits.over_quota.
type CreditsEventData struct {
	CustomerID         string `json:"customer_id"`
	CustomerExternalID string `json:"customer_external_id"`
	Balance            Int64  `json:"balance"`
	// Available is the balance less what holds set aside: set on credits.low and credits.over_quota.
	Available Int64 `json:"available,omitempty"`
	// Threshold is set on credits.low.
	Threshold Int64 `json:"threshold,omitempty"`
	// MeterCode, WindowID and CreditsPerUnit are set on credits.over_quota: the customer used a hard limit of the meter and its credits started paying for
	// the usage over it, CreditsPerUnit a unit, in the quota window WindowID.
	MeterCode      string `json:"meter_code,omitempty"`
	WindowID       string `json:"window_id,omitempty"`
	CreditsPerUnit Int64  `json:"credits_per_unit,omitempty"`
	// The rest is set on credits.purchased.
	Credits       Int64  `json:"credits,omitempty"`
	BonusCredits  Int64  `json:"bonus_credits,omitempty"`
	Quantity      int    `json:"quantity,omitempty"`
	PackID        string `json:"pack_id,omitempty"`
	PackName      string `json:"pack_name,omitempty"`
	LinkID        string `json:"link_id,omitempty"`
	InvoiceID     string `json:"invoice_id,omitempty"`
	InvoiceNumber string `json:"invoice_number,omitempty"`
	Currency      string `json:"currency,omitempty"`
	AmountMinor   Int64  `json:"amount_minor,omitempty"`
	// ExpiresAt is an RFC 3339 time, absent when the credits never expire.
	ExpiresAt string `json:"expires_at,omitempty"`
}

// PaymentDisputedEventData is the data of payment.disputed: one step of a case a customer opened with their bank about a payment (a case that opens and is later won or
// lost is two or three events, each once).
type PaymentDisputedEventData struct {
	InvoiceID          string `json:"invoice_id"`
	InvoiceNumber      string `json:"invoice_number"`
	CustomerExternalID string `json:"customer_external_id"`
	Provider           string `json:"provider"`
	// DisputeID is the provider's reference of the case, the same in every event about it.
	DisputeID   string `json:"dispute_id"`
	PaymentRef  string `json:"payment_ref"`
	AmountMinor Int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
	// Outcome is where the case stands: open, won or lost.
	Outcome string `json:"outcome"`
	// Formal is true for a chargeback, which takes the money back, and false for an inquiry or a warning ahead of one.
	Formal bool `json:"formal"`
	// Reason is the cardholder's, in the provider's words; it may be empty.
	Reason         string `json:"reason"`
	ProviderStatus string `json:"provider_status"`
	// EvidenceDueTime is an RFC 3339 time, set when the provider gives a date.
	EvidenceDueTime string `json:"evidence_due_time,omitempty"`
}

// DebtRecordedEventData is the data of debt.recorded: a debt that is no invoice was brought into a customer's account. Its later events are invoice.*, with the same InvoiceID.
type DebtRecordedEventData struct {
	InvoiceID          string `json:"invoice_id"`
	Number             string `json:"number"`
	CustomerID         string `json:"customer_id"`
	CustomerExternalID string `json:"customer_external_id"`
	Currency           string `json:"currency"`
	AmountMinor        Int64  `json:"amount_minor"`
	Description        string `json:"description"`
	// DueOn (YYYY-MM-DD) and Reference, your own, are empty when none was given.
	DueOn       string `json:"due_on,omitempty"`
	Reference   string `json:"reference,omitempty"`
	Environment string `json:"environment"`
}

// AccountPaymentReceivedEventData is the data of account_payment.received: money came for a customer's account, one event for each payment.
type AccountPaymentReceivedEventData struct {
	PaymentID          string `json:"payment_id"`
	Number             string `json:"number"`
	CustomerID         string `json:"customer_id"`
	CustomerExternalID string `json:"customer_external_id"`
	// Method is cash, bank_transfer, other or online.
	Method       string `json:"method"`
	AmountMinor  Int64  `json:"amount_minor"`
	Currency     string `json:"currency"`
	ReceivedTime string `json:"received_time"`
	Reference    string `json:"reference"`
	// CreditMinor is what is left of the payment as the customer's credit.
	CreditMinor Int64 `json:"credit_minor"`
	// Paid are the debts it paid, each in full or in part.
	Paid []struct {
		InvoiceID   string `json:"invoice_id"`
		Number      string `json:"number"`
		AmountMinor Int64  `json:"amount_minor"`
	} `json:"paid"`
	Environment string `json:"environment"`
}

// CustomerBlockEventData is the data of customer.blocked and customer.unblocked.
type CustomerBlockEventData struct {
	CustomerID         string `json:"customer_id"`
	CustomerExternalID string `json:"customer_external_id"`
	// Category and Reason are set on customer.blocked: why (fraud, chargeback, abuse, request, other, or empty) and the seller's own note.
	Category string `json:"category,omitempty"`
	Reason   string `json:"reason,omitempty"`
	// BlockedUntil is an RFC 3339 time, set on customer.blocked when the block ends by itself.
	BlockedUntil string `json:"blocked_until,omitempty"`
	// SuspendService is set on customer.blocked when the block also suspended the customer's service (every entitlement check answers not allowed). Absent: false.
	SuspendService bool `json:"suspend_service,omitempty"`
}

// EntitlementUpdatedEventData is the data of entitlement.updated: what the customer may use of a meter changed, so a cached entitlement is stale.
type EntitlementUpdatedEventData struct {
	CustomerExternalID string `json:"customer_external_id"`
	// MeterCode is the meter whose entitlement changed; empty: every meter of the customer.
	MeterCode string `json:"meter_code"`
}

// PriceChangeEventData is the data of price_change.scheduled: the price change (a run that scheduled at least one subscription) and what that run did.
type PriceChangeEventData struct {
	PriceChange WebhookPriceChange `json:"price_change"`
	// Scheduled and Skipped are the subscriptions the run that sent the event scheduled and left out.
	Scheduled int `json:"scheduled"`
	Skipped   int `json:"skipped"`
}

// PlanCreatedEventData is the data of plan.created: the plan as the API returns it.
type PlanCreatedEventData struct {
	Plan Plan `json:"plan"`
}

// PlanVersionPublishedEventData is the data of plan.version_published: the version as the API returns it.
type PlanVersionPublishedEventData struct {
	PlanVersion PlanVersion `json:"plan_version"`
}

// CampaignEventData is the data of campaign.started and campaign.ended: the campaign's promotion code and its coupon, as the API returns them.
type CampaignEventData struct {
	PromotionCode PromotionCode `json:"promotion_code"`
	Coupon        Coupon        `json:"coupon"`
}

// WebhookPriceChange is a price change in an event: as the API returns it, without the fields at their zero value.
type WebhookPriceChange struct {
	ID          string `json:"id"`
	PlanCode    string `json:"plan_code"`
	FromVersion int    `json:"from_version"`
	ToVersion   int    `json:"to_version"`
	NoticeDays  int    `json:"notice_days"`
	// EffectiveTime and CreateTime are RFC 3339 times: the first date a customer's price changes, and when the price change was made.
	EffectiveTime string `json:"effective_time"`
	// EffectiveFrom is the date the seller chose the new price to start from; empty when each subscription moves on its next renewal.
	EffectiveFrom string `json:"effective_from,omitempty"`
	State         string `json:"state"`
	CreatedBy     string `json:"created_by,omitempty"`
	CreateTime    string `json:"create_time"`
	WithdrawTime  string `json:"withdraw_time,omitempty"`
	WithdrawnBy   string `json:"withdrawn_by,omitempty"`
	// The subscriptions waiting, moved, withdrawn and skipped.
	Scheduled int `json:"scheduled,omitempty"`
	Applied   int `json:"applied,omitempty"`
	Withdrawn int `json:"withdrawn,omitempty"`
	Skipped   int `json:"skipped,omitempty"`
}

// ContractAcceptedEventData is the data of contract.accepted: one event for the versions a customer accepted together.
type ContractAcceptedEventData struct {
	GroupID        string `json:"group_id"`
	Source         string `json:"source"`
	AcceptedAt     string `json:"accepted_at"`
	SnapshotSHA256 string `json:"snapshot_sha256"`
	// CustomerID and CustomerExternalID are absent for a guest payment.
	CustomerID                   string `json:"customer_id,omitempty"`
	CustomerExternalID           string `json:"customer_external_id,omitempty"`
	ImmediateStartConsent        bool   `json:"immediate_start_consent"`
	WithdrawalWaiverAcknowledged bool   `json:"withdrawal_waiver_acknowledged"`
	Context                      struct {
		Kind string `json:"kind"`
		Ref  string `json:"ref"`
	} `json:"context"`
	Items []struct {
		AcceptanceID string `json:"acceptance_id"`
		Kind         string `json:"kind"`
		Audience     string `json:"audience"`
		VersionID    string `json:"version_id"`
		Version      int    `json:"version"`
		SHA256       string `json:"sha256"`
		Locale       string `json:"locale"`
	} `json:"items"`
}

// ContractVersionPublishedEventData is the data of contract.version_published.
type ContractVersionPublishedEventData struct {
	VersionID   string   `json:"version_id"`
	Kind        string   `json:"kind"`
	Audience    string   `json:"audience"`
	Number      int      `json:"number"`
	Material    bool     `json:"material"`
	SHA256      string   `json:"sha256"`
	Locales     []string `json:"locales"`
	PublishedAt string   `json:"published_at"`
}

// ContractWithdrawalRequestedEventData is the data of contract.withdrawal_requested.
type ContractWithdrawalRequestedEventData struct {
	WithdrawalID       string `json:"withdrawal_id"`
	CustomerID         string `json:"customer_id"`
	CustomerExternalID string `json:"customer_external_id"`
	SubscriptionID     string `json:"subscription_id"`
	InvoiceID          string `json:"invoice_id"`
	Source             string `json:"source"`
	ReceivedAt         string `json:"received_at"`
}

// ContractWithdrawalDecidedEventData is the data of contract.withdrawal_decided: the seller accepted or rejected a withdrawal, or marked an accepted one refunded.
type ContractWithdrawalDecidedEventData struct {
	WithdrawalID       string `json:"withdrawal_id"`
	CustomerID         string `json:"customer_id"`
	CustomerExternalID string `json:"customer_external_id"`
	SubscriptionID     string `json:"subscription_id"`
	InvoiceID          string `json:"invoice_id"`
	Status             string `json:"status"`
	DecidedBy          string `json:"decided_by"`
	DecidedAt          string `json:"decided_at"`
	Note               string `json:"note"`
}
