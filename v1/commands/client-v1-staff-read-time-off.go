// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1StaffReadTimeOffCommand creates a command for List the time off the calling app wrote.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.staff.listStaffTimeOff
func NewClientV1StaffReadTimeOffCommand(input amesio.ClientV1StaffReadTimeOffInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/staff/time-off",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
