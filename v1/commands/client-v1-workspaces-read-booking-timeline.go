// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesReadBookingTimelineCommand creates a command for Read the history of a booking.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.readBookingTimeline
func NewClientV1WorkspacesReadBookingTimelineCommand(input amesio.ClientV1WorkspacesReadBookingTimelineInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/bookings/{bookingId}/timeline",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
