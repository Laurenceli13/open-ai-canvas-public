package storage

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestWebDAVPutGetRangeDelete(t *testing.T) {
	t.Setenv("CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS", "127.0.0.1")
	var mu sync.Mutex
	objects := map[string][]byte{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dav/prefix" || r.URL.Path == "/dav/prefix/users" {
			if r.Method == "MKCOL" {
				w.WriteHeader(http.StatusCreated)
				return
			}
			http.NotFound(w, r)
			return
		}
		switch r.Method {
		case "MKCOL":
			w.WriteHeader(http.StatusCreated)
		case "PUT":
			body, _ := io.ReadAll(r.Body)
			mu.Lock()
			objects[r.URL.Path] = body
			mu.Unlock()
			w.Header().Set("ETag", `"etag"`)
			w.WriteHeader(http.StatusCreated)
		case "GET":
			mu.Lock()
			body, ok := objects[r.URL.Path]
			mu.Unlock()
			if !ok {
				http.NotFound(w, r)
				return
			}
			if rangeValue := r.Header.Get("Range"); rangeValue == "bytes=0-3" {
				w.Header().Set("Content-Range", "bytes 0-3/16")
				w.WriteHeader(http.StatusPartialContent)
				_, _ = w.Write(body[:4])
				return
			}
			_, _ = w.Write(body)
		case "DELETE":
			mu.Lock()
			delete(objects, r.URL.Path)
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	setting := Settings{
		Provider: webdavProvider,
		Endpoint: server.URL + "/dav",
		Username: "reader",
		Password: "secret",
	}
	payload := []byte("webdav-payload")
	etag, err := PutOSSObjectContext(t.Context(), setting, "prefix/users/a.txt", "text/plain", int64(len(payload)), bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	if etag != "etag" {
		t.Fatalf("etag = %q", etag)
	}
	stream, err := GetOriginObjectRange(setting, "prefix/users/a.txt", "bytes=0-3")
	if err != nil {
		t.Fatal(err)
	}
	if stream.StatusCode != http.StatusPartialContent {
		t.Fatalf("status = %d", stream.StatusCode)
	}
	head, err := io.ReadAll(stream.Body)
	_ = stream.Body.Close()
	if err != nil || string(head) != "webd" {
		t.Fatalf("range = %q, err=%v", head, err)
	}
	if err := DeleteWebDAVObject(setting, "prefix/users/a.txt"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	_, exists := objects["/dav/prefix/users/a.txt"]
	mu.Unlock()
	if exists {
		t.Fatal("object was not deleted")
	}
}
