// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WebhooksTestOneCommand creates a command for Send a test delivery to a webhook subscription.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.testWebhookSubscription
func NewClientV1WebhooksTestOneCommand(input amesio.ClientV1WebhooksTestOneInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/integrations/webhooks/{webhookId}/test",
		Method:  "post",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
