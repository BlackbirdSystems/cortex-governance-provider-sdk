package dynamicprovider_test

import (
	"testing"

	"github.com/blackbirdsystems/cortex-governance-provider-sdk/go/dynamicprovider"
	"github.com/blackbirdsystems/cortex-governance-provider-sdk/go/provider"
)

// A provider written against the old package name must keep compiling and
// must be handing the same types and values to the new one.
func TestOldNameIsTheNewPackage(t *testing.T) {
	var old dynamicprovider.Request = provider.Request{Provider: "p"}
	var back provider.Request = old
	if back.Provider != "p" {
		t.Fatalf("round trip through the old name lost data: %+v", back)
	}
	if dynamicprovider.ProtocolVersion != provider.ProtocolVersion {
		t.Fatal("the protocol version must be the same constant")
	}
	sig := dynamicprovider.SignRequest("POST", "/x", "t", []byte("b"), []byte("s"))
	if !provider.VerifyRequestSignature("POST", "/x", "t", []byte("b"), sig, []byte("s")) {
		t.Fatal("a request signed through the old name must verify through the new one")
	}
}
