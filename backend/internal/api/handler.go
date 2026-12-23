package api

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/Dailen233/compiler-analysis-tool/backend/internal/analysis"
	"github.com/Dailen233/compiler-analysis-tool/backend/internal/grammar"
)

const maxRequestBodyBytes = 1 << 20

// AnalyzeRequest 表示 /api/analyze 的 JSON 请求体。
type AnalyzeRequest struct {
	Grammar string `json:"grammar"`
	Input   string `json:"input"`
	Method  string `json:"method"`
}

// AnalyzeResponse 表示 /api/analyze 的 JSON 响应体。
type AnalyzeResponse struct {
	Grammar    *grammar.Grammar `json:"grammar,omitempty"`
	Result     any              `json:"result,omitempty"`
	Trace      *grammar.Trace   `json:"trace,omitempty"`
	InputError string           `json:"inputError,omitempty"`
	Error      string           `json:"error,omitempty"`
	ErrorCode  string           `json:"errorCode,omitempty"`
	ErrorLine  int              `json:"errorLine,omitempty"`
}

// HealthResponse 表示 /api/health 的响应体。
type HealthResponse struct {
	Status string `json:"status"`
}

// Server 封装后端 HTTP 路由与配置。
type Server struct {
	limits   grammar.Limits
	staticFS fs.FS
}

// NewServer 创建带有默认规模限制的 API 处理器（仅暴露 /api 接口）。
func NewServer() *Server {
	return &Server{limits: grammar.DefaultLimits()}
}

// NewServerWithStatic 创建同时提供 /api 接口与同源静态前端资源的处理器。
func NewServerWithStatic(staticFS fs.FS) *Server {
	return &Server{
		limits:   grammar.DefaultLimits(),
		staticFS: staticFS,
	}
}

// Handler 返回注册好全部路由的 http.Handler。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/analyze", s.handleAnalyze)
	// 未匹配的 /api/* 路由一律返回 JSON 404，绝不回退到静态页面
	mux.HandleFunc("/api/", s.handleAPINotFound)
	if s.staticFS != nil {
		mux.Handle("/", s.staticHandler())
	}
	return mux
}

func (s *Server) handleAPINotFound(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotFound, AnalyzeResponse{
		Error:     "API 路径不存在",
		ErrorCode: "not_found",
	})
}

func (s *Server) staticHandler() http.Handler {
	fileServer := http.FileServer(http.FS(s.staticFS))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			writeJSON(w, http.StatusMethodNotAllowed, AnalyzeResponse{
				Error:     "GET or HEAD required",
				ErrorCode: "method_not_allowed",
			})
			return
		}
		clean := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if clean == "" {
			clean = "index.html"
		}
		// 检查目标静态文件是否存在且非目录；仅对前端页面路由回退 index.html
		if info, err := fs.Stat(s.staticFS, clean); err == nil && !info.IsDir() {
			if strings.HasPrefix(clean, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			fileServer.ServeHTTP(w, r)
			return
		}
		// 对明显缺失的静态资源扩展名直接返回 404，避免误返回 HTML
		if strings.Contains(path.Base(clean), ".") && clean != "index.html" {
			http.NotFound(w, r)
			return
		}
		indexBytes, err := fs.ReadFile(s.staticFS, "index.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			_, _ = w.Write(indexBytes)
		}
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, AnalyzeResponse{
			Error:     "GET required",
			ErrorCode: "method_not_allowed",
		})
		return
	}
	writeJSON(w, http.StatusOK, HealthResponse{Status: "ok"})
}

func decodeRequest(w http.ResponseWriter, r *http.Request) (AnalyzeRequest, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req AnalyzeRequest
	if err := dec.Decode(&req); err != nil {
		return AnalyzeRequest{}, err
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return AnalyzeRequest{}, errors.New("请求必须只包含一个 JSON 对象")
	}
	return req, nil
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, AnalyzeResponse{
			Error:     "POST required",
			ErrorCode: "method_not_allowed",
		})
		return
	}

	req, err := decodeRequest(w, r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, AnalyzeResponse{
			Error:     err.Error(),
			ErrorCode: "invalid_json",
		})
		return
	}

	method := strings.TrimSpace(req.Method)
	switch method {
	case "ll1", "operator", "lr0", "factor", "left-recursion":
	default:
		writeJSON(w, http.StatusBadRequest, AnalyzeResponse{
			Error:     "method 必须为 ll1、operator、lr0、factor 或 left-recursion",
			ErrorCode: "invalid_method",
		})
		return
	}

	g, err := grammar.Parse(req.Grammar)
	if err != nil {
		resp := AnalyzeResponse{
			Error:     err.Error(),
			ErrorCode: "invalid_grammar",
		}
		var parseErr *grammar.ParseError
		if errors.As(err, &parseErr) {
			resp.ErrorLine = parseErr.Line
		}
		writeJSON(w, http.StatusBadRequest, resp)
		return
	}
	if err := g.ValidateLimits(s.limits); err != nil {
		writeJSON(w, http.StatusBadRequest, AnalyzeResponse{
			Error:     err.Error(),
			ErrorCode: "grammar_limit_exceeded",
		})
		return
	}

	resp := AnalyzeResponse{Grammar: &g}
	switch method {
	case "factor":
		resp.Result = analysis.Factor(g)
		writeJSON(w, http.StatusOK, resp)
		return
	case "left-recursion":
		resp.Result = analysis.EliminateLeftRecursion(g)
		writeJSON(w, http.StatusOK, resp)
		return
	}

	toks, err := g.Tokens(req.Input)
	if err != nil {
		resp.InputError = err.Error()
	} else if len(toks) > s.limits.MaxInputTokens {
		resp.InputError = "输入 token 超过 1000 上限"
	}

	switch method {
	case "ll1":
		result := analysis.LL1(g)
		resp.Result = result
		if resp.InputError == "" {
			tr := analysis.ParseLL1(g, result, toks)
			resp.Trace = &tr
		}
	case "operator":
		result := analysis.Operator(g)
		resp.Result = result
		if resp.InputError == "" {
			tr := analysis.ParseOperator(g, result, toks)
			resp.Trace = &tr
		}
	case "lr0":
		result := analysis.LR0(g)
		resp.Result = result
		if resp.InputError == "" {
			tr := analysis.ParseLR0(result, toks)
			resp.Trace = &tr
		}
	}

	writeJSON(w, http.StatusOK, resp)
}
