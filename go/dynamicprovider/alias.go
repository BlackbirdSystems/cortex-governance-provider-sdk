package dynamicprovider

import "github.com/blackbirdsystems/cortex-governance-provider-sdk/go/provider"

// Everything here is the package provider under its old name, so existing
// providers keep compiling. Add nothing: new code belongs in provider.

type (
	ApprovalLifecycle          = provider.ApprovalLifecycle
	ApprovalPreviewField       = provider.ApprovalPreviewField
	ApprovalPreviewInput       = provider.ApprovalPreviewInput
	ApprovalPreviewOutput      = provider.ApprovalPreviewOutput
	ApprovalPreviewRow         = provider.ApprovalPreviewRow
	BindingAttribute           = provider.BindingAttribute
	BindingEnvelope            = provider.BindingEnvelope
	BindingInputSchema         = provider.BindingInputSchema
	BindingSchema              = provider.BindingSchema
	BindingScope               = provider.BindingScope
	BindingType                = provider.BindingType
	Callbacks                  = provider.Callbacks
	CapabilityGrant            = provider.CapabilityGrant
	ComputeBindingInput        = provider.ComputeBindingInput
	ComputeBindingOutput       = provider.ComputeBindingOutput
	ConfirmationMode           = provider.ConfirmationMode
	Context                    = provider.Context
	DelegatedDownload          = provider.DelegatedDownload
	ExecuteInput               = provider.ExecuteInput
	FetchDownloadInput         = provider.FetchDownloadInput
	FetchDownloadOutput        = provider.FetchDownloadOutput
	GovernedInput              = provider.GovernedInput
	IsAvailableInput           = provider.IsAvailableInput
	MapRequestInput            = provider.MapRequestInput
	MapRequestOutput           = provider.MapRequestOutput
	MapScopeInput              = provider.MapScopeInput
	MapScopeOutput             = provider.MapScopeOutput
	Meta                       = provider.Meta
	ParseSettingsInput         = provider.ParseSettingsInput
	ParseSettingsOutput        = provider.ParseSettingsOutput
	PickerConfig               = provider.PickerConfig
	PickerInput                = provider.PickerInput
	PickerItem                 = provider.PickerItem
	PickerOperation            = provider.PickerOperation
	PickerOutput               = provider.PickerOutput
	PickerValidation           = provider.PickerValidation
	ProtectedResource          = provider.ProtectedResource
	ProviderActionConfirmation = provider.ProviderActionConfirmation
	ProviderActionPolicy       = provider.ProviderActionPolicy
	ProviderCapability         = provider.ProviderCapability
	ProviderOAuthConfig        = provider.ProviderOAuthConfig
	RangeNotSatisfiableBody    = provider.RangeNotSatisfiableBody
	Request                    = provider.Request
	ResolveResourceInput       = provider.ResolveResourceInput
	ResolveResourceOutput      = provider.ResolveResourceOutput
	Server                     = provider.Server
	TenantPolicy               = provider.TenantPolicy
	ToolsResponse              = provider.ToolsResponse
)

const (
	ApprovalLifecycleEveryTime     = provider.ApprovalLifecycleEveryTime
	ApprovalLifecycleSession       = provider.ApprovalLifecycleSession
	ApprovalLifecycleTask          = provider.ApprovalLifecycleTask
	BindingScopeRole               = provider.BindingScopeRole
	BindingScopeTenant             = provider.BindingScopeTenant
	BindingTypeBool                = provider.BindingTypeBool
	BindingTypeMultiSelect         = provider.BindingTypeMultiSelect
	BindingTypeNumber              = provider.BindingTypeNumber
	BindingTypePicker              = provider.BindingTypePicker
	BindingTypeSecret              = provider.BindingTypeSecret
	BindingTypeSelect              = provider.BindingTypeSelect
	BindingTypeSharedSecret        = provider.BindingTypeSharedSecret
	BindingTypeString              = provider.BindingTypeString
	ConfirmationModeAlways         = provider.ConfirmationModeAlways
	DynamicProviderKeyHeader       = provider.DynamicProviderKeyHeader
	DynamicProviderSignatureHeader = provider.DynamicProviderSignatureHeader
	DynamicProviderTimestampHeader = provider.DynamicProviderTimestampHeader
	InputSourceOAuth               = provider.InputSourceOAuth
	PickerOperationList            = provider.PickerOperationList
	PickerOperationValidate        = provider.PickerOperationValidate
	ProtocolVersion                = provider.ProtocolVersion
)

var (
	ErrOAuthNotConnected          = provider.ErrOAuthNotConnected
	ReservedAuthorizationParams   = provider.ReservedAuthorizationParams
	NewServer                     = provider.NewServer
	OAuthSecretInput              = provider.OAuthSecretInput
	SecretFromEnv                 = provider.SecretFromEnv
	SignRequest                   = provider.SignRequest
	SignResponse                  = provider.SignResponse
	SignResponseDigest            = provider.SignResponseDigest
	ValidateAuthorizationParams   = provider.ValidateAuthorizationParams
	VerifyRequestSignature        = provider.VerifyRequestSignature
	VerifyResponseSignature       = provider.VerifyResponseSignature
	VerifyResponseSignatureDigest = provider.VerifyResponseSignatureDigest
)
