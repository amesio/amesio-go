// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesReadWorkspaceBookingsCommand creates a command for List bookings for a workspace (paginated).
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.listWorkspaceBookings
func NewClientV1WorkspacesReadWorkspaceBookingsCommand(input amesio.ClientV1WorkspacesReadWorkspaceBookingsInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/bookings",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
