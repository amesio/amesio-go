// Copyright (c) Amesio <support@amesio.com>

// Package commands provides the command constructors of the latest API
// version, the same as github.com/amesio/amesio-go/v1/commands today. Each
// returns the same command as its namesake there. Import
// github.com/amesio/amesio-go/v1/commands to stay on that version when a
// later one ships.
package commands

import (
	amesio "github.com/amesio/amesio-go"
	v1commands "github.com/amesio/amesio-go/v1/commands"
)

// NewClientV1AppsCancelAddedEventCommand creates a command for Cancel an event the app added.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.apps.cancelAddedEvent
func NewClientV1AppsCancelAddedEventCommand(input amesio.ClientV1AppsCancelAddedEventInput) *amesio.Command {
	return v1commands.NewClientV1AppsCancelAddedEventCommand(input)
}

// NewClientV1AppsUpdateAddedEventCommand creates a command for Change an event the app added.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.apps.updateAddedEvent
func NewClientV1AppsUpdateAddedEventCommand(input amesio.ClientV1AppsUpdateAddedEventInput) *amesio.Command {
	return v1commands.NewClientV1AppsUpdateAddedEventCommand(input)
}

// NewClientV1EventsCreateEventCommand creates a command for Create a new calendar event.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.events.createEvent
func NewClientV1EventsCreateEventCommand(input amesio.ClientV1EventsCreateEventInput) *amesio.Command {
	return v1commands.NewClientV1EventsCreateEventCommand(input)
}

// NewClientV1EventsCreateEventInviteCommand creates a command for Invite a user to an event.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.events.createEventInvite
func NewClientV1EventsCreateEventInviteCommand(input amesio.ClientV1EventsCreateEventInviteInput) *amesio.Command {
	return v1commands.NewClientV1EventsCreateEventInviteCommand(input)
}

// NewClientV1FinanceReadInvoiceSummaryCommand creates a command for Get one workspace invoice without the payer.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.finance.getWorkspaceInvoiceSummary
func NewClientV1FinanceReadInvoiceSummaryCommand(input amesio.ClientV1FinanceReadInvoiceSummaryInput) *amesio.Command {
	return v1commands.NewClientV1FinanceReadInvoiceSummaryCommand(input)
}

// NewClientV1FinanceReadInvoiceSummariesCommand creates a command for List a workspace's invoices without the payer (paginated).
//
// See: https://amesio.com/business/docs/api/operation/client.v1.finance.listWorkspaceInvoiceSummaries
func NewClientV1FinanceReadInvoiceSummariesCommand(input amesio.ClientV1FinanceReadInvoiceSummariesInput) *amesio.Command {
	return v1commands.NewClientV1FinanceReadInvoiceSummariesCommand(input)
}

// NewClientV1FinanceReadWorkspacePaymentsCommand creates a command for List a workspace's payments (paginated).
//
// See: https://amesio.com/business/docs/api/operation/client.v1.finance.listWorkspacePayments
func NewClientV1FinanceReadWorkspacePaymentsCommand(input amesio.ClientV1FinanceReadWorkspacePaymentsInput) *amesio.Command {
	return v1commands.NewClientV1FinanceReadWorkspacePaymentsCommand(input)
}

// NewClientV1StaffReadTimeOffCommand creates a command for List the time off the calling app wrote.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.staff.listStaffTimeOff
func NewClientV1StaffReadTimeOffCommand(input amesio.ClientV1StaffReadTimeOffInput) *amesio.Command {
	return v1commands.NewClientV1StaffReadTimeOffCommand(input)
}

// NewClientV1StaffRemoveTimeOffCommand creates a command for Withdraw time off the app wrote.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.staff.removeStaffTimeOff
func NewClientV1StaffRemoveTimeOffCommand(input amesio.ClientV1StaffRemoveTimeOffInput) *amesio.Command {
	return v1commands.NewClientV1StaffRemoveTimeOffCommand(input)
}

// NewClientV1StaffUpsertTimeOffCommand creates a command for Write a staff member's time off under the app's own reference.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.staff.upsertStaffTimeOff
func NewClientV1StaffUpsertTimeOffCommand(input amesio.ClientV1StaffUpsertTimeOffInput) *amesio.Command {
	return v1commands.NewClientV1StaffUpsertTimeOffCommand(input)
}

// NewClientV1UsersWhoamiCommand creates a command for Get the authenticated user identity.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.users.whoAmI
func NewClientV1UsersWhoamiCommand(input amesio.ClientV1UsersWhoamiInput) *amesio.Command {
	return v1commands.NewClientV1UsersWhoamiCommand(input)
}

