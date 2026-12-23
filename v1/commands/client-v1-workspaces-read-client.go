// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesReadClientCommand creates a command for Read a workspace client by ID.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.readWorkspaceClient
func NewClientV1WorkspacesReadClientCommand(input amesio.ClientV1WorkspacesReadClientInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/clients/{clientId}",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
