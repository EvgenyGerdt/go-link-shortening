package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/EvgenyGerdt/go-link-shortening.git/internal/model"
	"github.com/gin-gonic/gin"
)

func (h *Handler) ShortenURLJSON(c *gin.Context) {
	var req model.ShortenRequest

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestBodySize)

	if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	link, err := validateURL(req.URL)

	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	id, err := h.service.ShortenURL(link)
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}

	var res model.ShortenResponse
	res.Result = fmt.Sprintf("%s/%s", h.baseURL, id)

	c.JSON(http.StatusCreated, res)
}
