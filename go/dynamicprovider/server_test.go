package dynamicprovider

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestStreamDownloadSignsResponseTrailer(t *testing.T) {
	secret := []byte("test-secret")
	body := "streamed content"
	server := NewServer(Meta{Name: "sample"}, secret, Callbacks{
		StreamDownload: func(FetchDownloadInput) (io.ReadCloser, int64, string, string, error) {
			return io.NopCloser(strings.NewReader(body)), int64(len(body)), "out.txt", "text/plain", nil
		},
	})

	requestBody, err := json.Marshal(FetchDownloadInput{})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/provider/stream-download", bytes.NewReader(requestBody))
	rr := httptest.NewRecorder()

	server.wrapStreamDownload(rr, req)

	resp := rr.Result()
	gotBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	if string(gotBody) != body {
		t.Fatalf("unexpected response body %q", string(gotBody))
	}
	timestamp := strings.TrimSpace(resp.Header.Get(DynamicProviderTimestampHeader))
	if timestamp == "" {
		t.Fatal("missing response timestamp")
	}
	if key := resp.Header.Get(DynamicProviderKeyHeader); key != "sample" {
		t.Fatalf("expected key sample, got %q", key)
	}
	signature := strings.TrimSpace(resp.Trailer.Get(DynamicProviderSignatureHeader))
	if signature == "" {
		t.Fatal("missing response signature trailer")
	}
	digest := sha256.Sum256(gotBody)
	expected := SignResponseDigest(req.Method, req.URL.Path, timestamp, http.StatusOK, hex.EncodeToString(digest[:]), secret)
	if signature != expected {
		t.Fatalf("unexpected response signature %q, want %q", signature, expected)
	}
}

