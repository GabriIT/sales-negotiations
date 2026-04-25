package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) closeSession(c *gin.Context) {
	scorecard, err := s.engine.CloseSession(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, scorecard)
}

func (s *Server) getScorecard(c *gin.Context) {
	scorecard, err := s.repo.GetScorecard(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, scorecard)
}

func (s *Server) dashboardSummary(c *gin.Context) {
	summary, err := s.repo.DashboardSummary(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, summary)
}
