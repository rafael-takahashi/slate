package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rafael-takahashi/slate/backend/internal/storage"
)

type fakeReportStore struct {
	insertFn func(ctx context.Context, r storage.Report) error
	got      storage.Report
	calls    int
}

func (f *fakeReportStore) Insert(ctx context.Context, r storage.Report) error {
	f.calls++
	f.got = r
	if f.insertFn != nil {
		return f.insertFn(ctx, r)
	}
	return nil
}

func postReport(body string) *http.Request {
	req := httptest.NewRequest("POST", "/report", strings.NewReader(body))
	req.RemoteAddr = "1.2.3.4:9999"
	req.Header.Set("Content-Type", "application/json")
	return req
}

func serveReport(h *ReportHandler, req *http.Request) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	h.Post(rr, req)
	return rr
}

func TestReport_OK(t *testing.T) {
	fake := &fakeReportStore{}
	h := &ReportHandler{Reports: fake}
	body, _ := json.Marshal(reportRequest{Path: "/foo/bar/", Category: "spam", Context: "bad"})

	rr := serveReport(h, postReport(string(body)))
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

func TestReport_AllValidCategories(t *testing.T) {
	for _, cat := range []string{"spam", "illegal", "harassment", "csam", "malware", "other"} {
		t.Run(cat, func(t *testing.T) {
			fake := &fakeReportStore{}
			h := &ReportHandler{Reports: fake}
			body, _ := json.Marshal(reportRequest{Path: "x", Category: cat})
			rr := serveReport(h, postReport(string(body)))
			if rr.Code != http.StatusOK {
				t.Fatalf("status = %d for %s", rr.Code, cat)
			}
		})
	}
}

func TestReport_BadJSON(t *testing.T) {
	rr := serveReport(&ReportHandler{Reports: &fakeReportStore{}}, postReport(`{not`))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rr.Code)
	}
}

func TestReport_InvalidPath(t *testing.T) {
	body, _ := json.Marshal(reportRequest{Path: "bad path!", Category: "spam"})
	rr := serveReport(&ReportHandler{Reports: &fakeReportStore{}}, postReport(string(body)))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rr.Code)
	}
}

func TestReport_InvalidCategory(t *testing.T) {
	body, _ := json.Marshal(reportRequest{Path: "x", Category: "xyz"})
	rr := serveReport(&ReportHandler{Reports: &fakeReportStore{}}, postReport(string(body)))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rr.Code)
	}
}

func TestReport_ContextTooLong(t *testing.T) {
	body, _ := json.Marshal(reportRequest{
		Path:     "x",
		Category: "spam",
		Context:  strings.Repeat("a", maxReportContextChars+1),
	})
	rr := serveReport(&ReportHandler{Reports: &fakeReportStore{}}, postReport(string(body)))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rr.Code)
	}
}

func TestReport_BodyTooLarge(t *testing.T) {
	big := `{"context":"` + strings.Repeat("a", 9*1024) + `"}`
	rr := serveReport(&ReportHandler{Reports: &fakeReportStore{}}, postReport(big))
	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rr.Code)
	}
}

func TestReport_StoreError(t *testing.T) {
	fake := &fakeReportStore{
		insertFn: func(ctx context.Context, r storage.Report) error {
			return errors.New("boom")
		},
	}
	body, _ := json.Marshal(reportRequest{Path: "x", Category: "spam"})
	rr := serveReport(&ReportHandler{Reports: fake}, postReport(string(body)))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rr.Code)
	}
}