func TestWrapParseSettings_ProviderSecrets(t *testing.T) {
	t.Setenv("PROVIDER_SECRETS", "secret-key-1, secret-key-2, ntn_1234567890")

	meta := Meta{
		Name: "test-provider",
		BindingSchema: &BindingSchema{
			Inputs: []BindingInputSchema{
				{
					Name:       "fathom_api_key",
					SettingKey: "fathom_api_key",
					Secret:     true,
					EnvKey:     "FATHOM_API_KEY",
				},
				{
					Name:       "notion_api_key",
					SettingKey: "notion_api_key",
					Hash:       true,
					EnvKey:     "NOTION_API_KEY",
				},
			},
		},
	}

	secret := []byte("test-secret")
	server := NewServer(meta, secret, Callbacks{
		ParseSettings: func(input ParseSettingsInput) (ParseSettingsOutput, error) {
			return ParseSettingsOutput{}, nil
		},
	})

	// Case 1: Match raw secret token (secret-key-2)
	body, _ := json.Marshal(ParseSettingsInput{
		TenantID: "tenant-1",
		Settings: map[string]interface{}{
			"fathom_api_key": "secret-key-2",
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/provider/parse-settings", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	server.wrapParseSettings(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200 for raw secret-key-2, got %d: %s", rr.Code, rr.Body.String())
	}

	// Case 2: Match SHA256 hash digest of ntn_1234567890
	h := sha256.Sum256([]byte("ntn_1234567890"))
	hashDigest := hex.EncodeToString(h[:])
	body, _ = json.Marshal(ParseSettingsInput{
		TenantID: "tenant-2",
		Settings: map[string]interface{}{
			"notion_api_key": hashDigest,
		},
	})
	req = httptest.NewRequest(http.MethodPost, "/v1/provider/parse-settings", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	server.wrapParseSettings(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200 for SHA256 hashDigest, got %d: %s", rr.Code, rr.Body.String())
	}

	// Case 3: Invalid secret token should return status 401
	body, _ = json.Marshal(ParseSettingsInput{
		TenantID: "tenant-3",
		Settings: map[string]interface{}{
			"fathom_api_key": "invalid-secret",
		},
	})
	req = httptest.NewRequest(http.MethodPost, "/v1/provider/parse-settings", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	server.wrapParseSettings(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401 for invalid secret, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestWrapApprovalPreview(t *testing.T) {
	post := func(server *Server, input ApprovalPreviewInput) *httptest.ResponseRecorder {
		body, _ := json.Marshal(input)
		req := httptest.NewRequest(http.MethodPost, "/v1/provider/approval-preview", bytes.NewReader(body))
		rr := httptest.NewRecorder()
		server.wrapApprovalPreview(rr, req)
		return rr
	}
	input := ApprovalPreviewInput{
		Request: &Request{Provider: "sample", Action: "send", Params: map[string]interface{}{"message_id": "m1"}},
	}

	t.Run("rows round-trip", func(t *testing.T) {
		server := NewServer(Meta{Name: "sample"}, []byte("s"), Callbacks{
			ApprovalPreview: func(in ApprovalPreviewInput) (ApprovalPreviewOutput, error) {
				if in.Request == nil || in.Request.Params["message_id"] != "m1" {
					t.Fatalf("request not delivered: %+v", in.Request)
				}
				return ApprovalPreviewOutput{Rows: []ApprovalPreviewRow{{Label: "Replying to Ann", Value: "hi", Replaces: "/params/message_id"}}}, nil
			},
		})
		rr := post(server, input)
		if rr.Code != http.StatusOK {
			t.Fatalf("status %d: %s", rr.Code, rr.Body.String())
		}
		var out ApprovalPreviewOutput
		if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		if len(out.Rows) != 1 || out.Rows[0].Replaces != "/params/message_id" {
			t.Fatalf("unexpected rows: %+v", out.Rows)
		}
	})
	t.Run("no callback answers 404 so the host knows there is nothing to add", func(t *testing.T) {
		server := NewServer(Meta{Name: "sample"}, []byte("s"), Callbacks{})
		if rr := post(server, input); rr.Code != http.StatusNotFound {
			t.Fatalf("status %d, want 404", rr.Code)
		}
	})
	t.Run("a callback error is a failure, not an empty result", func(t *testing.T) {
		server := NewServer(Meta{Name: "sample"}, []byte("s"), Callbacks{
			ApprovalPreview: func(ApprovalPreviewInput) (ApprovalPreviewOutput, error) {
				return ApprovalPreviewOutput{}, errors.New("upstream 403")
			},
		})
		if rr := post(server, input); rr.Code != http.StatusBadRequest {
			t.Fatalf("status %d, want 400", rr.Code)
		}
	})
}

type seekableBody struct {
	*strings.Reader
}

func (seekableBody) Close() error { return nil }

const offsetTestContent = "0123456789abcdef"

func postOffset(server *Server, handler http.HandlerFunc, path string, offset int) *http.Response {
	body := `{"download":{"resource_id":"r"},"offset":` + strconv.Itoa(offset) + `}`
	rr := httptest.NewRecorder()
	handler(rr, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	return rr.Result()
}

func TestMetaTellsTheHostDownloadsHonourAnOffset(t *testing.T) {
	server := NewServer(Meta{Name: "sample"}, []byte("test-secret"), Callbacks{})
	rr := httptest.NewRecorder()
	server.routes().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/v1/provider/meta", nil))
	var meta Meta
	if err := json.Unmarshal(rr.Body.Bytes(), &meta); err != nil || !meta.DownloadOffset {
		t.Fatalf("meta = %s (%v), want download_offset true", rr.Body.String(), err)
	}
}

func TestFetchDownloadAppliesTheOffsetForEveryProvider(t *testing.T) {
	var seen int64 = -1
	server := NewServer(Meta{Name: "sample"}, []byte("test-secret"), Callbacks{
		FetchDownload: func(in FetchDownloadInput) (FetchDownloadOutput, error) {
			seen = in.Offset
			return FetchDownloadOutput{ContentBase64: base64.StdEncoding.EncodeToString([]byte(offsetTestContent))}, nil
		},
	})
	resp := postOffset(server, server.wrapFetchDownload, "/v1/provider/fetch-download", 10)
	var out FetchDownloadOutput
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	got, _ := base64.StdEncoding.DecodeString(out.ContentBase64)
	if string(got) != "abcdef" || seen != 0 {
		t.Fatalf("tail=%q, callback saw offset %d; the SDK should apply it and the callback should see 0", got, seen)
	}
	if resp := postOffset(server, server.wrapFetchDownload, "/v1/provider/fetch-download", 16); resp.StatusCode != http.StatusOK {
		t.Fatalf("an offset at the end is an empty tail, got %d", resp.StatusCode)
	}
	past := postOffset(server, server.wrapFetchDownload, "/v1/provider/fetch-download", 17)
	if past.StatusCode != http.StatusRequestedRangeNotSatisfiable {
		t.Fatalf("an offset past the end should be 416, got %d", past.StatusCode)
	}
	assertRangeNotSatisfiableCarriesLength(t, past, int64(len(offsetTestContent)))
}

func TestStreamDownloadAppliesTheOffsetForEveryProvider(t *testing.T) {
	for name, stream := range map[string]func() io.ReadCloser{
		"plain stream":    func() io.ReadCloser { return io.NopCloser(strings.NewReader(offsetTestContent)) },
		"seekable stream": func() io.ReadCloser { return seekableBody{strings.NewReader(offsetTestContent)} },
	} {
		server := NewServer(Meta{Name: "sample"}, []byte("test-secret"), Callbacks{
			StreamDownload: func(in FetchDownloadInput) (io.ReadCloser, int64, string, string, error) {
				if in.Offset != 0 {
					t.Errorf("%s: the callback saw offset %d, want 0", name, in.Offset)
				}
				return stream(), 0, "out.txt", "text/plain", nil
			},
		})
		resp := postOffset(server, server.wrapStreamDownload, "/v1/provider/stream-download", 10)
		got, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK || string(got) != "abcdef" {
			t.Fatalf("%s: status=%d body=%q, want the tail from byte 10", name, resp.StatusCode, got)
		}
		digest := sha256.Sum256(got)
		want := SignResponseDigest(http.MethodPost, "/v1/provider/stream-download", resp.Header.Get(DynamicProviderTimestampHeader), http.StatusOK, hex.EncodeToString(digest[:]), []byte("test-secret"))
		if resp.Trailer.Get(DynamicProviderSignatureHeader) != want {
			t.Fatalf("%s: the signature must cover the bytes actually sent", name)
		}
		if resp := postOffset(server, server.wrapStreamDownload, "/v1/provider/stream-download", 16); resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: an offset at the end is an empty tail, got %d", name, resp.StatusCode)
		}
		past := postOffset(server, server.wrapStreamDownload, "/v1/provider/stream-download", 17)
		if past.StatusCode != http.StatusRequestedRangeNotSatisfiable {
			t.Fatalf("%s: an offset past the end should be 416, got %d", name, past.StatusCode)
		}
		assertRangeNotSatisfiableCarriesLength(t, past, int64(len(offsetTestContent)))
	}
}

// assertRangeNotSatisfiableCarriesLength checks that a 416 reports how long the
// content is, in its body, which the response signature covers.
func assertRangeNotSatisfiableCarriesLength(t *testing.T, resp *http.Response, want int64) {
	t.Helper()
	defer resp.Body.Close()
	var body RangeNotSatisfiableBody
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("a 416 should carry a JSON body: %v", err)
	}
	if body.ContentLength != want || body.Message == "" {
		t.Fatalf("416 body = %+v, want content_length %d and a message", body, want)
	}
}

func TestResponseSignatureVerifiersAgreeWithTheSigners(t *testing.T) {
	secret := []byte("s")
	body := []byte(`{"ok":true}`)
	sig := SignResponse("POST", "/v1/provider/execute", "2026-01-01T00:00:00Z", 200, body, secret)
	if !VerifyResponseSignature("POST", "/v1/provider/execute", "2026-01-01T00:00:00Z", 200, body, sig, secret) {
		t.Fatal("a response signed with SignResponse must verify")
	}
	if VerifyResponseSignature("POST", "/v1/provider/execute", "2026-01-01T00:00:00Z", 500, body, sig, secret) {
		t.Fatal("the status code is signed; a different one must not verify")
	}
}
