// Copyright (c) Amesio <support@amesio.com>

package amesio

// ClientV1AppsCancelAddedEventInput is the input for Cancel an event the app added.
type ClientV1AppsCancelAddedEventInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1AppsUpdateAddedEventInput is the input for Change an event the app added.
type ClientV1AppsUpdateAddedEventInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string

	// Body contains the request body.
	Body interface{}
}

// ClientV1EventsCreateEventInput is the input for Create a new calendar event.
type ClientV1EventsCreateEventInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string

	// Body contains the request body.
	Body interface{}
}

// ClientV1EventsCreateEventInviteInput is the input for Invite a user to an event.
type ClientV1EventsCreateEventInviteInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string

	// Body contains the request body.
	Body interface{}
}

// ClientV1FinanceReadInvoiceSummaryInput is the input for Get one workspace invoice without the payer.
type ClientV1FinanceReadInvoiceSummaryInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1FinanceReadInvoiceSummariesInput is the input for List a workspace's invoices without the payer (paginated).
type ClientV1FinanceReadInvoiceSummariesInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1FinanceReadWorkspacePaymentsInput is the input for List a workspace's payments (paginated).
type ClientV1FinanceReadWorkspacePaymentsInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1StaffReadTimeOffInput is the input for List the time off the calling app wrote.
type ClientV1StaffReadTimeOffInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1StaffRemoveTimeOffInput is the input for Withdraw time off the app wrote.
type ClientV1StaffRemoveTimeOffInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1StaffUpsertTimeOffInput is the input for Write a staff member's time off under the app's own reference.
type ClientV1StaffUpsertTimeOffInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string

	// Body contains the request body.
	Body interface{}
}

// ClientV1UsersWhoamiInput is the input for Get the authenticated user identity.
type ClientV1UsersWhoamiInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WebhooksCreateOneInput is the input for Create a webhook subscription.
type ClientV1WebhooksCreateOneInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string

	// Body contains the request body.
	Body interface{}
}

// ClientV1WebhooksDeleteOneInput is the input for Delete a webhook subscription.
type ClientV1WebhooksDeleteOneInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WebhooksReadOneInput is the input for Get a webhook subscription by ID.
type ClientV1WebhooksReadOneInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WebhooksReadDeliveriesInput is the input for List the delivery history of a webhook subscription (paginated).
type ClientV1WebhooksReadDeliveriesInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WebhooksReadManyInput is the input for List all webhook subscriptions.
type ClientV1WebhooksReadManyInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WebhooksReplayDeliveryInput is the input for Send a past delivery to the subscription again.
type ClientV1WebhooksReplayDeliveryInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WebhooksRotateSecretInput is the input for Rotate the signing secret of a webhook subscription.
type ClientV1WebhooksRotateSecretInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string

	// Body contains the request body.
	Body interface{}
}

// ClientV1WebhooksTestOneInput is the input for Send a test delivery to a webhook subscription.
type ClientV1WebhooksTestOneInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WebhooksUpdateOneInput is the input for Partial update of a webhook subscription.
type ClientV1WebhooksUpdateOneInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string

	// Body contains the request body.
	Body interface{}
}

// ClientV1WorkspacesApproveBookingInput is the input for Approve a workspace booking.
type ClientV1WorkspacesApproveBookingInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string

	// Body contains the request body.
	Body interface{}
}

// ClientV1WorkspacesArchiveClientInput is the input for Archive a client.
type ClientV1WorkspacesArchiveClientInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WorkspacesCancelBookingInput is the input for Cancel a booking of the workspace.
type ClientV1WorkspacesCancelBookingInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WorkspacesCheckInBookingInput is the input for Check a booking in at the front desk.
type ClientV1WorkspacesCheckInBookingInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WorkspacesCreateBookingInput is the input for Book a service for a client.
type ClientV1WorkspacesCreateBookingInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string

	// Body contains the request body.
	Body interface{}
}

// ClientV1WorkspacesCreateClientInput is the input for Create a workspace client.
type ClientV1WorkspacesCreateClientInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string

	// Body contains the request body.
	Body interface{}
}

// ClientV1WorkspacesReadOneInput is the input for Read a single workspace.
type ClientV1WorkspacesReadOneInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WorkspacesListServiceTypesInput is the input for List workspace service types.
type ClientV1WorkspacesListServiceTypesInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WorkspacesReadWorkspaceBookingsInput is the input for List bookings for a workspace (paginated).
type ClientV1WorkspacesReadWorkspaceBookingsInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WorkspacesReadClientBookingsInput is the input for List a client's bookings.
type ClientV1WorkspacesReadClientBookingsInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WorkspacesListClientsInput is the input for List workspace clients.
type ClientV1WorkspacesListClientsInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WorkspacesListSlotsInput is the input for List the times a service can be booked.
type ClientV1WorkspacesListSlotsInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WorkspacesReadWorkspaceStaffInput is the input for List the members of a workspace.
type ClientV1WorkspacesReadWorkspaceStaffInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WorkspacesMarkNoShowInput is the input for Mark a booking as no-show.
type ClientV1WorkspacesMarkNoShowInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string

	// Body contains the request body.
	Body interface{}
}

// ClientV1WorkspacesReadBookingTimelineInput is the input for Read the history of a booking.
type ClientV1WorkspacesReadBookingTimelineInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WorkspacesReadServiceTypeInput is the input for Read one service.
type ClientV1WorkspacesReadServiceTypeInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WorkspacesReadWorkspaceBookingInput is the input for Read one booking of a workspace by ID.
type ClientV1WorkspacesReadWorkspaceBookingInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WorkspacesReadClientInput is the input for Read a workspace client by ID.
type ClientV1WorkspacesReadClientInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string
}

// ClientV1WorkspacesRejectBookingInput is the input for Reject a workspace booking.
type ClientV1WorkspacesRejectBookingInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string

	// Body contains the request body.
	Body interface{}
}

// ClientV1WorkspacesRescheduleBookingInput is the input for Move a booking to a new range.
type ClientV1WorkspacesRescheduleBookingInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string

	// Body contains the request body.
	Body interface{}
}

// ClientV1WorkspacesUpdateClientInput is the input for Change a client.
type ClientV1WorkspacesUpdateClientInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string

	// Body contains the request body.
	Body interface{}
}

// ClientV1WorkspacesUpsertClientInput is the input for Find a client by email, phone or external reference, and fill it or create it.
type ClientV1WorkspacesUpsertClientInput struct {
	// Headers are extra request headers for this call.
	Headers map[string]string

	// Params contains path parameters.
	Params map[string]string

	// Query contains query string parameters.
	Query map[string]string

	// Body contains the request body.
	Body interface{}
}
