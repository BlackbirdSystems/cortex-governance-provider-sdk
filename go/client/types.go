package client

import "github.com/blackbirdsystems/cortex-governance-provider-sdk/go/provider"

// ApprovalStatus is where an approval is in its life, as the kernel reports it.
type ApprovalStatus string

const (
	ApprovalPending       ApprovalStatus = "pending"
	ApprovalApproved      ApprovalStatus = "approved"
	ApprovalRejected      ApprovalStatus = "rejected"
	ApprovalExpired       ApprovalStatus = "expired"
	ApprovalCancelled     ApprovalStatus = "cancelled"
	ApprovalExecuting     ApprovalStatus = "executing"
	ApprovalSucceeded     ApprovalStatus = "succeeded"
	ApprovalFailed        ApprovalStatus = "failed"
	ApprovalIndeterminate ApprovalStatus = "indeterminate"
)

// ApprovalPreviewValue is one labelled row of the card a person approves from.
type ApprovalPreviewValue struct {
	Label  string `json:"label"`
	Value  string `json:"value"`
	Format string `json:"format,omitempty"`
}

// ApprovalListFilter narrows a listing of approvals; an empty field matches all.
type ApprovalListFilter struct {
	AgentID   string
	SessionID string
	TaskID    string
	Status    ApprovalStatus
}

// DenialReason says why the kernel left a configured provider out of a policy.
type DenialReason string

const (
	// DenialSignatureRejected: the binding signature does not verify for the
	// stored settings (stale, tampered, or the registration changed since).
	DenialSignatureRejected DenialReason = "signature_rejected"
	// DenialConfirmationUnverified: the provider's confirmation policy could not
	// be verified, so its confirmation-gated actions are denied.
	DenialConfirmationUnverified DenialReason = "confirmation_policy_unverified"
	// DenialBindingRejected: the provider's grants could not be issued (for
	// example the signed grant expiry or binding guard is missing or invalid).
	DenialBindingRejected DenialReason = "binding_rejected"
	// DenialNoEnabledTools: the binding verified but enables no tool.
	DenialNoEnabledTools DenialReason = "no_enabled_tools"
)

// A ProviderDenial is a provider, or one resource of a provider such as a single
// MCP proxy registration, that the tenant configured and the kernel refused to
// put in the policy. This is how the reason reaches the caller instead of only
// the kernel's log.
type ProviderDenial struct {
	Provider string `json:"provider"`
	// Message is the reason, written to be shown to the person as it stands,
	// including what they can do about it.
	Message string `json:"message"`
	// ResourceID and Name identify the denied resource of a provider that has
	// several (an MCP proxy registration's id and slug).
	ResourceID string       `json:"resource_id,omitempty"`
	Name       string       `json:"name,omitempty"`
	Reason     DenialReason `json:"reason"`
	Detail     string       `json:"detail,omitempty"`
}

// WithheldReason says why a provider that exists is not offered to a caller.
type WithheldReason string

const (
	// WithheldNotAvailable: the provider cannot serve this tenant right now (not
	// configured, or its availability check failed). Detail says why.
	WithheldNotAvailable WithheldReason = "not_available"
	// WithheldNotBound: the caller's policy has no enabled binding for it.
	WithheldNotBound WithheldReason = "not_bound"
	// WithheldNoGrantedTools: the caller is bound to it but granted none of its tools.
	WithheldNoGrantedTools WithheldReason = "no_granted_tools"
)

// Withheld is a provider (or one resource of one, such as an MCP proxy
// registration) the caller cannot use, with the reason, so "its tools are not
// listed" is never the only thing a caller learns.
type Withheld struct {
	Name string `json:"name"`
	// Message is the reason, written to be shown to the person as it stands,
	// including what they can do about it.
	Message    string         `json:"message"`
	Kind       string         `json:"kind,omitempty"`
	ResourceID string         `json:"resource_id,omitempty"`
	Reason     WithheldReason `json:"reason"`
	Detail     string         `json:"detail,omitempty"`
	// Tools are the names the provider would offer, so a caller can tell which
	// provider a tool it asked for belongs to.
	Tools []string `json:"tools,omitempty"`
}

// PickerInput is the request body a caller sends the kernel to list or validate
// the choices of a picker-backed binding input. The kernel adds the caller's own
// context before forwarding it to the provider (provider.PickerInput).
type PickerInput struct {
	Operation      provider.PickerOperation `json:"operation"`
	InputName      string                   `json:"input_name"`
	TargetTenantID string                   `json:"target_tenant_id,omitempty"`
	Dependencies   map[string]string        `json:"dependencies,omitempty"`
	Query          string                   `json:"query,omitempty"`
	Cursor         string                   `json:"cursor,omitempty"`
	Limit          int                      `json:"limit,omitempty"`
	SelectedValues []string                 `json:"selected_values,omitempty"`
}
