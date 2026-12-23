// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1AppsUpdateAddedEventCommand creates a command for Change an event the app added.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.apps.updateAddedEvent
func NewClientV1AppsUpdateAddedEventCommand(input amesio.ClientV1AppsUpdateAddedEventInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/apps/added-events/{externalRef}",
		Method:  "patch",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
		Body:    input.Body,
	}
}
