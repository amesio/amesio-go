// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesReadServiceTypeCommand creates a command for Read one service.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.readServiceType
func NewClientV1WorkspacesReadServiceTypeCommand(input amesio.ClientV1WorkspacesReadServiceTypeInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/service-types/{serviceTypeId}",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
