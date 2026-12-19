package handler

import (
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ShortenURL(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestBodySize)

	linkStr, err := io.ReadAll(c.Request.Body)

	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	link, err := validateURL(string(linkStr))

	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	id, err := h.service.ShortenURL(link)
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}

	shortURL := fmt.Sprintf("%s/%s", h.baseURL, id)
	c.Header("Content-Type", "text/plain")
	c.String(http.StatusCreated, shortURL)
}