// NewClientV1WebhooksCreateOneCommand creates a command for Create a webhook subscription.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.createWebhookSubscription
func NewClientV1WebhooksCreateOneCommand(input amesio.ClientV1WebhooksCreateOneInput) *amesio.Command {
	return v1commands.NewClientV1WebhooksCreateOneCommand(input)
}

// NewClientV1WebhooksDeleteOneCommand creates a command for Delete a webhook subscription.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.deleteWebhookSubscription
func NewClientV1WebhooksDeleteOneCommand(input amesio.ClientV1WebhooksDeleteOneInput) *amesio.Command {
	return v1commands.NewClientV1WebhooksDeleteOneCommand(input)
}

// NewClientV1WebhooksReadOneCommand creates a command for Get a webhook subscription by ID.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.getWebhookSubscription
func NewClientV1WebhooksReadOneCommand(input amesio.ClientV1WebhooksReadOneInput) *amesio.Command {
	return v1commands.NewClientV1WebhooksReadOneCommand(input)
}

// NewClientV1WebhooksReadDeliveriesCommand creates a command for List the delivery history of a webhook subscription (paginated).
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.listWebhookDeliveries
func NewClientV1WebhooksReadDeliveriesCommand(input amesio.ClientV1WebhooksReadDeliveriesInput) *amesio.Command {
	return v1commands.NewClientV1WebhooksReadDeliveriesCommand(input)
}

// NewClientV1WebhooksReadManyCommand creates a command for List all webhook subscriptions.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.listWebhookSubscriptions
func NewClientV1WebhooksReadManyCommand(input amesio.ClientV1WebhooksReadManyInput) *amesio.Command {
	return v1commands.NewClientV1WebhooksReadManyCommand(input)
}

// NewClientV1WebhooksReplayDeliveryCommand creates a command for Send a past delivery to the subscription again.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.replayWebhookDelivery
func NewClientV1WebhooksReplayDeliveryCommand(input amesio.ClientV1WebhooksReplayDeliveryInput) *amesio.Command {
	return v1commands.NewClientV1WebhooksReplayDeliveryCommand(input)
}

// NewClientV1WebhooksRotateSecretCommand creates a command for Rotate the signing secret of a webhook subscription.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.rotateWebhookSecret
func NewClientV1WebhooksRotateSecretCommand(input amesio.ClientV1WebhooksRotateSecretInput) *amesio.Command {
	return v1commands.NewClientV1WebhooksRotateSecretCommand(input)
}

// NewClientV1WebhooksTestOneCommand creates a command for Send a test delivery to a webhook subscription.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.testWebhookSubscription
func NewClientV1WebhooksTestOneCommand(input amesio.ClientV1WebhooksTestOneInput) *amesio.Command {
	return v1commands.NewClientV1WebhooksTestOneCommand(input)
}

// NewClientV1WebhooksUpdateOneCommand creates a command for Partial update of a webhook subscription.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.webhooks.updateWebhookSubscription
func NewClientV1WebhooksUpdateOneCommand(input amesio.ClientV1WebhooksUpdateOneInput) *amesio.Command {
	return v1commands.NewClientV1WebhooksUpdateOneCommand(input)
}

// NewClientV1WorkspacesApproveBookingCommand creates a command for Approve a workspace booking.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.approveBooking
func NewClientV1WorkspacesApproveBookingCommand(input amesio.ClientV1WorkspacesApproveBookingInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesApproveBookingCommand(input)
}

// NewClientV1WorkspacesArchiveClientCommand creates a command for Archive a client.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.archiveClient
func NewClientV1WorkspacesArchiveClientCommand(input amesio.ClientV1WorkspacesArchiveClientInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesArchiveClientCommand(input)
}

// NewClientV1WorkspacesCancelBookingCommand creates a command for Cancel a booking of the workspace.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.cancelWorkspaceBooking
func NewClientV1WorkspacesCancelBookingCommand(input amesio.ClientV1WorkspacesCancelBookingInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesCancelBookingCommand(input)
}

// NewClientV1WorkspacesCheckInBookingCommand creates a command for Check a booking in at the front desk.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.checkInBooking
func NewClientV1WorkspacesCheckInBookingCommand(input amesio.ClientV1WorkspacesCheckInBookingInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesCheckInBookingCommand(input)
}

// NewClientV1WorkspacesCreateBookingCommand creates a command for Book a service for a client.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.createWorkspaceBooking
func NewClientV1WorkspacesCreateBookingCommand(input amesio.ClientV1WorkspacesCreateBookingInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesCreateBookingCommand(input)
}

// NewClientV1WorkspacesCreateClientCommand creates a command for Create a workspace client.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.createWorkspaceClient
func NewClientV1WorkspacesCreateClientCommand(input amesio.ClientV1WorkspacesCreateClientInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesCreateClientCommand(input)
}

