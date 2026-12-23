// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesUpsertClientCommand creates a command for Find a client by email, phone or external reference, and fill it or create it.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.upsertWorkspaceClient
func NewClientV1WorkspacesUpsertClientCommand(input amesio.ClientV1WorkspacesUpsertClientInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/clients/upsert",
		Method:  "post",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
		Body:    input.Body,
	}
}
