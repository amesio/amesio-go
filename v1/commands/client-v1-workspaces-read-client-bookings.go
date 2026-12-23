// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesReadClientBookingsCommand creates a command for List a client's bookings.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.listWorkspaceClientBookings
func NewClientV1WorkspacesReadClientBookingsCommand(input amesio.ClientV1WorkspacesReadClientBookingsInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/clients/{clientId}/bookings",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
