package client

// ComplianceSurface names where a piece of text came from.
const (
	ComplianceSurfaceUserMessage     = "user_message"
	ComplianceSurfaceModelOutput     = "model_output"
	ComplianceSurfaceToolArgs        = "tool_args"
	ComplianceSurfaceToolResult      = "tool_result"
	ComplianceSurfaceProviderRequest = "provider_request"
	ComplianceSurfaceProviderResult  = "provider_result"
)

// ComplianceDirection says which way the text is travelling, relative to the
// caller's own boundary.
const (
	ComplianceDirectionIngress = "ingress"
	ComplianceDirectionEgress  = "egress"
)

// ComplianceScanRequest is what a caller sends the kernel to have text scanned
// against the tenant's compliance policies. It is for text the kernel does not
// see on its own: what a person types, what the model says, and the traffic of
// tools that do not run through the kernel. The kernel scans its own provider
// calls itself.
//
// The tenant and the user are not fields: the kernel takes both from the
// caller's verified Cortex JWT.
type ComplianceScanRequest struct {
	// Surface and Direction say where the text came from and which way it is
	// going; both are required.
	Surface   string `json:"surface"`
	Direction string `json:"direction"`
	// ToolName names the tool for the tool surfaces.
	ToolName  string `json:"tool_name,omitempty"`
	AgentID   string `json:"agent_id,omitempty"`
	SessionID string `json:"session_id,omitempty"`
	// RequestID correlates the scan with the chat or task request that
	// produced the text. It is a log and audit key, not an identity.
	RequestID string `json:"request_id,omitempty"`
	// Payload is the text, or any JSON value the kernel scans as text.
	Payload any `json:"payload"`
}

// ComplianceScanResponse answers a ComplianceScanRequest. Queued is false when
// the kernel's scan queue was full and the scan was dropped.
type ComplianceScanResponse struct {
	Queued bool `json:"queued"`
}
