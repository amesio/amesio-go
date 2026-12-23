// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1FinanceReadWorkspacePaymentsCommand creates a command for List a workspace's payments (paginated).
//
// See: https://amesio.com/business/docs/api/operation/client.v1.finance.listWorkspacePayments
func NewClientV1FinanceReadWorkspacePaymentsCommand(input amesio.ClientV1FinanceReadWorkspacePaymentsInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/payments",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
