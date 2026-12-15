package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/EvgenyGerdt/go-link-shortening.git/internal/model"
	"github.com/gin-gonic/gin"
)

func (h *Handler) ShortenURLJSON(c *gin.Context) {
	var req model.ShortenRequest

	if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	link, err := url.Parse(req.URL)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	if link.Scheme != "http" && link.Scheme != "https" {
		c.Status(http.StatusBadRequest)
		return
	}

	if link.Hostname() == "" {
		c.Status(http.StatusBadRequest)
		return
	}

	id, err := h.service.ShortenURL(link.String())
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	var res model.ShortenResponse
	res.Result = fmt.Sprintf("%s/%s", h.baseURL, id)

	c.Header("Content-Type", "application/json; charset=utf-8")
	c.JSON(http.StatusCreated, res)
}
