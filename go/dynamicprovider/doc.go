// Package dynamicprovider is the old name of package provider and re-exports
// it unchanged, so existing providers keep compiling.
//
// Deprecated: use github.com/blackbirdsystems/cortex-governance-provider-sdk/go/provider.
// "Dynamic" describes how the host finds a provider, not what this package is.
// A client for callers of the governance kernel, such as cortex-agent, will get
// its own package in this module; it does not belong in either of these.
package dynamicprovider
