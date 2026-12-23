// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesCreateClientCommand creates a command for Create a workspace client.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.createWorkspaceClient
func NewClientV1WorkspacesCreateClientCommand(input amesio.ClientV1WorkspacesCreateClientInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/clients",
		Method:  "post",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
		Body:    input.Body,
	}
}
