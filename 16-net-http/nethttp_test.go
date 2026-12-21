package nethttp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func discardLogger() *log.Logger {
	return log.New(io.Discard, "", 0)
}

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	HealthHandler(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	if body := strings.TrimSpace(rec.Body.String()); body != `{"status":"ok"}` {
		t.Errorf("body = %s", body)
	}
}

func TestLoggingMiddleware(t *testing.T) {
	var buf bytes.Buffer
	logger := log.New(&buf, "", 0)

	h := Logging(logger)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/tea", nil))

	if !strings.HasPrefix(buf.String(), "GET /tea 418") {
		t.Errorf("log = %q", buf.String())
	}
}

func TestRecoverMiddleware(t *testing.T) {
	var buf bytes.Buffer
	logger := log.New(&buf, "", 0)

	h := Chain(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("beklenmeyen durum")
	}), Logging(logger), Recover(logger))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/boom", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, 500 bekleniyordu", rec.Code)
	}
	if !strings.Contains(buf.String(), "panic: beklenmeyen durum") || !strings.Contains(buf.String(), "GET /boom 500") {
		t.Errorf("log = %q", buf.String())
	}
}

func TestContactsAPI(t *testing.T) {
	h := NewHandler(NewMemoryStore(), discardLogger())

	steps := []struct {
		name     string
		method   string
		path     string
		body     string
		wantCode int
		wantBody string
	}{
		{"boş liste", "GET", "/contacts", "", 200, `[]`},
		{"oluştur", "POST", "/contacts", `{"name":"Ali","phone":"555"}`, 201, `{"id":1,"name":"Ali","phone":"555"}`},
		{"ikinci kişi", "POST", "/contacts", `{"name":"Ayşe","phone":"444"}`, 201, `{"id":2,"name":"Ayşe","phone":"444"}`},
		{"getir", "GET", "/contacts/1", "", 200, `{"id":1,"name":"Ali","phone":"555"}`},
		{"liste", "GET", "/contacts", "", 200, `[{"id":1,"name":"Ali","phone":"555"},{"id":2,"name":"Ayşe","phone":"444"}]`},
		{"güncelle", "PUT", "/contacts/1", `{"name":"Ali Veli","phone":"555"}`, 200, `{"id":1,"name":"Ali Veli","phone":"555"}`},
		{"sil", "DELETE", "/contacts/2", "", 204, ``},
		{"silineni getir", "GET", "/contacts/2", "", 404, `{"error":"kişi bulunamadı"}`},
		{"geçersiz id", "GET", "/contacts/abc", "", 400, `{"error":"id pozitif bir sayı olmalı"}`},
		{"bozuk JSON", "POST", "/contacts", `{"name":`, 400, ``},
		{"bilinmeyen alan", "POST", "/contacts", `{"name":"A","phone":"1","age":3}`, 400, ``},
		{"boş gövde", "POST", "/contacts", ``, 400, `{"error":"istek gövdesi boş"}`},
		{"doğrulama", "POST", "/contacts", `{"name":"","phone":""}`, 422, `{"error":"name boş olamaz\nphone boş olamaz"}`},
		{"olmayanı güncelle", "PUT", "/contacts/99", `{"name":"X","phone":"1"}`, 404, ``},
		{"olmayanı sil", "DELETE", "/contacts/99", "", 404, ``},
		{"yanlış method", "PATCH", "/contacts/1", "", 405, ``},
		{"health", "GET", "/health", "", 200, `{"status":"ok"}`},
	}

	for _, s := range steps {
		t.Run(s.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(s.method, s.path, strings.NewReader(s.body)))

			if rec.Code != s.wantCode {
				t.Fatalf("status = %d, %d bekleniyordu (body: %s)", rec.Code, s.wantCode, rec.Body)
			}
			if s.wantBody != "" && strings.TrimSpace(rec.Body.String()) != s.wantBody {
				t.Errorf("body = %s, %s bekleniyordu", strings.TrimSpace(rec.Body.String()), s.wantBody)
			}
		})
	}
}

func TestCreateSetsLocation(t *testing.T) {
	h := NewHandler(NewMemoryStore(), discardLogger())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/contacts", strings.NewReader(`{"name":"Ali","phone":"5"}`)))

	if loc := rec.Header().Get("Location"); loc != "/contacts/1" {
		t.Errorf("Location = %q", loc)
	}
}

func TestClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			select {
			case <-time.After(time.Second):
			case <-r.Context().Done():
			}
			return
		}
		HealthHandler(w, r)
	}))
	defer srv.Close()

	client := NewClient(100 * time.Millisecond)

	code, err := FetchStatus(context.Background(), client, srv.URL+"/health")
	if err != nil || code != http.StatusOK {
		t.Errorf("FetchStatus = %d, %v", code, err)
	}

	var body map[string]string
	if err := GetJSON(context.Background(), client, srv.URL+"/health", &body); err != nil || body["status"] != "ok" {
		t.Errorf("GetJSON = %v, %v", body, err)
	}

	start := time.Now()
	if _, err := FetchStatus(context.Background(), client, srv.URL+"/slow"); err == nil {
		t.Error("client timeout error vermedi")
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Error("timeout çok geç devreye girdi")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := FetchStatus(ctx, NewClient(time.Minute), srv.URL+"/slow"); !errors.Is(err, context.Canceled) {
		t.Errorf("iptal: err = %v", err)
	}
}

func TestGracefulShutdown(t *testing.T) {
	started := make(chan struct{})
	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		time.Sleep(100 * time.Millisecond)
		writeJSON(w, http.StatusOK, map[string]string{"status": "bitti"})
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := NewServer(ln.Addr().String(), h)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, srv, ln, time.Second) }()

	respCh := make(chan *http.Response, 1)
	go func() {
		resp, err := http.Get("http://" + ln.Addr().String())
		if err != nil {
			respCh <- nil
			return
		}
		respCh <- resp
	}()

	<-started
	cancel()

	resp := <-respCh
	if resp == nil {
		t.Fatal("süren istek shutdown sırasında kesildi")
	}
	defer resp.Body.Close()

	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	if body["status"] != "bitti" {
		t.Errorf("body = %v", body)
	}
	if err := <-done; err != nil {
		t.Errorf("Serve = %v", err)
	}
}
