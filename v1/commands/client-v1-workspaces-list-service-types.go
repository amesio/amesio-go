// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WorkspacesListServiceTypesCommand creates a command for List workspace service types.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.listServiceTypes
func NewClientV1WorkspacesListServiceTypesCommand(input amesio.ClientV1WorkspacesListServiceTypesInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/service-types",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
