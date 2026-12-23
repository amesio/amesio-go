// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WebhooksCreateOneCommand creates a command for Create a webhook subscription.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.createWebhookSubscription
func NewClientV1WebhooksCreateOneCommand(input amesio.ClientV1WebhooksCreateOneInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/integrations/webhooks",
		Method:  "post",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
		Body:    input.Body,
	}
}
