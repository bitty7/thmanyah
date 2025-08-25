package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"thmanyah/shared/ports"
	"thmanyah/components/discovery/http/dto/request"
)

type DiscoveryHandlers struct {
	discoveryService ports.DiscoveryService
}

func NewDiscoveryHandlers(discoveryService ports.DiscoveryService) *DiscoveryHandlers {
	return &DiscoveryHandlers{
		discoveryService: discoveryService,
	}
}

func (h *DiscoveryHandlers) SearchContent(c *gin.Context) {
	var req request.SearchContentRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	results, err := h.discoveryService.SearchContent(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, results)
}

func (h *DiscoveryHandlers) GetContent(c *gin.Context) {
	var req request.GetContentRequest
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	content, err := h.discoveryService.GetContent(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, content)
}

func (h *DiscoveryHandlers) GetContentByExternalID(c *gin.Context) {
	var req request.GetContentByExternalIDRequest
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	content, err := h.discoveryService.GetContentByExternalID(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, content)
}

func (h *DiscoveryHandlers) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"service": "discovery",
		"timestamp": time.Now().UTC(),
	})
}
