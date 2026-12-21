package storage

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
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
		case "HEAD":
			mu.Lock()
			body, ok := objects[r.URL.Path]
			mu.Unlock()
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
			w.WriteHeader(http.StatusOK)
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

func TestWebDAVPutRejectsRemoteSizeMismatchAndCleansUp(t *testing.T) {
	t.Setenv("CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS", "127.0.0.1")
	var mu sync.Mutex
	objects := map[string][]byte{}
	deletes := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			body, _ := io.ReadAll(r.Body)
			if len(body) > 0 {
				body = body[:len(body)-1]
			}
			mu.Lock()
			objects[r.URL.Path] = body
			mu.Unlock()
			w.WriteHeader(http.StatusCreated)
			return
		}
		mu.Lock()
		body, ok := objects[r.URL.Path]
		mu.Unlock()
		switch r.Method {
		case http.MethodHead:
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
			w.WriteHeader(http.StatusOK)
		case http.MethodDelete:
			mu.Lock()
			delete(objects, r.URL.Path)
			deletes++
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	setting := Settings{Provider: webdavProvider, Endpoint: server.URL + "/dav", Username: "reader", Password: "secret"}
	payload := []byte("0123456789")
	_, err := PutOSSObjectContext(t.Context(), setting, "file.bin", "application/octet-stream", int64(len(payload)), bytes.NewReader(payload))
	if err == nil || !strings.Contains(err.Error(), "大小不一致") {
		t.Fatalf("PutOSSObjectContext() error = %v, want remote size mismatch", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(objects) != 0 || deletes != 1 {
		t.Fatalf("objects = %d, deletes = %d; want cleaned mismatch", len(objects), deletes)
	}
}

func TestWebDAVPutAllowsServersWithoutHeadVerification(t *testing.T) {
	t.Setenv("CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS", "127.0.0.1")
	var mu sync.Mutex
	objects := map[string][]byte{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			mu.Lock()
			objects[r.URL.Path] = body
			mu.Unlock()
			w.Header().Set("ETag", `"etag"`)
			w.WriteHeader(http.StatusCreated)
		case http.MethodHead:
			w.WriteHeader(http.StatusMethodNotAllowed)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	setting := Settings{Provider: webdavProvider, Endpoint: server.URL + "/dav", Username: "reader", Password: "secret"}
	payload := []byte("webdav-payload")
	etag, err := PutOSSObjectContext(t.Context(), setting, "file.bin", "application/octet-stream", int64(len(payload)), bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	if etag != "etag" {
		t.Fatalf("etag = %q", etag)
	}
	mu.Lock()
	defer mu.Unlock()
	if string(objects["/dav/file.bin"]) != string(payload) {
		t.Fatalf("stored payload = %q", objects["/dav/file.bin"])
	}
}
