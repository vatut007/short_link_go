package middleware

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGzipMiddlewareResponse(t *testing.T) {
	type want struct {
		statusCode      int
		contentEncoding string
		body            string
	}
	tests := []struct {
		name               string
		acceptEncoding     string
		handlerContentType string
		handlerStatusCode  int
		handlerBody        string
		want               want
	}{
		{name: "client accepts gzip, JSON is compressed",
			acceptEncoding:     "gzip",
			handlerContentType: "application/json",
			handlerStatusCode:  http.StatusCreated,
			handlerBody:        `{"result":"http://example.com/abc"}`,
			want: want{
				statusCode:      http.StatusCreated,
				contentEncoding: "gzip",
				body:            `{"result":"http://example.com/abc"}`,
			},
		},
		{
			name:               "client does not accept gzip",
			acceptEncoding:     "",
			handlerContentType: "application/json",
			handlerStatusCode:  http.StatusCreated,
			handlerBody:        `{"result":"http://example.com/abc"}`,
			want: want{
				statusCode:      http.StatusCreated,
				contentEncoding: "",
				body:            `{"result":"http://example.com/abc"}`,
			},
		},
		{
			name:               "client accepts gzip, HTML is compressed",
			acceptEncoding:     "gzip",
			handlerContentType: "text/html; charset=utf-8",
			handlerStatusCode:  http.StatusOK,
			handlerBody:        `<html>ok</html>`,
			want: want{
				statusCode:      http.StatusOK,
				contentEncoding: "gzip",
				body:            `<html>ok</html>`,
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", test.handlerContentType)
				w.WriteHeader(test.handlerStatusCode)
				_, _ = w.Write([]byte(test.handlerBody))
			})
			h := GzipMiddleware(next)
			req := httptest.NewRequest(http.MethodPost, "/api/shorten", nil)
			if test.acceptEncoding != "" {
				req.Header.Set("Accept-Encoding", test.acceptEncoding)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			assert.Equal(t, test.want.statusCode, rec.Code)
			assert.Equal(t, test.want.contentEncoding, rec.Header().Get("Content-Encoding"))
			body := rec.Body.Bytes()
			if test.want.contentEncoding == "gzip" {
				zr, err := gzip.NewReader(bytes.NewReader(body))
				if err != nil {
					t.Fatalf("gzip.NewReader: %v", err)
				}
				defer zr.Close()
				body, err = io.ReadAll(zr)
				if err != nil {
					t.Fatalf("read gzip body: %v", err)
				}
				assert.Equal(t, test.want.body, string(body))
			}
		})
	}
}
