package client

import "github.com/blackbirdsystems/cortex-governance-provider-sdk/go/provider"

// ProviderBinding is a tenant's binding to one provider: whether it is enabled,
// a reference to its credentials (never the credentials), and the grants and
// confirmation policies that govern it.
type ProviderBinding struct {
	Enabled              bool                            `json:"enabled"`
	CredentialsRef       string                          `json:"credentials_ref"`
	Grants               []provider.CapabilityGrant      `json:"grants"`
	ConfirmationPolicies []provider.ProviderActionPolicy `json:"confirmation_policies,omitempty"`
	Version              string                          `json:"version,omitempty"`
}

// TenantPolicy is what the kernel resolves for a caller: the providers bound to
// them and the compliance policies in force.
type TenantPolicy struct {
	TenantID           string                     `json:"tenant_id"`
	Subject            string                     `json:"subject"`
	Providers          map[string]ProviderBinding `json:"providers"`
	CompliancePolicies []CompliancePolicy         `json:"compliance_policies,omitempty"`
	// Denials are the configured providers (or resources) left out of Providers,
	// each with the reason. Informational: nothing grants or checks against it.
	Denials []ProviderDenial `json:"denials,omitempty"`
}

// CompliancePolicy is one compliance policy in force for a tenant.
type CompliancePolicy struct {
	PolicyType         string            `json:"policy_type"`
	Enabled            bool              `json:"enabled"`
	Mode               string            `json:"mode"`
	SeverityThresholds map[string]string `json:"severity_thresholds,omitempty"`
	Config             map[string]string `json:"config,omitempty"`
}

// CompliancePolicy.PolicyType and CompliancePolicy.Mode values.
const (
	CompliancePolicySensitiveData = "sensitive_data"

	ComplianceModeAuditOnly = "audit_only"
)
