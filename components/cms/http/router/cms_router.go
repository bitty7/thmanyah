package router

import (
	"github.com/gin-gonic/gin"
	"thmanyah/components/cms/http/handlers"
)

type CMSRouter struct {
	handlers *handlers.CMSHandlers
}

func NewCMSRouter(handlers *handlers.CMSHandlers) *CMSRouter {
	return &CMSRouter{
		handlers: handlers,
	}
}

func (r *CMSRouter) SetupRoutes(router *gin.Engine) {
	v1 := router.Group("/api/v1")
	{
		cms := v1.Group("/cms")
		{
			contentGroup := cms.Group("/content")
			{
				contentGroup.POST("", r.handlers.CreateContent)
				contentGroup.GET("/search", r.handlers.SearchContent)
				contentGroup.GET("/:id", r.handlers.GetContent)
				contentGroup.DELETE("/:id", r.handlers.DeleteContent)
				contentGroup.GET("", r.handlers.ListContent)
			}

			importGroup := cms.Group("/import")
			{
				importGroup.POST("/youtube", r.handlers.ImportFromYouTube)
			}
		}
	}
}
