package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"yingce/backend/internal/model"
)

func TestWebDAVResourceReadValidatesRemoteSize(t *testing.T) {
	t.Setenv("CANVAS_ALLOW_PRIVATE_UPSTREAMS", "true")
	t.Setenv("CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS", "127.0.0.1")
	payload := []byte("webdav-image-bytes")
	tests := []struct {
		name         string
		rangeHeader  string
		status       int
		contentRange string
		lengthDelta  int
		wantData     []byte
		wantError    string
	}{
		{name: "full", status: http.StatusOK, wantData: payload},
		{name: "range", rangeHeader: "bytes=0-3", status: http.StatusPartialContent, contentRange: fmt.Sprintf("bytes 0-3/%d", len(payload)), wantData: payload[:4]},
		{name: "full length mismatch", status: http.StatusOK, lengthDelta: 2, wantError: "大小不一致"},
		{name: "range total mismatch", rangeHeader: "bytes=0-3", status: http.StatusPartialContent, contentRange: fmt.Sprintf("bytes 0-3/%d", len(payload)+2), wantError: "大小不一致"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/dav/users/user-1/image/test.png" {
					http.NotFound(w, r)
					return
				}
				body := payload
				if test.rangeHeader != "" {
					if r.Header.Get("Range") != test.rangeHeader {
						http.Error(w, "unexpected range", http.StatusBadRequest)
						return
					}
					body = payload[:4]
				}
				if test.contentRange != "" {
					w.Header().Set("Content-Range", test.contentRange)
				}
				w.Header().Set("Content-Length", strconv.Itoa(len(body)+test.lengthDelta))
				w.WriteHeader(test.status)
				_, _ = w.Write(body)
			}))
			defer server.Close()

			svc := newResourceTestService(t)
			settingJSON, err := json.Marshal(ossSettingValue{
				Enabled: true, Provider: "webdav", Endpoint: server.URL + "/dav",
				Username: "reader", Password: "secret", PathPrefix: "prefix",
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := svc.repo.SaveSystemSetting(&model.SystemSetting{Key: ossSettingKey, ValueJSON: string(settingJSON)}); err != nil {
				t.Fatal(err)
			}
			resource := model.Resource{
				ID: "resource-webdav", UserID: "user-1", Kind: "image", Status: model.ResourceStatusReady,
				Provider: "webdav", Endpoint: server.URL + "/dav", ObjectKey: "users/user-1/image/test.png",
				MimeType: "image/png", Size: int64(len(payload)),
			}
			if err := svc.repo.CreateResource(&resource); err != nil {
				t.Fatal(err)
			}
			stream, err := svc.OpenResourceRange("user-1", resource.ID, test.rangeHeader)
			if test.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantError) {
					t.Fatalf("OpenResourceRange() error = %v, want %q", err, test.wantError)
				}
				var appErr *AppError
				if !errors.As(err, &appErr) || appErr.Status != http.StatusBadGateway {
					t.Fatalf("OpenResourceRange() error = %#v, want 502", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			defer stream.Body.Close()
			got, err := io.ReadAll(stream.Body)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(test.wantData) {
				t.Fatalf("body = %q, want %q", got, test.wantData)
			}
		})
	}
}
