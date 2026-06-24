package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientCallSendsBearerTokenAndJSONBody(t *testing.T) {
	var gotAuth string
	var gotContentType string
	var gotPath string
	var gotBody map[string]string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotContentType = r.Header.Get("Content-Type")
		gotPath = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"ok","data":{"status":"success"},"request_id":"req_1"}`))
	}))
	defer server.Close()

	cli := New(server.URL, "rdak_test_secret_token", false)
	resp, err := cli.Call(context.Background(), http.MethodPost, "/open/v1/flight/search", map[string]string{
		"from_code": "PEK",
	})
	if err != nil {
		t.Fatalf("Call() error = %v", err)
	}

	if gotAuth != "Bearer rdak_test_secret_token" {
		t.Fatalf("Authorization = %q", gotAuth)
	}
	if !strings.HasPrefix(gotContentType, "application/json") {
		t.Fatalf("Content-Type = %q", gotContentType)
	}
	if gotPath != "/open/v1/flight/search" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotBody["from_code"] != "PEK" {
		t.Fatalf("body = %#v", gotBody)
	}
	if resp.RequestID != "req_1" {
		t.Fatalf("RequestID = %q", resp.RequestID)
	}
}

func TestClientCallReturnsAPIErrorWithResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":401,"message":"invalid token","data":null,"request_id":"req_bad"}`))
	}))
	defer server.Close()

	resp, err := New(server.URL, "rdak_test_bad", false).Call(context.Background(), http.MethodGet, "/open/v1/order/query", nil)
	if err == nil {
		t.Fatal("Call() error = nil, want API error")
	}
	if resp == nil || resp.RequestID != "req_bad" {
		t.Fatalf("response = %#v", resp)
	}
	if !strings.Contains(err.Error(), "invalid token") {
		t.Fatalf("error = %v", err)
	}
}

func TestMaskTokenKeepsPrefixAndSuffixOnly(t *testing.T) {
	got := maskToken("rdak_test_1234567890abcdef")
	if got != "rdak_test_12...cdef" {
		t.Fatalf("maskToken() = %q", got)
	}
}
