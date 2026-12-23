// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesRejectBookingCommand creates a command for Reject a workspace booking.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.rejectBooking
func NewClientV1WorkspacesRejectBookingCommand(input amesio.ClientV1WorkspacesRejectBookingInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/bookings/{bookingId}/reject",
		Method:  "post",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
		Body:    input.Body,
	}
}
