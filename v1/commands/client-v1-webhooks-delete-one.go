// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WebhooksDeleteOneCommand creates a command for Delete a webhook subscription.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.deleteWebhookSubscription
func NewClientV1WebhooksDeleteOneCommand(input amesio.ClientV1WebhooksDeleteOneInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/integrations/webhooks/{webhookId}",
		Method:  "delete",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
