// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package view

type (
	// CreateChargeRequest is the body of POST /api/v1/charges.
	CreateChargeRequest struct {
		RequestID string `json:"requestId"`
		Org       string `json:"org"`
		User      string `json:"user"`
		Credits   int64  `json:"credits"`
		Operation string `json:"operation"`
	}

	// Charge is a charge's outcome.
	Charge struct {
		RequestID string `json:"requestId"`
		Charged   bool   `json:"charged"`
		// Limited is false while the service's credit limiting is off.
		Limited bool `json:"limited"`
		// Reason is why the charge was refused: "org_limit" or
		// "user_limit" (a window of the plan is full), or "no_plan".
		Reason string `json:"reason,omitempty"`
		// RenewsAt is when the window that refused the charge resets.
		RenewsAt string `json:"renewsAt,omitempty"`
		// Balance is the user's unexpired grant credits after the charge.
		Balance *int64 `json:"balance,omitempty"`
		// Available is what the user can still spend; left out while the
		// plan has no limit.
		Available *int64 `json:"available,omitempty"`
	}

	// CreateRefundRequest is the body of POST /api/v1/refunds.
	CreateRefundRequest struct {
		// RequestID is the refund's own request ID.
		RequestID       string `json:"requestId"`
		ChargeRequestID string `json:"chargeRequestId"`
	}

	// Refund is a refunded charge.
	Refund struct {
		RequestID       string `json:"requestId"`
		ChargeRequestID string `json:"chargeRequestId"`
		Limited         bool   `json:"limited"`
		// Credits is what was given back; credits of expired buckets are
		// not.
		Credits    int64  `json:"credits"`
		RefundedAt string `json:"refundedAt,omitempty"`
		Balance    *int64 `json:"balance,omitempty"`
		// Available is what the user can spend after the refund; left
		// out while the plan has no limit.
		Available *int64 `json:"available,omitempty"`
	}
)
