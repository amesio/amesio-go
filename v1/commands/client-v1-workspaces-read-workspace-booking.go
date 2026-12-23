// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesReadWorkspaceBookingCommand creates a command for Read one booking of a workspace by ID.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.readWorkspaceBooking
func NewClientV1WorkspacesReadWorkspaceBookingCommand(input amesio.ClientV1WorkspacesReadWorkspaceBookingInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/bookings/{bookingId}",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
