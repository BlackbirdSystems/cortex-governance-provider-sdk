package dynamicprovider

import (
	"slices"

	"github.com/mark3labs/mcp-go/mcp"
)

const (
	ProtocolVersion                = "v1"
	DynamicProviderSignatureHeader = "X-Cortex-Dynamic-Provider-Signature"
	DynamicProviderTimestampHeader = "X-Cortex-Dynamic-Provider-Timestamp"
	DynamicProviderKeyHeader       = "X-Cortex-Dynamic-Provider-Key"
)

type ProviderCapability struct {
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name,omitempty"`
	Description string   `json:"description,omitempty"`
	Tools       []string `json:"tools"`
}

type Meta struct {
	Name             string               `json:"name"`
	ProtocolVersion  string               `json:"protocol_version"`
	DisplayName      string               `json:"display_name"`
	Description      string               `json:"description"`
	BindingSchema    *BindingSchema       `json:"binding_schema,omitempty"`
	ExecuteTimeoutMS int                  `json:"execute_timeout_ms,omitempty"`
	Capabilities     []ProviderCapability `json:"capabilities,omitempty"`
	// Version is the provider's own version; the host records it on the binding
	// schema it signs when the schema carries none.
	Version string `json:"version,omitempty"`
	// DownloadOffset is set by the SDK, not by providers. It tells the host this
	// provider's downloads honour an offset (see FetchDownloadInput.Offset).
	DownloadOffset bool `json:"download_offset,omitempty"`
}

// BindingType is a closed set of shapes a BindingInputSchema value can take.
// Being a named type (rather than plain string) gives provider authors
// compile-time autocompletion/type-checking against the BindingType*
// constants instead of hand-typing string literals.
type BindingType string

// Accepted values for BindingInputSchema.Type. An empty/unset Type is
// equivalent to BindingTypeString: free text, no validation. These mirror
// cortex-governance/go/governance's BindingType* constants.
const (
	BindingTypeString BindingType = ""
	BindingTypeBool   BindingType = "bool"
	BindingTypeNumber BindingType = "number"
	BindingTypeSelect BindingType = "select"
	// Deprecated: use BindingTypePicker with PickerConfig{Multiple: true} for
	// provider-backed choices. Multiselect remains supported for static legacy
	// schemas and persists a delimiter-separated string.
	BindingTypeMultiSelect BindingType = "multiselect"
	BindingTypePicker      BindingType = "picker"
	BindingTypeSecret      BindingType = "secret"
	// BindingTypeSharedSecret is a secret the organization shares rather than a
	// person's own, such as an OAuth app's client secret. It is stored encrypted
	// and hidden like any secret, and unlike a personal one it may be set on a
	// role template, so everyone with the role gets it.
	BindingTypeSharedSecret BindingType = "shared_secret"
)

type PickerConfig struct {
	Multiple  bool     `json:"multiple,omitempty"`
	DependsOn []string `json:"depends_on,omitempty"`
}

// BindingScope names a level at which a binding input may be set.
type BindingScope string

const (
	// BindingScopeRole lets an admin predefine the input on a role template.
	BindingScopeRole BindingScope = "role"
	// BindingScopeTenant is the tenant's or person's own settings.
	BindingScopeTenant BindingScope = "tenant"
)

type BindingInputSchema struct {
	Name         string        `json:"name"`
	Description  string        `json:"description,omitempty"`
	Source       string        `json:"source"`
	Claim        string        `json:"claim,omitempty"`
	SettingKey   string        `json:"setting_key,omitempty"`
	Required     bool          `json:"required,omitempty"`
	Sensitive    bool          `json:"sensitive,omitempty"`
	Hash         bool          `json:"hash,omitempty"`
	Secret       bool          `json:"secret,omitempty"`
	EnvKey       string        `json:"env_key,omitempty"`
	SignatureKey string        `json:"signature_key,omitempty"`
	Type         BindingType   `json:"type,omitempty"`
	Options      []string      `json:"options,omitempty"`
	Picker       *PickerConfig `json:"picker,omitempty"`
	// Label is the optional human-readable name configuration UIs show.
	Label string `json:"label,omitempty"`
	// Group is an optional UI grouping hint: configuration UIs may render inputs
	// that share a non-empty Group under a common sub-heading. Purely cosmetic:
	// it is never persisted in settings and never affects binding synthesis.
	Group string `json:"group,omitempty"`
	// Scopes says where an admin may set this input. Empty means everywhere a
	// plain setting can be set: the tenant's own settings and a role template,
	// where every person with the role gets the value. List BindingScopeTenant
	// alone to keep an input out of role templates. A personal secret is never
	// role-set; a BindingTypeSharedSecret is, unless limited to the tenant.
	Scopes []BindingScope `json:"scopes,omitempty"`
	// OAuth makes this secret's value the tenant's OAuth access token instead of
	// a pasted setting. Source must be InputSourceOAuth and Type BindingTypeSecret;
	// build one with OAuthSecretInput. The host connects and refreshes the token
	// and delivers it in Context.Secrets under this input's Name (see
	// Context.AccessToken).
	OAuth *ProviderOAuthConfig `json:"oauth,omitempty"`
}

