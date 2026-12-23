// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesRescheduleBookingCommand creates a command for Move a booking to a new range.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.rescheduleBooking
func NewClientV1WorkspacesRescheduleBookingCommand(input amesio.ClientV1WorkspacesRescheduleBookingInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/bookings/{bookingId}/reschedule",
		Method:  "post",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
		Body:    input.Body,
	}
}
