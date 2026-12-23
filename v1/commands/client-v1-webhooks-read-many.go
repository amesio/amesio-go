// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WebhooksReadManyCommand creates a command for List all webhook subscriptions.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.listWebhookSubscriptions
func NewClientV1WebhooksReadManyCommand(input amesio.ClientV1WebhooksReadManyInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/integrations/webhooks",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
