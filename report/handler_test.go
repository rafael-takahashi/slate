package report

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeStore struct {
	insertFn func(ctx context.Context, r Report) error
	got      Report
	calls    int
}

func (f *fakeStore) Insert(ctx context.Context, r Report) error {
	f.calls++
	f.got = r
	if f.insertFn != nil {
		return f.insertFn(ctx, r)
	}
	return nil
}

func postReport(body string) *http.Request {
	req := httptest.NewRequest("POST", "/report", strings.NewReader(body))
	req.RemoteAddr = "1.2.3.4:5678"
	req.Header.Set("Content-Type", "application/json")
	return req
}

func serve(h *Handler, req *http.Request) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	h.Post(rr, req)
	return rr
}

func TestPost_OK(t *testing.T) {
	fake := &fakeStore{}
	h := &Handler{Store: fake}
	body, _ := json.Marshal(request{Path: "/foo/bar/", Category: "spam", Context: "bad"})

	rr := serve(h, postReport(string(body)))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d", rr.Code)
	}
	if fake.calls != 1 {
		t.Fatalf("calls = %d", fake.calls)
	}
	if fake.got.Path != "foo/bar" {
		t.Fatalf("path = %q", fake.got.Path)
	}
	if fake.got.Category != "spam" || fake.got.Context != "bad" {
		t.Fatalf("got = %+v", fake.got)
	}
	if fake.got.ReporterIP != "1.2.3.4" {
		t.Fatalf("ip = %q", fake.got.ReporterIP)
	}
}

func TestPost_AllValidCategories(t *testing.T) {
	for _, cat := range []string{"spam", "illegal", "harassment", "csam", "malware", "other"} {
		t.Run(cat, func(t *testing.T) {
			fake := &fakeStore{}
			h := &Handler{Store: fake}
			body, _ := json.Marshal(request{Path: "x", Category: cat})
			rr := serve(h, postReport(string(body)))
			if rr.Code != http.StatusOK {
				t.Fatalf("status = %d for %s", rr.Code, cat)
			}
		})
	}
}

func TestPost_BadJSON(t *testing.T) {
	rr := serve(&Handler{Store: &fakeStore{}}, postReport(`{not`))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rr.Code)
	}
}

func TestPost_InvalidPath(t *testing.T) {
	body, _ := json.Marshal(request{Path: "bad path!", Category: "spam"})
	rr := serve(&Handler{Store: &fakeStore{}}, postReport(string(body)))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rr.Code)
	}
}

func TestPost_InvalidCategory(t *testing.T) {
	body, _ := json.Marshal(request{Path: "x", Category: "xyz"})
	rr := serve(&Handler{Store: &fakeStore{}}, postReport(string(body)))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rr.Code)
	}
}

func TestPost_ContextTooLong(t *testing.T) {
	body, _ := json.Marshal(request{
		Path:     "x",
		Category: "spam",
		Context:  strings.Repeat("a", MaxContextChars+1),
	})
	rr := serve(&Handler{Store: &fakeStore{}}, postReport(string(body)))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rr.Code)
	}
}

func TestPost_ContextLimitCountsRunes(t *testing.T) {
	// 500 multibyte characters exceed 500 bytes but not 500 runes; the UI
	// enforces a character limit, so the server must count the same way.
	body, _ := json.Marshal(request{
		Path:     "x",
		Category: "spam",
		Context:  strings.Repeat("é", MaxContextChars),
	})
	rr := serve(&Handler{Store: &fakeStore{}}, postReport(string(body)))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
}

func TestPost_BodyTooLarge(t *testing.T) {
	big := `{"context":"` + strings.Repeat("a", 9*1024) + `"}`
	rr := serve(&Handler{Store: &fakeStore{}}, postReport(big))
	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rr.Code)
	}
}

func TestPost_StoreError(t *testing.T) {
	fake := &fakeStore{
		insertFn: func(ctx context.Context, r Report) error {
			return errors.New("boom")
		},
	}
	body, _ := json.Marshal(request{Path: "x", Category: "spam"})
	rr := serve(&Handler{Store: fake}, postReport(string(body)))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rr.Code)
	}
}
