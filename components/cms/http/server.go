package http

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"thmanyah/components/cms/http/handlers"
	"thmanyah/components/cms/http/router"
	"thmanyah/shared/config"
	"thmanyah/shared/ports"
)

type Server struct {
	config         *config.Config
	server         *http.Server
	ginEngine      *gin.Engine
	cmsHandlers    *handlers.CMSHandlers
	cmsRouter      *router.CMSRouter
}

func NewServer(cfg *config.Config, contentService ports.ContentService, importService ports.ImportService) *Server {
	if cfg.Server.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	ginEngine := gin.New()
	ginEngine.Use(gin.Logger())
	ginEngine.Use(gin.Recovery())

	cmsHandlers := handlers.NewCMSHandlers(contentService, importService)
	
	cmsRouter := router.NewCMSRouter(cmsHandlers)
	
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      ginEngine,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{
		config:      cfg,
		server:      server,
		ginEngine:   ginEngine,
		cmsHandlers: cmsHandlers,
		cmsRouter:   cmsRouter,
	}
}

func (s *Server) Start() error {
	s.setupRoutes()
	
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

func (s *Server) setupRoutes() {
	s.cmsRouter.SetupRoutes(s.ginEngine)
}
