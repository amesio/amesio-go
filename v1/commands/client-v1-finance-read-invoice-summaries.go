// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1FinanceReadInvoiceSummariesCommand creates a command for List a workspace's invoices without the payer (paginated).
//
// See: https://amesio.com/business/docs/api/operation/client.v1.finance.listWorkspaceInvoiceSummaries
func NewClientV1FinanceReadInvoiceSummariesCommand(input amesio.ClientV1FinanceReadInvoiceSummariesInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/invoice-summaries",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
