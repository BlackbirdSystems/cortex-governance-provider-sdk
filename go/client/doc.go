// Package client is the interface a caller of the governance kernel, such as
// cortex-agent, uses to talk to it. For now it holds the types the kernel's
// control API exchanges, defined once so the kernel and its callers cannot
// disagree about them; the calls themselves are not here.
//
// It is separate from package provider on purpose. provider is what a provider
// implements; this is what a caller of the kernel sees.
package client
