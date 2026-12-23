// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WebhooksReadDeliveriesCommand creates a command for List the delivery history of a webhook subscription (paginated).
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.listWebhookDeliveries
func NewClientV1WebhooksReadDeliveriesCommand(input amesio.ClientV1WebhooksReadDeliveriesInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/integrations/webhooks/{webhookId}/deliveries",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