type ConfirmationMode string

const (
	ConfirmationModeAlways ConfirmationMode = "always"
)

type ApprovalLifecycle string

const (
	ApprovalLifecycleEveryTime ApprovalLifecycle = "every_time"
	ApprovalLifecycleTask      ApprovalLifecycle = "task"
	ApprovalLifecycleSession   ApprovalLifecycle = "session"
)

type ProviderActionConfirmation struct {
	Mode ConfirmationMode `json:"mode"`
}

type ApprovalPreviewField struct {
	Pointer  string `json:"pointer"`
	Label    string `json:"label"`
	Format   string `json:"format,omitempty"`
	MaxChars int    `json:"max_chars,omitempty"`
}

type ProviderActionPolicy struct {
	Action               string                     `json:"action"`
	PermissionInput      string                     `json:"permission_input"`
	Confirmation         ProviderActionConfirmation `json:"confirmation"`
	Title                string                     `json:"title"`
	PreviewFields        []ApprovalPreviewField     `json:"preview_fields,omitempty"`
	MaxApprovalLifecycle ApprovalLifecycle          `json:"max_approval_lifecycle,omitempty"`
	ApprovalScopeFields  []string                   `json:"approval_scope_fields,omitempty"`
}

// HasScope reports whether the input may be set at the given scope. An input
// that declares none may be set at every scope.
func (i BindingInputSchema) HasScope(scope BindingScope) bool {
	return len(i.Scopes) == 0 || slices.Contains(i.Scopes, scope)
}

type BindingSchema struct {
	Inputs  []BindingInputSchema   `json:"inputs,omitempty"`
	Actions []ProviderActionPolicy `json:"actions,omitempty"`
	// Version stamps the schema; the host fills it from Meta.Version when empty.
	Version string `json:"version,omitempty"`
}

type TenantPolicy struct {
	TenantID string `json:"tenant_id"`
	Subject  string `json:"subject"`
}

type Context struct {
	Authorization string        `json:"authorization,omitempty"`
	Policy        *TenantPolicy `json:"policy,omitempty"`
	// Secrets holds the decrypted sensitive inputs for this call, keyed by input
	// name, including the current access token of any OAuth-backed secret.
	Secrets map[string]string `json:"secrets,omitempty"`
	// OAuthParams holds, per OAuth-backed input name, the non-secret values the
	// upstream returned when the tenant connected (QuickBooks' realmId).
	OAuthParams map[string]map[string]string `json:"oauth_params,omitempty"`
	// AcceptLanguage is the caller's Accept-Language ("es-MX,es;q=0.9"). Use it
	// to word user-facing text; it is a preference, never an authority.
	AcceptLanguage string `json:"accept_language,omitempty"`
}
type PickerOperation string

const (
	PickerOperationList     PickerOperation = "list"
	PickerOperationValidate PickerOperation = "validate"
)

