# Amesio

[![Go module](https://img.shields.io/github/v/tag/amesio/amesio-go?label=go)](https://pkg.go.dev/github.com/amesio/amesio-go)

Official Amesio Go SDK.

📖 **[Documentation](https://amesio.com/business/docs/sdks/go)** · 📦 **[pkg.go.dev](https://pkg.go.dev/github.com/amesio/amesio-go)** · 🐙 **[Source](https://github.com/amesio/amesio-go)**

## Install

```bash
go get github.com/amesio/amesio-go
```

## Supported runtimes

Go 1.26 or later (`go.mod`).

## Quick start

```go
package main

import (
	"fmt"
	"log"
	"os"

	amesio "github.com/amesio/amesio-go"
	"github.com/amesio/amesio-go/commands"
)

func main() {
	client, err := amesio.NewClient(amesio.ClientOptions{
		APIKey: os.Getenv("AMESIO_API_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	result, err := client.SendWithError(commands.NewClientV1UsersWhoamiCommand(amesio.ClientV1UsersWhoamiInput{}))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%+v\n", result.Body)
}
```

`github.com/amesio/amesio-go` and its `commands` give the latest API version, the same as
`github.com/amesio/amesio-go/v1` and `github.com/amesio/amesio-go/v1/commands` today. Import those to stay on
that version when a later one ships.

The client talks to `https://api.amesio.com` unless you set `Endpoint`.

## Authentication

| Option | Sent as | For |
|---|---|---|
| `APIKey` | `X-API-Key: <key>` | Server-side code acting for your own workspace. Never ship a key to a browser or an app. |
| `AccessToken` | `Authorization: Bearer <token>` | An app's OAuth access token, for workspaces and people who installed it. |

Set one or the other: `NewClient` returns an error when both are set. An API key cannot book, move or cancel a booking, charge, or add a client: those take an app's access token.

To send one request with another credential, pass `RequestOptions` with `APIKey` or `AccessToken` to `SendWithOptions`,
which otherwise works like `Send`:

```go
result, err := client.SendWithOptions(
	commands.NewClientV1UsersWhoamiCommand(amesio.ClientV1UsersWhoamiInput{}),
	amesio.RequestOptions{AccessToken: "<user-access-token>"},
)
```

A credential given to `SendWithOptions` replaces the client's for that request only.

## Errors

`SendWithError` returns a typed error on a non-2xx answer (`Send` returns the result and no error):
`*ValidationError` (400), `*UnauthorizedError` (401), `*ForbiddenError` (403), `*NotFoundError` (404),
`*ConflictError` (409), `*RateLimitError` (429) and `*ServerError` (5xx), each embedding `AmesioError`.

```go
_, err := client.SendWithError(commands.NewClientV1WorkspacesReadWorkspaceBookingCommand(amesio.ClientV1WorkspacesReadWorkspaceBookingInput{
	Params: map[string]string{"workspaceId": "<workspace-id>", "bookingId": "<booking-id>"},
}))

var notFound *amesio.NotFoundError
if errors.As(err, &notFound) {
	fmt.Printf("not found (%d)\n", notFound.StatusCode)
}
```

## Pagination

A list answers `{ "items": [...], "nextCursor": "..." }`. Send the same command again with `cursor` set to
`nextCursor` until it is absent:

```go
cursor := ""

for {
	query := map[string]string{"limit": "100"}
	if cursor != "" {
		query["cursor"] = cursor
	}

	result, err := client.SendWithError(commands.NewClientV1WorkspacesReadWorkspaceBookingsCommand(amesio.ClientV1WorkspacesReadWorkspaceBookingsInput{
		Params: map[string]string{"workspaceId": "<workspace-id>"},
		Query:  query,
	}))
	if err != nil {
		log.Fatal(err)
	}

	page := result.Body.(map[string]interface{})
	for _, booking := range page["items"].([]interface{}) {
		fmt.Println(booking.(map[string]interface{})["id"])
	}

	next, _ := page["nextCursor"].(string)
	if next == "" {
		break
	}

	cursor = next
}
```

For every operation, see the [documentation](https://amesio.com/business/docs/sdks/go).

## Telemetry

Every request this SDK sends carries an `X-User-Agent` header naming the SDK and its version, for example
`amesio-go/1.0.0`. Nothing else about the
machine it runs on is collected: never host names, internal IP addresses, directory paths, environment variables,
installed package lists, the language or runtime version, the operating system or the user.

Amesio uses this header only for maintaining API compatibility, debugging, and planning SDK deprecations. It keeps
only aggregate counts per software name and version, never stored with your account, API key or IP address. See the
[Privacy Policy](https://amesio.com/legal/privacy).

To turn it off, set `TelemetryDisabled: true` in `ClientOptions` when you create the client, or set the environment
variable `AMESIO_TELEMETRY_DISABLED=1`.

```go
client, err := amesio.NewClient(amesio.ClientOptions{
	APIKey:            os.Getenv("AMESIO_API_KEY"),
	TelemetryDisabled: true,
})
if err != nil {
	log.Fatal(err)
}
```

## License

[Apache 2.0](https://github.com/amesio/amesio-go/blob/main/LICENSE)
