package main

import (
	"context"
	"errors"
	"fmt"
	"korsa-erp/apps/api/internal/platform/config"
	"korsa-erp/apps/api/internal/platform/database"
	"korsa-erp/apps/api/internal/server"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	isOpenAPICmd := len(os.Args) > 1 && os.Args[1] == "openapi"
	if isOpenAPICmd {
		gin.SetMode(gin.ReleaseMode)
		_, api := server.NewRouter(cfg, nil)
		spec, err := api.OpenAPI().YAML()
		if err != nil {
			log.Fatalf("export openapi: %v", err)
		}
		fmt.Print(string(spec))
		return
	}

	db, err := database.InitDB(cfg)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	if sqlDB, err := db.DB(); err == nil {
		defer sqlDB.Close()
	}

	router, _ := server.NewRouter(cfg, db)

	srv := &http.Server{
		Addr:    ":" + cfg.App.Port,
		Handler: router,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("%s listening on %s (%s)", cfg.App.Name, srv.Addr, cfg.App.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown error: %v", err)
	}
}
