package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestHealthEndpoint(t *testing.T) {
	h := NewServer().Handler()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Status != "ok" {
		t.Fatalf("unexpected health response: %s", rec.Body.String())
	}

	recPost := httptest.NewRecorder()
	h.ServeHTTP(recPost, httptest.NewRequest(http.MethodPost, "/api/health", nil))
	if recPost.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for POST /api/health, got %d", recPost.Code)
	}
}

func TestAnalyzeMethods(t *testing.T) {
	h := NewServer().Handler()

	cases := []struct {
		name       string
		req        AnalyzeRequest
		wantStatus int
		wantAccept *bool
	}{
		{
			name: "ll1 accepted",
			req: AnalyzeRequest{
				Grammar: "E -> T E'\nE' -> + T E' | ε\nT -> id",
				Input:   "id + id",
				Method:  "ll1",
			},
			wantStatus: http.StatusOK,
			wantAccept: boolPtr(true),
		},
		{
			name: "operator accepted",
			req: AnalyzeRequest{
				Grammar: "E -> E + T | T\nT -> T * F | F\nF -> ( E ) | id",
				Input:   "id + id * id",
				Method:  "operator",
			},
			wantStatus: http.StatusOK,
			wantAccept: boolPtr(true),
		},
		{
			name: "lr0 accepted",
			req: AnalyzeRequest{
				Grammar: "S -> C C\nC -> c C | d",
				Input:   "c d d",
				Method:  "lr0",
			},
			wantStatus: http.StatusOK,
			wantAccept: boolPtr(true),
		},
		{
			name: "left-recursion",
			req: AnalyzeRequest{
				Grammar: "E -> E + T | T\nT -> id",
				Method:  "left-recursion",
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "factor",
			req: AnalyzeRequest{
				Grammar: "S -> a b | a c",
				Method:  "factor",
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "invalid method",
			req: AnalyzeRequest{
				Grammar: "S -> a",
				Method:  "slr1",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "invalid grammar",
			req: AnalyzeRequest{
				Grammar: "S ->",
				Method:  "ll1",
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			payload, err := json.Marshal(tc.req)
			if err != nil {
				t.Fatal(err)
			}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/analyze", bytes.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			h.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status=%d, want=%d, body=%s", rec.Code, tc.wantStatus, rec.Body.String())
			}
			var resp AnalyzeResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("invalid json response: %v", err)
			}
			if tc.wantAccept != nil {
				if resp.Trace == nil || resp.Trace.Accepted != *tc.wantAccept {
					t.Fatalf("unexpected trace: %+v", resp.Trace)
				}
				if *tc.wantAccept && resp.Trace.Status != "accepted" {
					t.Fatalf("expected trace status accepted, got %q", resp.Trace.Status)
				}
			}
		})
	}
}

func TestAnalyzeValidationErrors(t *testing.T) {
	h := NewServer().Handler()

	// GET not allowed
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/analyze", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}

	// Unknown JSON field
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/analyze", strings.NewReader(`{"grammar":"S -> a","method":"ll1","extra":1}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown field, got %d", rec.Code)
	}

	// Trailing JSON object
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/analyze", strings.NewReader(`{"grammar":"S -> a","method":"ll1"}{"x":1}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for multiple JSON objects, got %d", rec.Code)
	}

	// Input error returns 200 with inputError and no trace
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/analyze", strings.NewReader(`{"grammar":"S -> a","input":"unknown","method":"ll1"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with inputError, got %d", rec.Code)
	}
	var resp AnalyzeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.InputError == "" || resp.Trace != nil {
		t.Fatalf("expected inputError without trace, got %+v", resp)
	}

	// Invalid grammar returns errorCode and 1-based errorLine
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/analyze", strings.NewReader(`{"grammar":"S -> a\nA -> #","input":"a","method":"ll1"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid grammar, got %d", rec.Code)
	}
	var errResp AnalyzeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
		t.Fatal(err)
	}
	if errResp.ErrorCode != "invalid_grammar" || errResp.ErrorLine != 2 {
		t.Fatalf("expected errorCode=invalid_grammar errorLine=2, got %+v", errResp)
	}
}

func TestStaticServingPreservesAPIContract(t *testing.T) {
	mockFS := fstest.MapFS{
		"index.html":    &fstest.MapFile{Data: []byte("<!doctype html><div id=\"app\"></div>")},
		"assets/app.js": &fstest.MapFile{Data: []byte("console.log('ok')")},
	}
	h := NewServerWithStatic(mockFS).Handler()

	// 1. 根路径返回嵌入的 SPA index.html
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("expected 200 text/html for /, got %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}

	// 2. 静态资源正常返回并携带不可变缓存头
	recAsset := httptest.NewRecorder()
	h.ServeHTTP(recAsset, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
	if recAsset.Code != http.StatusOK || !strings.Contains(recAsset.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("expected 200 with immutable cache for asset, got %d %q", recAsset.Code, recAsset.Header().Get("Cache-Control"))
	}

	// 3. 未匹配 /api/* 路由必须返回 JSON 404，绝不回退 HTML
	recApi404 := httptest.NewRecorder()
	h.ServeHTTP(recApi404, httptest.NewRequest(http.MethodGet, "/api/unknown", nil))
	if recApi404.Code != http.StatusNotFound || !strings.Contains(recApi404.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("expected JSON 404 for /api/unknown, got %d %q %s", recApi404.Code, recApi404.Header().Get("Content-Type"), recApi404.Body.String())
	}

	// 4. 缺失的静态资源文件返回 404，不误返回 index.html
	recMissing := httptest.NewRecorder()
	h.ServeHTTP(recMissing, httptest.NewRequest(http.MethodGet, "/assets/missing.js", nil))
	if recMissing.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing asset, got %d", recMissing.Code)
	}

	// 5. /api/health 依然保持原行为
	recHealth := httptest.NewRecorder()
	h.ServeHTTP(recHealth, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if recHealth.Code != http.StatusOK {
		t.Fatalf("expected 200 for /api/health, got %d", recHealth.Code)
	}
}

func boolPtr(v bool) *bool { return &v }
