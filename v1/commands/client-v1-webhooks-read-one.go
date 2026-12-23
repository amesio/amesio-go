// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WebhooksReadOneCommand creates a command for Get a webhook subscription by ID.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.getWebhookSubscription
func NewClientV1WebhooksReadOneCommand(input amesio.ClientV1WebhooksReadOneInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/integrations/webhooks/{webhookId}",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
