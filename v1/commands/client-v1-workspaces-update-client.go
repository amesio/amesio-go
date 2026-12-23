// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesUpdateClientCommand creates a command for Change a client.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.updateClient
func NewClientV1WorkspacesUpdateClientCommand(input amesio.ClientV1WorkspacesUpdateClientInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/clients/{clientId}",
		Method:  "patch",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
		Body:    input.Body,
	}
}
