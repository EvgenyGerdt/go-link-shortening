package middleware

import (
	"compress/gzip"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type gzipResponseWriter struct {
	gin.ResponseWriter
	gz *gzip.Writer
}

func GzipMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.EqualFold(c.GetHeader("Content-Encoding"), "gzip") {
			reader, err := gzip.NewReader(c.Request.Body)
			if err != nil {
				c.AbortWithStatus(http.StatusBadRequest)
				return
			}

			defer reader.Close()

			c.Request.Body = reader
			c.Request.ContentLength = -1
			c.Request.Header.Del("Content-Encoding")
		}

		if !acceptsGzip(c.GetHeader("Accept-Encoding")) {
			c.Next()
			return
		}

		writer := &gzipResponseWriter{
			ResponseWriter: c.Writer,
		}

		c.Writer = writer

		c.Next()

		if writer.gz != nil {
			if err := writer.gz.Close(); err != nil {
			}
		}
	}
}

func (w *gzipResponseWriter) Write(data []byte) (int, error) {
	if w.gz == nil && shouldCompress(w.Header().Get("Content-Type")) {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Add("Vary", "Accept-Encoding")
		w.Header().Del("Content-Length")

		w.gz = gzip.NewWriter(w.ResponseWriter)
	}

	if w.gz != nil {
		return w.gz.Write(data)
	}

	return w.ResponseWriter.Write(data)
}

func (w *gzipResponseWriter) WriteString(data string) (int, error) {
	return w.Write([]byte(data))
}

func (w *gzipResponseWriter) Flush() {
	if w.gz != nil {
		_ = w.gz.Flush()
	}

	w.ResponseWriter.Flush()
}

func shouldCompress(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}

	return mediaType == "application/json" || mediaType == "text/html"
}

func acceptsGzip(header string) bool {
	for _, encoding := range strings.Split(header, ",") {
		parts := strings.Split(strings.TrimSpace(encoding), ";")
		name := strings.TrimSpace(parts[0])

		if !strings.EqualFold(name, "gzip") && name != "*" {
			continue
		}

		quality := 1.0

		for _, param := range parts[1:] {
			param = strings.TrimSpace(param)

			if strings.HasPrefix(strings.ToLower(param), "q=") {
				value, err := strconv.ParseFloat(strings.TrimSpace(param[2:]), 64)
				if err != nil || value <= 0 {
					quality = 0
				} else {
					quality = value
				}
			}
		}

		if quality > 0 {
			return true
		}
	}

	return false
}
