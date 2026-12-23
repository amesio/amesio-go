// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesListClientsCommand creates a command for List workspace clients.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.listWorkspaceClients
func NewClientV1WorkspacesListClientsCommand(input amesio.ClientV1WorkspacesListClientsInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/clients",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
