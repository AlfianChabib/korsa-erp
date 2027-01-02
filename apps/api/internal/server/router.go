package server

import (
	"context"
	"korsa-erp/apps/api/internal/modules/auth"
	"korsa-erp/apps/api/internal/platform/config"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HealthOutput struct {
	Body struct {
		Status  string `json:"status" example:"ok" doc:"Service health status"`
		Service string `json:"service" example:"korsa-erp" doc:"Service name"`
		Env     string `json:"env" example:"development" doc:"Runtime environment"`
	}
}

func NewRouter(cfg *config.Config, db *gorm.DB) (*gin.Engine, huma.API) {
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	humaCfg := huma.DefaultConfig(cfg.App.Name, "0.1.0")
	humaCfg.Servers = []*huma.Server{
		{URL: cfg.App.BaseUrl},
	}

	app := humagin.New(router, humaCfg)
	api := huma.NewGroup(app, "/api/v1")

	huma.Register(app, huma.Operation{
		OperationID: "healthCheck",
		Method:      http.MethodGet,
		Path:        "/healthz",
		Summary:     "Health check",
		Tags:        []string{"System"},
	}, func(_ context.Context, _ *struct{}) (*HealthOutput, error) {
		resp := &HealthOutput{}
		resp.Body.Status = "ok"
		resp.Body.Service = cfg.App.Name
		resp.Body.Env = cfg.App.Env
		return resp, nil
	})

	authService := auth.NewAuthService()
	authHandler := auth.NewAuthHandler(authService)
	authHandler.RegisterRoutes(api)

	return router, app
}
