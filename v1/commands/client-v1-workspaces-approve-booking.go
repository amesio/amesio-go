// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesApproveBookingCommand creates a command for Approve a workspace booking.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.approveBooking
func NewClientV1WorkspacesApproveBookingCommand(input amesio.ClientV1WorkspacesApproveBookingInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/bookings/{bookingId}/approve",
		Method:  "post",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
		Body:    input.Body,
	}
}
