package chat

// Codes for user-visible message errors and route reasons.
//
// They are persisted (messages.error, route_json) and translated by the
// frontend for the active locale. Rows written before codes existed keep
// their original text, so the frontend falls back to the raw value when a
// code is unknown.
const (
	// Message error codes.
	errorToolMarkupBlocked          = "tool_markup_blocked"
	errorQueuedInterrupted          = "queued_interrupted"
	errorToolConfirmationIncomplete = "tool_confirmation_incomplete"

	// Event error codes (conversation:error payloads).
	errorMessageCreateFailed = "message_create_failed"
	errorResponderFailed     = "responder_failed"

	// Route reason codes.
	reasonUserSpecified      = "user_specified"
	reasonDefaultResponder   = "default_responder"
	reasonMembersUnavailable = "members_unavailable"
	reasonNoAvailableMembers = "no_available_members"
	reasonHistoryUnavailable = "history_unavailable"
	reasonRouterUnavailable  = "router_unavailable"
	reasonRouterInvalid      = "router_invalid"
	reasonRerouteRequested   = "reroute_requested"
)
