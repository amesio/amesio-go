// Copyright (c) Amesio <support@amesio.com>

// Package amesio is the Amesio API client at its latest API version, the same
// as github.com/amesio/amesio-go/v1 today. Every name here is an alias of
// that package's, so values pass freely between the two. Import
// github.com/amesio/amesio-go/v1 to stay on that version when a later one
// ships. The command constructors are in github.com/amesio/amesio-go/commands.
package amesio

import v1 "github.com/amesio/amesio-go/v1"

// Version is the SDK version string.
const Version = v1.Version

// Client is an HTTP client for communicating with the Amesio API.
type Client = v1.Client

// ClientOptions configures the Client.
type ClientOptions = v1.ClientOptions

// RequestOptions configures one SendWithOptions call.
type RequestOptions = v1.RequestOptions

// Command encapsulates an API request with typed input and HTTP transport logic.
type Command = v1.Command

// CommandResult holds the result of an API command execution.
type CommandResult = v1.CommandResult

// AmesioError is the base error for all Amesio API errors.
type AmesioError = v1.AmesioError

// ValidationError is returned when the request input is invalid (400).
type ValidationError = v1.ValidationError

// UnauthorizedError is returned when authentication fails (401).
type UnauthorizedError = v1.UnauthorizedError

// ForbiddenError is returned when the caller lacks permission (403).
type ForbiddenError = v1.ForbiddenError

// NotFoundError is returned when the resource is not found (404).
type NotFoundError = v1.NotFoundError

// ConflictError is returned when a resource conflict occurs (409).
type ConflictError = v1.ConflictError

// RateLimitError is returned when the rate limit is exceeded (429).
type RateLimitError = v1.RateLimitError

// ServerError is returned when the server encounters an error (5xx).
type ServerError = v1.ServerError

// NewClient creates a new Client with the given configuration options. It
// returns an error, and no client, when opts sets both APIKey and
// AccessToken; an empty string counts as not set.
func NewClient(opts ClientOptions) (*Client, error) {
	return v1.NewClient(opts)
}

// NewErrorFromStatus creates a typed error based on the HTTP status code.
func NewErrorFromStatus(statusCode int, message string, body interface{}) error {
	return v1.NewErrorFromStatus(statusCode, message, body)
}

// ClientV1AppsCancelAddedEventInput is the input for Cancel an event the app added.
type ClientV1AppsCancelAddedEventInput = v1.ClientV1AppsCancelAddedEventInput

// ClientV1AppsUpdateAddedEventInput is the input for Change an event the app added.
type ClientV1AppsUpdateAddedEventInput = v1.ClientV1AppsUpdateAddedEventInput

// ClientV1EventsCreateEventInput is the input for Create a new calendar event.
type ClientV1EventsCreateEventInput = v1.ClientV1EventsCreateEventInput

// ClientV1EventsCreateEventInviteInput is the input for Invite a user to an event.
type ClientV1EventsCreateEventInviteInput = v1.ClientV1EventsCreateEventInviteInput

// ClientV1FinanceReadInvoiceSummaryInput is the input for Get one workspace invoice without the payer.
type ClientV1FinanceReadInvoiceSummaryInput = v1.ClientV1FinanceReadInvoiceSummaryInput

// ClientV1FinanceReadInvoiceSummariesInput is the input for List a workspace's invoices without the payer (paginated).
type ClientV1FinanceReadInvoiceSummariesInput = v1.ClientV1FinanceReadInvoiceSummariesInput

// ClientV1FinanceReadWorkspacePaymentsInput is the input for List a workspace's payments (paginated).
type ClientV1FinanceReadWorkspacePaymentsInput = v1.ClientV1FinanceReadWorkspacePaymentsInput

// ClientV1StaffReadTimeOffInput is the input for List the time off the calling app wrote.
type ClientV1StaffReadTimeOffInput = v1.ClientV1StaffReadTimeOffInput

// ClientV1StaffRemoveTimeOffInput is the input for Withdraw time off the app wrote.
type ClientV1StaffRemoveTimeOffInput = v1.ClientV1StaffRemoveTimeOffInput

// ClientV1StaffUpsertTimeOffInput is the input for Write a staff member's time off under the app's own reference.
type ClientV1StaffUpsertTimeOffInput = v1.ClientV1StaffUpsertTimeOffInput

// ClientV1UsersWhoamiInput is the input for Get the authenticated user identity.
type ClientV1UsersWhoamiInput = v1.ClientV1UsersWhoamiInput

// ClientV1WebhooksCreateOneInput is the input for Create a webhook subscription.
type ClientV1WebhooksCreateOneInput = v1.ClientV1WebhooksCreateOneInput

// ClientV1WebhooksDeleteOneInput is the input for Delete a webhook subscription.
type ClientV1WebhooksDeleteOneInput = v1.ClientV1WebhooksDeleteOneInput

// ClientV1WebhooksReadOneInput is the input for Get a webhook subscription by ID.
type ClientV1WebhooksReadOneInput = v1.ClientV1WebhooksReadOneInput

// ClientV1WebhooksReadDeliveriesInput is the input for List the delivery history of a webhook subscription (paginated).
type ClientV1WebhooksReadDeliveriesInput = v1.ClientV1WebhooksReadDeliveriesInput

// ClientV1WebhooksReadManyInput is the input for List all webhook subscriptions.
type ClientV1WebhooksReadManyInput = v1.ClientV1WebhooksReadManyInput

