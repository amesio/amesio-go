// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesCancelBookingCommand creates a command for Cancel a booking of the workspace.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.cancelWorkspaceBooking
func NewClientV1WorkspacesCancelBookingCommand(input amesio.ClientV1WorkspacesCancelBookingInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/bookings/{bookingId}/cancel",
		Method:  "post",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
