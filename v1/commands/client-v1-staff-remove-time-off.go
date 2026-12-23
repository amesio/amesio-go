// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1StaffRemoveTimeOffCommand creates a command for Withdraw time off the app wrote.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.staff.removeStaffTimeOff
func NewClientV1StaffRemoveTimeOffCommand(input amesio.ClientV1StaffRemoveTimeOffInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/staff/{memberId}/time-off/{externalRef}",
		Method:  "delete",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
