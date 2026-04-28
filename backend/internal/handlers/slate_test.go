package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/rafael-takahashi/slate/backend/internal/storage"
)

type fakeSlateStore struct {
	getOrCreateFn func(ctx context.Context, path string) (storage.Slate, error)
	writeFn       func(ctx context.Context, path, content string, baseVersion int) (int, error)

	gotPath        string
	gotContent     string
	gotBaseVersion int
	getCalls       int
}

func (f *fakeSlateStore) GetOrCreate(ctx context.Context, path string) (storage.Slate, error) {
	f.getCalls++
	f.gotPath = path
	if f.getOrCreateFn != nil {
		return f.getOrCreateFn(ctx, path)
	}
	return storage.Slate{Path: path}, nil
}

func (f *fakeSlateStore) Write(ctx context.Context, path, content string, baseVersion int) (int, error) {
	f.gotPath = path
	f.gotContent = content
	f.gotBaseVersion = baseVersion
	if f.writeFn != nil {
		return f.writeFn(ctx, path, content, baseVersion)
	}
	return baseVersion + 1, nil
}

func newSlateRouter(h *SlateHandler) *chi.Mux {
	r := chi.NewRouter()
	r.Get("/slate/*", h.Get)
	r.Post("/slate/*", h.Post)
	return r
}

func decodeBody(t *testing.T, body io.Reader, into any) {
	t.Helper()
	if err := json.NewDecoder(body).Decode(into); err != nil {
		t.Fatalf("decode: %v", err)
	}
}

func TestSlateGet_OK(t *testing.T) {
	fake := &fakeSlateStore{
		getOrCreateFn: func(ctx context.Context, path string) (storage.Slate, error) {
			return storage.Slate{Path: path, Content: "hello", Version: 3}, nil
		},
	}
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/slate/foo/bar", nil)
	newSlateRouter(&SlateHandler{Slates: fake}).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var got slateResponse
	decodeBody(t, rr.Body, &got)
	if got.Content != "hello" || got.Version != 3 {
		t.Fatalf("body = %+v", got)
	}
	if fake.gotPath != "foo/bar" {
		t.Fatalf("path = %q", fake.gotPath)
	}
}

func TestSlateGet_InvalidPath(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/slate/foo.bar", nil)
	newSlateRouter(&SlateHandler{Slates: &fakeSlateStore{}}).ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestSlateGet_StoreError(t *testing.T) {
	fake := &fakeSlateStore{
		getOrCreateFn: func(ctx context.Context, path string) (storage.Slate, error) {
			return storage.Slate{}, errors.New("boom")
		},
	}
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/slate/foo", nil)
	newSlateRouter(&SlateHandler{Slates: fake}).ServeHTTP(rr, req)
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

func postSlate(body string) *http.Request {
	req := httptest.NewRequest("POST", "/slate/foo", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func TestSlatePost_OK(t *testing.T) {
	fake := &fakeSlateStore{
		writeFn: func(ctx context.Context, path, content string, baseVersion int) (int, error) {
			return 5, nil
		},
	}
	rr := httptest.NewRecorder()
	req := postSlate(`{"content":"hi","base_version":4}`)
	newSlateRouter(&SlateHandler{Slates: fake}).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d", rr.Code)
	}
	var got writeResponse
	decodeBody(t, rr.Body, &got)
	if got.Version != 5 {
		t.Fatalf("version = %d", got.Version)
	}
	if fake.gotContent != "hi" || fake.gotBaseVersion != 4 || fake.gotPath != "foo" {
		t.Fatalf("fake state: path=%q content=%q base=%d", fake.gotPath, fake.gotContent, fake.gotBaseVersion)
	}
}

func TestSlatePost_InvalidPath(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/slate/bad.path", strings.NewReader(`{}`))
	newSlateRouter(&SlateHandler{Slates: &fakeSlateStore{}}).ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rr.Code)
	}
}

func TestSlatePost_BadJSON(t *testing.T) {
	rr := httptest.NewRecorder()
	req := postSlate(`{not json`)
	newSlateRouter(&SlateHandler{Slates: &fakeSlateStore{}}).ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rr.Code)
	}
}

