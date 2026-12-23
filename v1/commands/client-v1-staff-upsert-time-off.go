// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1StaffUpsertTimeOffCommand creates a command for Write a staff member's time off under the app's own reference.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.staff.upsertStaffTimeOff
func NewClientV1StaffUpsertTimeOffCommand(input amesio.ClientV1StaffUpsertTimeOffInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/workspaces/{workspaceId}/staff/{memberId}/time-off/{externalRef}",
		Method:  "put",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
		Body:    input.Body,
	}
}
