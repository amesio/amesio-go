// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1EventsCreateEventInviteCommand creates a command for Invite a user to an event.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.events.createEventInvite
func NewClientV1EventsCreateEventInviteCommand(input amesio.ClientV1EventsCreateEventInviteInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/events/{eventId}/invites",
		Method:  "post",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
		Body:    input.Body,
	}
}