// NewClientV1WorkspacesReadOneCommand creates a command for Read a single workspace.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.getWorkspace
func NewClientV1WorkspacesReadOneCommand(input amesio.ClientV1WorkspacesReadOneInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesReadOneCommand(input)
}

// NewClientV1WorkspacesListServiceTypesCommand creates a command for List workspace service types.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.listServiceTypes
func NewClientV1WorkspacesListServiceTypesCommand(input amesio.ClientV1WorkspacesListServiceTypesInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesListServiceTypesCommand(input)
}

// NewClientV1WorkspacesReadWorkspaceBookingsCommand creates a command for List bookings for a workspace (paginated).
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.listWorkspaceBookings
func NewClientV1WorkspacesReadWorkspaceBookingsCommand(input amesio.ClientV1WorkspacesReadWorkspaceBookingsInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesReadWorkspaceBookingsCommand(input)
}

// NewClientV1WorkspacesReadClientBookingsCommand creates a command for List a client's bookings.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.listWorkspaceClientBookings
func NewClientV1WorkspacesReadClientBookingsCommand(input amesio.ClientV1WorkspacesReadClientBookingsInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesReadClientBookingsCommand(input)
}

// NewClientV1WorkspacesListClientsCommand creates a command for List workspace clients.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.listWorkspaceClients
func NewClientV1WorkspacesListClientsCommand(input amesio.ClientV1WorkspacesListClientsInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesListClientsCommand(input)
}

// NewClientV1WorkspacesListSlotsCommand creates a command for List the times a service can be booked.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.listWorkspaceSlots
func NewClientV1WorkspacesListSlotsCommand(input amesio.ClientV1WorkspacesListSlotsInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesListSlotsCommand(input)
}

// NewClientV1WorkspacesReadWorkspaceStaffCommand creates a command for List the members of a workspace.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.listWorkspaceStaff
func NewClientV1WorkspacesReadWorkspaceStaffCommand(input amesio.ClientV1WorkspacesReadWorkspaceStaffInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesReadWorkspaceStaffCommand(input)
}

// NewClientV1WorkspacesMarkNoShowCommand creates a command for Mark a booking as no-show.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.markNoShow
func NewClientV1WorkspacesMarkNoShowCommand(input amesio.ClientV1WorkspacesMarkNoShowInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesMarkNoShowCommand(input)
}

// NewClientV1WorkspacesReadBookingTimelineCommand creates a command for Read the history of a booking.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.readBookingTimeline
func NewClientV1WorkspacesReadBookingTimelineCommand(input amesio.ClientV1WorkspacesReadBookingTimelineInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesReadBookingTimelineCommand(input)
}

// NewClientV1WorkspacesReadServiceTypeCommand creates a command for Read one service.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.readServiceType
func NewClientV1WorkspacesReadServiceTypeCommand(input amesio.ClientV1WorkspacesReadServiceTypeInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesReadServiceTypeCommand(input)
}

// NewClientV1WorkspacesReadWorkspaceBookingCommand creates a command for Read one booking of a workspace by ID.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.readWorkspaceBooking
func NewClientV1WorkspacesReadWorkspaceBookingCommand(input amesio.ClientV1WorkspacesReadWorkspaceBookingInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesReadWorkspaceBookingCommand(input)
}

// NewClientV1WorkspacesReadClientCommand creates a command for Read a workspace client by ID.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.readWorkspaceClient
func NewClientV1WorkspacesReadClientCommand(input amesio.ClientV1WorkspacesReadClientInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesReadClientCommand(input)
}

// NewClientV1WorkspacesRejectBookingCommand creates a command for Reject a workspace booking.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.rejectBooking
func NewClientV1WorkspacesRejectBookingCommand(input amesio.ClientV1WorkspacesRejectBookingInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesRejectBookingCommand(input)
}

// NewClientV1WorkspacesRescheduleBookingCommand creates a command for Move a booking to a new range.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.rescheduleBooking
func NewClientV1WorkspacesRescheduleBookingCommand(input amesio.ClientV1WorkspacesRescheduleBookingInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesRescheduleBookingCommand(input)
}

// NewClientV1WorkspacesUpdateClientCommand creates a command for Change a client.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.updateClient
func NewClientV1WorkspacesUpdateClientCommand(input amesio.ClientV1WorkspacesUpdateClientInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesUpdateClientCommand(input)
}

// NewClientV1WorkspacesUpsertClientCommand creates a command for Find a client by email, phone or external reference, and fill it or create it.
//
// See: https://amesio.com/business/docs/api/operation/client.v1.workspaces.upsertWorkspaceClient
func NewClientV1WorkspacesUpsertClientCommand(input amesio.ClientV1WorkspacesUpsertClientInput) *amesio.Command {
	return v1commands.NewClientV1WorkspacesUpsertClientCommand(input)
}
