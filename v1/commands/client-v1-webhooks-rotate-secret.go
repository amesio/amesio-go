// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WebhooksRotateSecretCommand creates a command for Rotate the signing secret of a webhook subscription.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.rotateWebhookSecret
func NewClientV1WebhooksRotateSecretCommand(input amesio.ClientV1WebhooksRotateSecretInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/integrations/webhooks/{webhookId}/rotate-secret",
		Method:  "post",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
		Body:    input.Body,
	}
}
