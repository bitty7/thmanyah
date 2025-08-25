package router

import (
	"github.com/gin-gonic/gin"
	"thmanyah/components/discovery/http/handlers"
)

type DiscoveryRouter struct {
	handlers *handlers.DiscoveryHandlers
}

func NewDiscoveryRouter(handlers *handlers.DiscoveryHandlers) *DiscoveryRouter {
	return &DiscoveryRouter{
		handlers: handlers,
	}
}

func (r *DiscoveryRouter) SetupRoutes(router *gin.Engine) {
	router.GET("/health", r.handlers.HealthCheck)

	v1 := router.Group("/api/v1")
	{
		discovery := v1.Group("/discovery")
		{
			discovery.GET("/search", r.handlers.SearchContent)
			
			content := discovery.Group("/content")
			{
				content.GET("/:id", r.handlers.GetContent)
				content.GET("/external/:source_type/:external_id", r.handlers.GetContentByExternalID)
			}
		}
	}
}
