// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesCreateBookingCommand creates a command for Book a service for a client.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.createWorkspaceBooking
func NewClientV1WorkspacesCreateBookingCommand(input amesio.ClientV1WorkspacesCreateBookingInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/bookings",
		Method:  "post",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
		Body:    input.Body,
	}
}
