package api

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/tradermemos/api/internal/crowd"
)

func (s *Server) crowdRoutes(g *echo.Group) {
	g.GET("/crowd", s.handleGetCrowd)
}

type crowdDTO struct {
	// Configured is false without an AssetFeed key; the web app then shows nothing.
	Configured bool        `json:"configured"`
	Days       []crowd.Day `json:"days"`
	Message    string      `json:"message"`
}

func (s *Server) handleGetCrowd(c *echo.Context) error {
	symbol := strings.TrimSpace(c.QueryParam("symbol"))
	if symbol == "" || len(symbol) > 32 {
		return Fail(http.StatusBadRequest, "bad_request", "symbol is required", nil)
	}
	if s.deps.Crowd == nil {
		return c.JSON(http.StatusOK, crowdDTO{Days: []crowd.Day{}})
	}
	result := s.deps.Crowd.Lookup(c.Request().Context(), symbol, strings.TrimSpace(c.QueryParam("instrument_type")))
	if result.Days == nil {
		result.Days = []crowd.Day{}
	}
	return c.JSON(http.StatusOK, crowdDTO{Configured: true, Days: result.Days, Message: result.Message})
}
