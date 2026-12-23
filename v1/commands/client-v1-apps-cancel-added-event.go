// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1AppsCancelAddedEventCommand creates a command for Cancel an event the app added.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.apps.cancelAddedEvent
func NewClientV1AppsCancelAddedEventCommand(input amesio.ClientV1AppsCancelAddedEventInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/apps/added-events/{externalRef}",
		Method:  "delete",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