func TestSlatePost_BodyTooLarge(t *testing.T) {
	big := strings.Repeat("a", maxBodyBytes+10)
	rr := httptest.NewRecorder()
	req := postSlate(`{"content":"` + big + `"}`)
	newSlateRouter(&SlateHandler{Slates: &fakeSlateStore{}}).ServeHTTP(rr, req)
	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rr.Code)
	}
}

func TestSlatePost_ContentTooLarge(t *testing.T) {
	// Body within maxBodyBytes but content field > maxContentBytes.
	content := strings.Repeat("a", maxContentBytes+1)
	body, _ := json.Marshal(writeRequest{Content: content, BaseVersion: 0})
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/slate/foo", strings.NewReader(string(body)))
	newSlateRouter(&SlateHandler{Slates: &fakeSlateStore{}}).ServeHTTP(rr, req)
	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rr.Code)
	}
}

func TestSlatePost_Locked(t *testing.T) {
	fake := &fakeSlateStore{
		writeFn: func(ctx context.Context, path, content string, baseVersion int) (int, error) {
			return 0, storage.ErrLocked
		},
	}
	rr := httptest.NewRecorder()
	newSlateRouter(&SlateHandler{Slates: fake}).ServeHTTP(rr, postSlate(`{"content":"x","base_version":0}`))
	if rr.Code != http.StatusLocked {
		t.Fatalf("status = %d, want 423", rr.Code)
	}
}

func TestSlatePost_BadBase(t *testing.T) {
	fake := &fakeSlateStore{
		writeFn: func(ctx context.Context, path, content string, baseVersion int) (int, error) {
			return 0, storage.ErrBadBase
		},
	}
	rr := httptest.NewRecorder()
	newSlateRouter(&SlateHandler{Slates: fake}).ServeHTTP(rr, postSlate(`{"content":"x","base_version":99}`))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestSlatePost_Conflict(t *testing.T) {
	fake := &fakeSlateStore{
		writeFn: func(ctx context.Context, path, content string, baseVersion int) (int, error) {
			return 0, storage.ErrConflict
		},
		getOrCreateFn: func(ctx context.Context, path string) (storage.Slate, error) {
			return storage.Slate{Path: path, Content: "current", Version: 7}, nil
		},
	}
	rr := httptest.NewRecorder()
	newSlateRouter(&SlateHandler{Slates: fake}).ServeHTTP(rr, postSlate(`{"content":"x","base_version":3}`))
	if rr.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rr.Code)
	}
	var got slateResponse
	decodeBody(t, rr.Body, &got)
	if got.Content != "current" || got.Version != 7 {
		t.Fatalf("body = %+v", got)
	}
}

func TestSlatePost_ConflictThenGetFails(t *testing.T) {
	fake := &fakeSlateStore{
		writeFn: func(ctx context.Context, path, content string, baseVersion int) (int, error) {
			return 0, storage.ErrConflict
		},
		getOrCreateFn: func(ctx context.Context, path string) (storage.Slate, error) {
			return storage.Slate{}, errors.New("boom")
		},
	}
	rr := httptest.NewRecorder()
	newSlateRouter(&SlateHandler{Slates: fake}).ServeHTTP(rr, postSlate(`{"content":"x","base_version":3}`))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

func TestSlatePost_GenericStoreError(t *testing.T) {
	fake := &fakeSlateStore{
		writeFn: func(ctx context.Context, path, content string, baseVersion int) (int, error) {
			return 0, errors.New("boom")
		},
	}
	rr := httptest.NewRecorder()
	newSlateRouter(&SlateHandler{Slates: fake}).ServeHTTP(rr, postSlate(`{"content":"x","base_version":0}`))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}
