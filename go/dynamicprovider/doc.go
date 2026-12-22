// Package dynamicprovider is the host-provider protocol: its wire types,
// request signing and the server a provider implements it with.
//
// Deprecated: the name is wrong. "Dynamic" describes how the host finds a
// provider, not what this package is, and it mixes two audiences that should
// not share a namespace: what a provider implements, and what the governance
// host (the client side of the protocol) reads and writes. Provider
// implementations will move to the package
// github.com/blackbirdsystems/cortex-governance-provider-sdk/go/provider; the
// host-side wire types will get a namespace of their own. Nothing is removed
// yet and this package keeps working; new provider code should not be written
// against it once the replacement exists.
package dynamicprovider
