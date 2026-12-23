// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1FinanceReadInvoiceSummaryCommand creates a command for Get one workspace invoice without the payer.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.finance.getWorkspaceInvoiceSummary
func NewClientV1FinanceReadInvoiceSummaryCommand(input amesio.ClientV1FinanceReadInvoiceSummaryInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/invoice-summaries/{invoiceId}",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
