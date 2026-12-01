package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBearerTokenTransportSetsAuthorization(t *testing.T) {
	var authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	request, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	transport := bearerTokenTransport{token: "test-token"}
	response, err := transport.RoundTrip(request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()

	if authorization != "Bearer test-token" {
		t.Fatalf("Authorization = %q, want %q", authorization, "Bearer test-token")
	}
}

func TestNewClientRequiresConfiguration(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		token   string
	}{
		{name: "missing base URL", baseURL: "", token: "test-token"},
		{name: "missing token", baseURL: "http://example.test/jira", token: ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("JIRA_BASE_URL", test.baseURL)
			t.Setenv("JIRA_API_TOKEN", test.token)
			if _, err := NewClient(); err == nil {
				t.Fatal("NewClient() error = nil, want configuration error")
			}
		})
	}
}

func TestClientPreservesContextPath(t *testing.T) {
	var requestPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.Copy(w, strings.NewReader(`{"id":"3699","key":"NSMAA-3699"}`))
	}))
	defer server.Close()

	t.Setenv("JIRA_BASE_URL", server.URL+"/jira")
	t.Setenv("JIRA_API_TOKEN", "test-token")
	client, err := NewClient()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Issue("NSMAA-3699"); err != nil {
		t.Fatal(err)
	}

	if requestPath != "/jira/rest/api/2/issue/NSMAA-3699" {
		t.Fatalf("request path = %q, want %q", requestPath, "/jira/rest/api/2/issue/NSMAA-3699")
	}
}