// ClientV1WebhooksReplayDeliveryInput is the input for Send a past delivery to the subscription again.
type ClientV1WebhooksReplayDeliveryInput = v1.ClientV1WebhooksReplayDeliveryInput

// ClientV1WebhooksRotateSecretInput is the input for Rotate the signing secret of a webhook subscription.
type ClientV1WebhooksRotateSecretInput = v1.ClientV1WebhooksRotateSecretInput

// ClientV1WebhooksTestOneInput is the input for Send a test delivery to a webhook subscription.
type ClientV1WebhooksTestOneInput = v1.ClientV1WebhooksTestOneInput

// ClientV1WebhooksUpdateOneInput is the input for Partial update of a webhook subscription.
type ClientV1WebhooksUpdateOneInput = v1.ClientV1WebhooksUpdateOneInput

// ClientV1WorkspacesApproveBookingInput is the input for Approve a workspace booking.
type ClientV1WorkspacesApproveBookingInput = v1.ClientV1WorkspacesApproveBookingInput

// ClientV1WorkspacesArchiveClientInput is the input for Archive a client.
type ClientV1WorkspacesArchiveClientInput = v1.ClientV1WorkspacesArchiveClientInput

// ClientV1WorkspacesCancelBookingInput is the input for Cancel a booking of the workspace.
type ClientV1WorkspacesCancelBookingInput = v1.ClientV1WorkspacesCancelBookingInput

// ClientV1WorkspacesCheckInBookingInput is the input for Check a booking in at the front desk.
type ClientV1WorkspacesCheckInBookingInput = v1.ClientV1WorkspacesCheckInBookingInput

// ClientV1WorkspacesCreateBookingInput is the input for Book a service for a client.
type ClientV1WorkspacesCreateBookingInput = v1.ClientV1WorkspacesCreateBookingInput

// ClientV1WorkspacesCreateClientInput is the input for Create a workspace client.
type ClientV1WorkspacesCreateClientInput = v1.ClientV1WorkspacesCreateClientInput

// ClientV1WorkspacesReadOneInput is the input for Read a single workspace.
type ClientV1WorkspacesReadOneInput = v1.ClientV1WorkspacesReadOneInput

// ClientV1WorkspacesListServiceTypesInput is the input for List workspace service types.
type ClientV1WorkspacesListServiceTypesInput = v1.ClientV1WorkspacesListServiceTypesInput

// ClientV1WorkspacesReadWorkspaceBookingsInput is the input for List bookings for a workspace (paginated).
type ClientV1WorkspacesReadWorkspaceBookingsInput = v1.ClientV1WorkspacesReadWorkspaceBookingsInput

// ClientV1WorkspacesReadClientBookingsInput is the input for List a client's bookings.
type ClientV1WorkspacesReadClientBookingsInput = v1.ClientV1WorkspacesReadClientBookingsInput

// ClientV1WorkspacesListClientsInput is the input for List workspace clients.
type ClientV1WorkspacesListClientsInput = v1.ClientV1WorkspacesListClientsInput

// ClientV1WorkspacesListSlotsInput is the input for List the times a service can be booked.
type ClientV1WorkspacesListSlotsInput = v1.ClientV1WorkspacesListSlotsInput

// ClientV1WorkspacesReadWorkspaceStaffInput is the input for List the members of a workspace.
type ClientV1WorkspacesReadWorkspaceStaffInput = v1.ClientV1WorkspacesReadWorkspaceStaffInput

// ClientV1WorkspacesMarkNoShowInput is the input for Mark a booking as no-show.
type ClientV1WorkspacesMarkNoShowInput = v1.ClientV1WorkspacesMarkNoShowInput

// ClientV1WorkspacesReadBookingTimelineInput is the input for Read the history of a booking.
type ClientV1WorkspacesReadBookingTimelineInput = v1.ClientV1WorkspacesReadBookingTimelineInput

// ClientV1WorkspacesReadServiceTypeInput is the input for Read one service.
type ClientV1WorkspacesReadServiceTypeInput = v1.ClientV1WorkspacesReadServiceTypeInput

// ClientV1WorkspacesReadWorkspaceBookingInput is the input for Read one booking of a workspace by ID.
type ClientV1WorkspacesReadWorkspaceBookingInput = v1.ClientV1WorkspacesReadWorkspaceBookingInput

// ClientV1WorkspacesReadClientInput is the input for Read a workspace client by ID.
type ClientV1WorkspacesReadClientInput = v1.ClientV1WorkspacesReadClientInput

// ClientV1WorkspacesRejectBookingInput is the input for Reject a workspace booking.
type ClientV1WorkspacesRejectBookingInput = v1.ClientV1WorkspacesRejectBookingInput

// ClientV1WorkspacesRescheduleBookingInput is the input for Move a booking to a new range.
type ClientV1WorkspacesRescheduleBookingInput = v1.ClientV1WorkspacesRescheduleBookingInput

// ClientV1WorkspacesUpdateClientInput is the input for Change a client.
type ClientV1WorkspacesUpdateClientInput = v1.ClientV1WorkspacesUpdateClientInput

// ClientV1WorkspacesUpsertClientInput is the input for Find a client by email, phone or external reference, and fill it or create it.
type ClientV1WorkspacesUpsertClientInput = v1.ClientV1WorkspacesUpsertClientInput
