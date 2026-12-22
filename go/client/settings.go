package client

import "time"

// Setting keys the kernel reads from a tenant's stored settings and signs. Both
// the kernel and a caller that edits settings (cortex-agent) must use the same
// names.
const (
	ConfirmationPolicySettingKey   = "governance_confirmation_policy_v1"
	ConfirmationPolicySignatureKey = "governance_confirmation_policy_sig"
	ApprovalLifecycleSettingKey    = "governance_approval_lifecycle_v1"

	// GrantExpiresAtSettingKey is the signed expiry the kernel stamps on a
	// binding's grants; GrantTTLSettingKey is the tenant's chosen lifetime.
	GrantExpiresAtSettingKey = "governance_grant_expires_at"
	GrantTTLSettingKey       = "governance_grant_ttl"

	// BindingGuardKey holds the signed guard over a binding's grant expiry;
	// BindingGuardSecretEnv names the environment variable with its secret.
	BindingGuardKey       = "governance_binding_guard"
	BindingGuardSecretEnv = "GOVERNANCE_BINDING_GUARD_SECRET"
)

// DefaultApprovalTTL is how long a pending approval request stays valid
// awaiting a human decision before it expires, when the deployment sets no
// other window.
const DefaultApprovalTTL = 2 * time.Minute
