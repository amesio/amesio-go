// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesReadOneCommand creates a command for Read a single workspace.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.getWorkspace
func NewClientV1WorkspacesReadOneCommand(input amesio.ClientV1WorkspacesReadOneInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
