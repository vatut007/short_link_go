package middleware

import (
	"net/http"
	"strings"

	"github.com/vatut007/short_link_go/internal/compress/gzip"
)

func GzipMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ow := w
		accept_encoding := r.Header.Get("Accept-Encoding")
		isSupportGzip := strings.Contains(accept_encoding, "gzip")
		if isSupportGzip {
			cw := gzip.NewCompressWriter(w)
			ow = cw
			defer cw.Close()
		}
		contentEncoding := r.Header.Get("Content-Encoding")
		ifSendsGzip := strings.Contains(contentEncoding, "gzip")
		if ifSendsGzip {
			cr, err := gzip.NewCompressReader(r.Body)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			r.Body = cr
			defer cr.Close()
		}
		next.ServeHTTP(ow, r)
	})
}
