// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesCheckInBookingCommand creates a command for Check a booking in at the front desk.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.checkInBooking
func NewClientV1WorkspacesCheckInBookingCommand(input amesio.ClientV1WorkspacesCheckInBookingInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/bookings/{bookingId}/check-in",
		Method:  "post",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
