// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesMarkNoShowCommand creates a command for Mark a booking as no-show.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.markNoShow
func NewClientV1WorkspacesMarkNoShowCommand(input amesio.ClientV1WorkspacesMarkNoShowInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/bookings/{bookingId}/no-show",
		Method:  "post",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
		Body:    input.Body,
	}
}
