package slate

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeStore struct {
	getFn   func(ctx context.Context, path Path) (Slate, error)
	writeFn func(ctx context.Context, path Path, content string, baseVersion int) (int, error)

	gotPath        Path
	gotContent     string
	gotBaseVersion int
	getCalls       int
	writeCalls     int
}

func (f *fakeStore) Get(ctx context.Context, path Path) (Slate, error) {
	f.getCalls++
	f.gotPath = path
	if f.getFn != nil {
		return f.getFn(ctx, path)
	}
	return Slate{Path: path}, nil
}

func (f *fakeStore) Write(ctx context.Context, path Path, content string, baseVersion int) (int, error) {
	f.writeCalls++
	f.gotPath = path
	f.gotContent = content
	f.gotBaseVersion = baseVersion
	if f.writeFn != nil {
		return f.writeFn(ctx, path, content, baseVersion)
	}
	return baseVersion + 1, nil
}

func newRouter(h *Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /slate/{path...}", h.Get)
	mux.HandleFunc("POST /slate/{path...}", h.Post)
	return mux
}

func decodeBody(t *testing.T, body io.Reader, into any) {
	t.Helper()
	if err := json.NewDecoder(body).Decode(into); err != nil {
		t.Fatalf("decode: %v", err)
	}
}

func TestGet_OK(t *testing.T) {
	fake := &fakeStore{
		getFn: func(ctx context.Context, path Path) (Slate, error) {
			return Slate{Path: path, Content: "hello", Version: 3}, nil
		},
	}
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/slate/foo/bar", nil)
	newRouter(&Handler{Store: fake}).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var got response
	decodeBody(t, rr.Body, &got)
	if got.Content != "hello" || got.Version != 3 {
		t.Fatalf("body = %+v", got)
	}
	if fake.gotPath != "foo/bar" {
		t.Fatalf("path = %q", fake.gotPath)
	}
}

func TestGet_NotFoundIsEmpty(t *testing.T) {
	fake := &fakeStore{
		getFn: func(ctx context.Context, path Path) (Slate, error) {
			return Slate{}, ErrNotFound
		},
	}
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/slate/never/written", nil)
	newRouter(&Handler{Store: fake}).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var got response
	decodeBody(t, rr.Body, &got)
	if got.Content != "" || got.Version != 0 {
		t.Fatalf("body = %+v, want empty slate", got)
	}
	if fake.writeCalls != 0 {
		t.Fatalf("write called %d times on a read", fake.writeCalls)
	}
}

func TestGet_LockedServesTakedownNotice(t *testing.T) {
	fake := &fakeStore{
		getFn: func(ctx context.Context, path Path) (Slate, error) {
			return Slate{Path: path, Content: "abusive content", Version: 9, Locked: true}, nil
		},
	}
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/slate/foo", nil)
	newRouter(&Handler{Store: fake}).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var got response
	decodeBody(t, rr.Body, &got)
	if got.Content != TakedownNotice {
		t.Fatalf("content = %q, want takedown notice", got.Content)
	}
}

func TestGet_InvalidPath(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/slate/foo.bar", nil)
	newRouter(&Handler{Store: &fakeStore{}}).ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestGet_StoreError(t *testing.T) {
	fake := &fakeStore{
		getFn: func(ctx context.Context, path Path) (Slate, error) {
			return Slate{}, errors.New("boom")
		},
	}
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/slate/foo", nil)
	newRouter(&Handler{Store: fake}).ServeHTTP(rr, req)
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

func postSlate(body string) *http.Request {
	req := httptest.NewRequest("POST", "/slate/foo", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func TestPost_OK(t *testing.T) {
	fake := &fakeStore{
		writeFn: func(ctx context.Context, path Path, content string, baseVersion int) (int, error) {
			return 5, nil
		},
	}
	rr := httptest.NewRecorder()
	req := postSlate(`{"content":"hi","base_version":4}`)
	newRouter(&Handler{Store: fake}).ServeHTTP(rr, req)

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

func TestPost_InvalidPath(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/slate/bad.path", strings.NewReader(`{}`))
	newRouter(&Handler{Store: &fakeStore{}}).ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rr.Code)
	}
}

func TestPost_BadJSON(t *testing.T) {
	rr := httptest.NewRecorder()
	req := postSlate(`{not json`)
	newRouter(&Handler{Store: &fakeStore{}}).ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rr.Code)
	}
}

func TestPost_BodyTooLarge(t *testing.T) {
	big := strings.Repeat("a", maxBodyBytes+10)
	rr := httptest.NewRecorder()
	req := postSlate(`{"content":"` + big + `"}`)
	newRouter(&Handler{Store: &fakeStore{}}).ServeHTTP(rr, req)
	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rr.Code)
	}
}

func TestPost_ContentTooLarge(t *testing.T) {
	content := strings.Repeat("a", MaxContentBytes+1)
	body, _ := json.Marshal(writeRequest{Content: content, BaseVersion: 0})
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/slate/foo", strings.NewReader(string(body)))
	newRouter(&Handler{Store: &fakeStore{}}).ServeHTTP(rr, req)
	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rr.Code)
	}
}

func TestPost_WriteErrors(t *testing.T) {
	cases := []struct {
		name       string
		writeErr   error
		getFn      func(ctx context.Context, path Path) (Slate, error)
		wantStatus int
	}{
		{"locked", ErrLocked, nil, http.StatusLocked},
		{"bad base", ErrBadBase, nil, http.StatusBadRequest},
		{
			name:     "conflict returns current",
			writeErr: ErrConflict,
			getFn: func(ctx context.Context, path Path) (Slate, error) {
				return Slate{Path: path, Content: "current", Version: 7}, nil
			},
			wantStatus: http.StatusConflict,
		},
		{
			name:     "conflict then get fails",
			writeErr: ErrConflict,
			getFn: func(ctx context.Context, path Path) (Slate, error) {
				return Slate{}, errors.New("boom")
			},
			wantStatus: http.StatusInternalServerError,
		},
		{"generic error", errors.New("boom"), nil, http.StatusInternalServerError},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeStore{
				writeFn: func(ctx context.Context, path Path, content string, baseVersion int) (int, error) {
					return 0, tc.writeErr
				},
				getFn: tc.getFn,
			}
			rr := httptest.NewRecorder()
			newRouter(&Handler{Store: fake}).ServeHTTP(rr, postSlate(`{"content":"x","base_version":0}`))
			if rr.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rr.Code, tc.wantStatus)
			}
			if tc.name == "conflict returns current" {
				var got response
				decodeBody(t, rr.Body, &got)
				if got.Content != "current" || got.Version != 7 {
					t.Fatalf("body = %+v", got)
				}
			}
		})
	}
}
