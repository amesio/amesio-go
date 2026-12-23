// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesReadWorkspaceStaffCommand creates a command for List the members of a workspace.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.listWorkspaceStaff
func NewClientV1WorkspacesReadWorkspaceStaffCommand(input amesio.ClientV1WorkspacesReadWorkspaceStaffInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/staff",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
