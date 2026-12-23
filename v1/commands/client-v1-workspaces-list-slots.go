// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesListSlotsCommand creates a command for List the times a service can be booked.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.listWorkspaceSlots
func NewClientV1WorkspacesListSlotsCommand(input amesio.ClientV1WorkspacesListSlotsInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/slots",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
