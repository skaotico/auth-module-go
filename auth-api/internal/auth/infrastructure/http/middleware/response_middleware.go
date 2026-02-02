package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type ApiResponseGeneric[T any] struct {
	Success   bool   `json:"success"`
	Data      T      `json:"data,omitempty"`
	Message   string `json:"message,omitempty"`
	Timestamp string `json:"timestamp"`
	Path      string `json:"path"`
	ErrorCode string `json:"error_code,omitempty"`
}

type captureResponseWriter struct {
	http.ResponseWriter
	status int
	buf    bytes.Buffer
	wrote  bool
}

func (c *captureResponseWriter) WriteHeader(status int) {
	c.status = status
	c.wrote = true
}

func (c *captureResponseWriter) Write(b []byte) (int, error) {
	return c.buf.Write(b)
}

func JSONResponseMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if strings.HasPrefix(r.URL.Path, "/swagger/") {
			next.ServeHTTP(w, r)
			return
		}

		crw := &captureResponseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(crw, r)

		if len(crw.buf.Bytes()) > 0 {
			var maybe map[string]interface{}
			if json.Unmarshal(crw.buf.Bytes(), &maybe) == nil {
				if _, ok := maybe["success"]; ok {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(crw.status)
					_, _ = w.Write(crw.buf.Bytes())
					return
				}
			}
		}

		path := r.URL.Path
		ts := time.Now().UTC().Format(time.RFC3339)

		if crw.status >= 400 {
			var message string
			var m map[string]interface{}
			if json.Unmarshal(crw.buf.Bytes(), &m) == nil {
				if e, ok := m["error"]; ok {
					if s, ok := e.(string); ok {
						message = s
					}
				}
			}
			if message == "" {
				message = strings.TrimSpace(crw.buf.String())
			}

			resp := ApiResponseGeneric[any]{
				Success:   false,
				Message:   message,
				Timestamp: ts,
				Path:      path,
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(crw.status)
			_ = json.NewEncoder(w).Encode(resp)
			return
		}

		var data any
		if len(crw.buf.Bytes()) > 0 {
			var tmp any
			if json.Unmarshal(crw.buf.Bytes(), &tmp) == nil {
				data = tmp
			} else {
				data = strings.TrimSpace(crw.buf.String())
			}
		}

		resp := ApiResponseGeneric[any]{
			Success:   true,
			Data:      data,
			Timestamp: ts,
			Path:      path,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(crw.status)
		_ = json.NewEncoder(w).Encode(resp)
	})
}
