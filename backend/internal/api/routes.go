package api

import (
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"price-negotiation-app/backend/internal/config"
	"price-negotiation-app/backend/internal/game"
	"price-negotiation-app/backend/internal/repository"
)

type Server struct {
	engine *game.Engine
	repo   *repository.GameRepository
}

func NewRouter(cfg config.Config, engine *game.Engine, repo *repository.GameRepository) *gin.Engine {
	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins(cfg.CORSAllowedOrigin),
		AllowMethods:     []string{"GET", "POST", "PUT", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		AllowCredentials: true,
	}))
	server := &Server{engine: engine, repo: repo}
	api := router.Group("/api")
	api.GET("/health", server.health)
	api.GET("/scenarios", server.listScenarios)
	api.GET("/scenarios/:id", server.getScenario)
	api.POST("/sessions", server.createSession)
	api.GET("/sessions/:id", server.getSession)
	api.POST("/sessions/:id/preparation", server.submitPreparation)
	api.POST("/sessions/:id/turns", server.submitTurn)
	api.POST("/sessions/:id/close", server.closeSession)
	api.GET("/sessions/:id/scorecard", server.getScorecard)
	api.GET("/dashboard/summary", server.dashboardSummary)
	return router
}

func allowedOrigins(value string) []string {
	origins := []string{}
	for _, item := range strings.Split(value, ",") {
		origin := strings.TrimSpace(item)
		if origin != "" {
			origins = append(origins, origin)
		}
	}
	if len(origins) == 1 && origins[0] == "http://localhost:5173" {
		origins = append(origins, "http://localhost:5174")
	}
	return origins
}
