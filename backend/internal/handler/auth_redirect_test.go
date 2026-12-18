package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecureSystemProxyRedirectsStripsHeadersAcrossOrigins(t *testing.T) {
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return nil }}
	secureSystemProxyRedirects(client)

	original := httptest.NewRequest(http.MethodGet, "https://muse.example/v1/audio/task-1/content", nil)
	next := httptest.NewRequest(http.MethodGet, "https://cdn.example/audio.mp3", nil)
	next.Header.Set("Authorization", "Bearer secret")
	next.Header.Set("X-API-Key", "secret")
	next.Header.Set("X-Channel-Token", "secret")
	if err := client.CheckRedirect(next, []*http.Request{original}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Authorization", "X-API-Key", "X-Channel-Token"} {
		if got := next.Header.Get(name); got != "" {
			t.Fatalf("%s leaked across redirect: %q", name, got)
		}
	}
}

func TestSecureSystemProxyRedirectsKeepsSameOriginHeaders(t *testing.T) {
	client := &http.Client{}
	secureSystemProxyRedirects(client)

	original := httptest.NewRequest(http.MethodGet, "https://muse.example/v1/audio/task-1/content", nil)
	next := httptest.NewRequest(http.MethodGet, "https://muse.example/v1/audio/task-1/content?download=1", nil)
	next.Header.Set("Authorization", "Bearer secret")
	if err := client.CheckRedirect(next, []*http.Request{original}); err != nil {
		t.Fatal(err)
	}
	if got := next.Header.Get("Authorization"); got != "Bearer secret" {
		t.Fatalf("same-origin authorization = %q", got)
	}
}

func TestSecureSystemProxyRedirectsRejectsHTTPSDowngrade(t *testing.T) {
	client := &http.Client{}
	secureSystemProxyRedirects(client)

	original := httptest.NewRequest(http.MethodGet, "https://muse.example/v1/audio/task-1/content", nil)
	next := httptest.NewRequest(http.MethodGet, "http://muse.example/audio.mp3", nil)
	if err := client.CheckRedirect(next, []*http.Request{original}); err == nil {
		t.Fatal("HTTPS downgrade redirect must be rejected")
	}
}
