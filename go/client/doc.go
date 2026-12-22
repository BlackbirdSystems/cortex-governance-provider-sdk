// Package client is the interface a caller of the governance kernel, such as
// cortex-agent, uses to talk to it: the kernel's control API (approvals, the
// provider catalog, pickers, bindings) and the types that API exchanges.
//
// It is separate from package provider on purpose. provider is what a provider
// implements; this is what a caller of the kernel uses. The two audiences share
// no code beyond the schema types they both exchange.
package client