type PickerItem struct {
	Value       string `json:"value"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
	Data        any    `json:"data,omitempty"`
}
type PickerValidation struct {
	Valid   bool   `json:"valid"`
	Message string `json:"message,omitempty"`
}
type PickerInput struct {
	Context        Context           `json:"context"`
	Operation      PickerOperation   `json:"operation"`
	InputName      string            `json:"input_name"`
	TargetTenantID string            `json:"target_tenant_id,omitempty"`
	Dependencies   map[string]string `json:"dependencies,omitempty"`
	Query          string            `json:"query,omitempty"`
	Cursor         string            `json:"cursor,omitempty"`
	Limit          int               `json:"limit,omitempty"`
	SelectedValues []string          `json:"selected_values,omitempty"`
}
type PickerOutput struct {
	Items      []PickerItem      `json:"items,omitempty"`
	NextCursor string            `json:"next_cursor,omitempty"`
	Validation *PickerValidation `json:"validation,omitempty"`
}

type Request struct {
	Provider       string                 `json:"provider"`
	Action         string                 `json:"action"`
	ResourceID     string                 `json:"resource_id"`
	Params         map[string]interface{} `json:"params,omitempty"`
	GovernedInputs []GovernedInput        `json:"governed_inputs,omitempty"`
}

// GovernedInput carries an already host-validated internal provider URL.
// It is additive to protocol-v1 requests.
type GovernedInput struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type ProtectedResource struct {
	Provider     string `json:"provider"`
	ResourceType string `json:"resource_type"`
	ResourceID   string `json:"resource_id"`
}

type CapabilityGrant struct {
	TenantID     string   `json:"tenant_id"`
	Provider     string   `json:"provider"`
	ResourceType string   `json:"resource_type"`
	ResourceID   string   `json:"resource_id"`
	Scopes       []string `json:"scopes"`
	ExpiresAt    int64    `json:"expires_at"`
	Signature    string   `json:"signature,omitempty"`
}

type ToolsResponse struct {
	Tools []mcp.Tool `json:"tools"`
}

type MapRequestInput struct {
	ToolName  string                 `json:"tool_name"`
	Arguments map[string]interface{} `json:"arguments,omitempty"`
}

type MapRequestOutput struct {
	Request *Request `json:"request"`
}

type ResolveResourceInput struct {
	Context Context  `json:"context"`
	Request *Request `json:"request"`
}

type ResolveResourceOutput struct {
	Resource *ProtectedResource `json:"resource"`
}

// ApprovalPreviewInput asks a provider for extra rows to show on the approval
// card for Request, at the moment the approval is created. It is optional: a
// provider that sets no ApprovalPreview callback contributes nothing, and the
// host shows only the preview the provider's binding schema declares.
type ApprovalPreviewInput struct {
	Context  Context            `json:"context"`
	Request  *Request           `json:"request"`
	Resource *ProtectedResource `json:"resource,omitempty"`
}

// ApprovalPreviewRow is one display-only row on the approval card. It is never
// part of what is approved. Replaces names the Pointer of a declared preview
// field this row stands in for (for example "/params/message_id", so a bare ID
// gives way to the message text it refers to); when empty the row is appended.
// Return no rows when the context cannot be resolved: the declared row stays.
type ApprovalPreviewRow struct {
	Label    string `json:"label"`
	Value    string `json:"value"`
	Format   string `json:"format,omitempty"`
	Replaces string `json:"replaces,omitempty"`
}

type ApprovalPreviewOutput struct {
	Rows []ApprovalPreviewRow `json:"rows"`
}

type MapScopeInput struct {
	Action string `json:"action"`
}

type MapScopeOutput struct {
	Scope string `json:"scope"`
}

type ExecuteInput struct {
	Context Context  `json:"context"`
	Request *Request `json:"request"`
}

type DelegatedDownload struct {
	ResourceID       string                 `json:"resource_id"`
	Filename         string                 `json:"filename,omitempty"`
	ContentType      string                 `json:"content_type,omitempty"`
	ExpiresInSeconds int                    `json:"expires_in_seconds,omitempty"`
	Params           map[string]interface{} `json:"params,omitempty"`
	NextStep         string                 `json:"next_step,omitempty"`
	// StageToFileStore, when true, asks the host to materialize this download and
	// stage it into the shared tenant file store, returning the file provider's
	// governed URLs (system_internal_provider_url/user_external_download_url) instead of a
	// per-provider delegated-download ticket. Prefer this for generated content so
	// it lands in the same store as every other provider's output.
	StageToFileStore bool `json:"stage_to_file_store,omitempty"`
	// Path is the optional relative destination within the tenant file store when
	// StageToFileStore is set. Leave empty to use a conventional .staging path.
	Path string `json:"path,omitempty"`
}

type ParseSettingsInput struct {
	TenantID string                 `json:"tenant_id"`
	Token    string                 `json:"token,omitempty"`
	Settings map[string]interface{} `json:"settings,omitempty"`
}

type ParseSettingsOutput struct {
	Grants []CapabilityGrant `json:"grants"`
}

type ComputeBindingInput struct {
	// Secret is deprecated and is now passed as an empty string. Binding signatures
	// are computed automatically on the host, so providers do not need the secret.
	Secret string                 `json:"secret"`
	Params map[string]interface{} `json:"params,omitempty"`
}

type BindingAttribute struct {
	Value     string `json:"value"`
	Signature string `json:"signature,omitempty"`
}

type BindingEnvelope struct {
	Bindings map[string]BindingAttribute `json:"bindings,omitempty"`
}

type ComputeBindingOutput struct {
	Binding  map[string]string `json:"binding,omitempty"`
	Envelope *BindingEnvelope  `json:"envelope,omitempty"`
}

type IsAvailableInput struct {
	Context  Context `json:"context"`
	TenantID string  `json:"tenant_id,omitempty"`
}

type FetchDownloadInput struct {
	Context  Context           `json:"context"`
	Download DelegatedDownload `json:"download"`
	// Offset is the byte of the content the caller wants to start from: a
	// governed download URL's pos parameter, and what an HTTP Range request is
	// counted from. It is sent on both fetch-download and stream-download and the
	// SDK applies it for every provider, so a FetchDownload or StreamDownload
	// callback always sees 0 and returns the whole content. An offset past the
	// end of the content is answered with a 416.
	Offset int64 `json:"offset,omitempty"`
}

type FetchDownloadOutput struct {
	ContentBase64 string `json:"content_base64"`
	ContentType   string `json:"content_type,omitempty"`
	Filename      string `json:"filename,omitempty"`
}

// RangeNotSatisfiableBody is the JSON body of the 416 a provider answers when a
// download offset lies past the end of its content. The length is in the signed
// body so the host can answer its own client with Content-Range: bytes */<length>.
type RangeNotSatisfiableBody struct {
	Message       string `json:"message"`
	ContentLength int64  `json:"content_length"`
}
