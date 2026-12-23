// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesArchiveClientCommand creates a command for Archive a client.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.archiveClient
func NewClientV1WorkspacesArchiveClientCommand(input amesio.ClientV1WorkspacesArchiveClientInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/clients/{clientId}",
		Method:  "delete",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
