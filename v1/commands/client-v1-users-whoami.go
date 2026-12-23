// Copyright (c) Amesio <support@amesio.com>

// Package commands provides per-endpoint command constructors for the Amesio API.
package commands

import (
	amesio "github.com/amesio/amesio-go/v1"
)

// NewClientV1UsersWhoamiCommand creates a command for Get the authenticated user identity.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.users.whoAmI
func NewClientV1UsersWhoamiCommand(input amesio.ClientV1UsersWhoamiInput) *amesio.Command {
	return &amesio.Command{
		Path:    "/v1/auth/whoami",
		Method:  "get",
		Headers: input.Headers,
		Params:  input.Params,
		Query:   input.Query,
	}
}
