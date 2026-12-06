package blob

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestS3PutGetDeleteSignsRequests(t *testing.T) {
	var mu sync.Mutex
	files := map[string][]byte{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=AKID/") {
			t.Errorf("missing sigv4 authorization: %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("x-amz-content-sha256") == "" {
			t.Error("missing payload hash")
		}
		if !strings.HasPrefix(r.URL.Path, "/bucket/documents/") {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case http.MethodPut:
			data, _ := io.ReadAll(r.Body)
			files[r.URL.Path] = data
		case http.MethodGet:
			data, ok := files[r.URL.Path]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write(data)
		case http.MethodDelete:
			delete(files, r.URL.Path)
		}
	}))
	defer server.Close()

	client := &S3{Endpoint: server.URL, Bucket: "bucket", Region: "auto", AccessKey: "AKID", SecretKey: "secret"}
	ctx := context.Background()
	if err := client.Put(ctx, "documents/abc", "application/pdf", []byte("isi")); err != nil {
		t.Fatalf("put: %v", err)
	}
	data, err := client.Get(ctx, "documents/abc")
	if err != nil || string(data) != "isi" {
		t.Fatalf("get = %q, %v", data, err)
	}
	if err := client.Delete(ctx, "documents/abc"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := client.Get(ctx, "documents/abc"); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
