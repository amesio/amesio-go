// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1EventsCreateEventCommand creates a command for Create a new calendar event.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.events.createEvent
func NewClientV1EventsCreateEventCommand(input amesio.ClientV1EventsCreateEventInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/events",
		Method:  "post",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
		Body:    input.Body,
	}
}
