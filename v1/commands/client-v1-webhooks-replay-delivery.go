// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1WebhooksReplayDeliveryCommand creates a command for Send a past delivery to the subscription again.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.replayWebhookDelivery
func NewClientV1WebhooksReplayDeliveryCommand(input amesio.ClientV1WebhooksReplayDeliveryInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/integrations/webhooks/{webhookId}/deliveries/{deliveryId}/replay",
		Method:  "post",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
