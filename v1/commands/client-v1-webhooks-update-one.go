// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WebhooksUpdateOneCommand creates a command for Partial update of a webhook subscription.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.updateWebhookSubscription
func NewClientV1WebhooksUpdateOneCommand(input amesio.ClientV1WebhooksUpdateOneInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/integrations/webhooks/{webhookId}",
		Method:  "patch",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
		Body:    input.Body,
	}
}
