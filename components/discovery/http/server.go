package http

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"thmanyah/infrastructure/adapters/cache"
	"thmanyah/infrastructure/adapters/cms"
	"thmanyah/shared/ports"
	"thmanyah/components/discovery/http/handlers"
	"thmanyah/components/discovery/http/router"
	"thmanyah/components/discovery/services"
	"thmanyah/shared/config"
)

type Server struct {
	config           *config.Config
	discoveryService ports.DiscoveryService
	cacheStore       ports.CacheStore
	cmsClient        ports.CMSClient
	router           *router.DiscoveryRouter
	httpServer       *http.Server
}

func NewServer(cfg *config.Config) (*Server, error) {
	cacheStore, err := cache.NewRedisAdapter(
		cfg.GetRedisAddr(),
		cfg.Redis.Password,
		cfg.Redis.DB,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Redis: %w", err)
	}

	cmsClient := cms.NewHTTPClient(cfg.Server.BaseURL)

	discoveryService := services.NewDiscoveryService(cmsClient, cacheStore)

	discoveryHandlers := handlers.NewDiscoveryHandlers(discoveryService)

	discoveryRouter := router.NewDiscoveryRouter(discoveryHandlers)

	return &Server{
		config:           cfg,
		discoveryService: discoveryService,
		cacheStore:       cacheStore,
		cmsClient:        cmsClient,
		router:           discoveryRouter,
	}, nil
}

func (s *Server) Start() error {
	if s.config.Server.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())

	s.router.SetupRoutes(engine)

	s.httpServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", s.config.Server.Port),
		Handler:      engine,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	if err := s.cacheStore.Close(); err != nil {
	}

	if s.httpServer != nil {
		if err := s.httpServer.Shutdown(ctx); err != nil {
			return fmt.Errorf("failed to shutdown HTTP server: %w", err)
		}
	}

	return nil
}
