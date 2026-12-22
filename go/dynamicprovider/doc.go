// Package dynamicprovider is the host-provider protocol: its wire types,
// request signing and the server a provider implements it with.
//
// Deprecated: the name is wrong. "Dynamic" describes how the host finds a
// provider, not what this package is, and it mixes audiences that should not
// share a namespace. The SDK will have separate packages for:
//
//   - provider implementations (what a provider author writes against), to
//     live in github.com/blackbirdsystems/cortex-governance-provider-sdk/go/provider;
//   - a client for callers of the governance kernel, such as cortex-agent, to
//     talk to it, to live in its own client package.
//
// Neither exists yet. Nothing is removed and this package keeps working; new
// code should move to the replacements once they exist.
package dynamicprovider
