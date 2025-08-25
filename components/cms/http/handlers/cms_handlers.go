package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"thmanyah/components/cms/http/dto/request"
	"thmanyah/components/cms/http/dto/response"
	"thmanyah/shared/ports"
	"thmanyah/shared/domain"
)

type CMSHandlers struct {
	contentService ports.ContentService
	importService  ports.ImportService
}

func NewCMSHandlers(contentService ports.ContentService, importService ports.ImportService) *CMSHandlers {
	return &CMSHandlers{
		contentService: contentService,
		importService:  importService,
	}
}

func (h *CMSHandlers) CreateContent(c *gin.Context) {
	var req request.CreateContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.contentService.CreateContent(c.Request.Context(), req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusCreated)
}

func (h *CMSHandlers) GetContent(c *gin.Context) {
	id := c.Param("id")

	content, err := h.contentService.GetContent(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	response := h.convertToContentResponse(content)
	c.JSON(http.StatusOK, response)
}

func (h *CMSHandlers) DeleteContent(c *gin.Context) {
	id := c.Param("id")

	if err := h.contentService.DeleteContent(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *CMSHandlers) ListContent(c *gin.Context) {
	var req request.ListContentRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	contents, err := h.contentService.ListContent(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := h.convertToListContentResponse(contents, req)
	c.JSON(http.StatusOK, response)
}

func (h *CMSHandlers) SearchContent(c *gin.Context) {
	var req request.SearchContentRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	contents, err := h.contentService.SearchContent(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	listReq := request.ListContentRequest{
		PaginationRequest: req.PaginationRequest,
	}
	response := h.convertToListContentResponse(contents, listReq)
	c.JSON(http.StatusOK, response)
}

func (h *CMSHandlers) ImportFromYouTube(c *gin.Context) {
	result, err := h.importService.ImportFromYouTube(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *CMSHandlers) convertToContentResponse(content *domain.Content) *response.ContentResponse {
	contentResp := &response.ContentResponse{
		ID:          content.Reference.ID,
		ExternalID:  content.Reference.ExternalID,
		SourceType:  content.Reference.SourceType,
		URL:         content.Reference.URL,
		ImportDate:  content.Reference.ImportDate,
		LastUpdated: content.Reference.LastUpdated,
	}

	if content.CustomMetadata != nil {
		contentResp.CustomMetadata = &response.CustomMetadataResponse{
			ID:                content.CustomMetadata.ID,
			EditorTitle:       content.CustomMetadata.EditorTitle,
			EditorDescription: content.CustomMetadata.EditorDescription,
			EditorTags:        content.CustomMetadata.EditorTags,
			EditorCategory:    content.CustomMetadata.EditorCategory,
			LanguageOverride:  content.CustomMetadata.LanguageOverride,
			EditorThumbnail:   content.CustomMetadata.EditorThumbnail,
			CreatedAt:         content.CustomMetadata.CreatedAt,
			UpdatedAt:         content.CustomMetadata.UpdatedAt,
		}
	}

	if content.BusinessLogic != nil {
		contentResp.BusinessLogic = &response.BusinessLogicResponse{
			ID:            content.BusinessLogic.ID,
			Status:        content.BusinessLogic.Status,
			PublishDate:   content.BusinessLogic.PublishDate,
			FeaturedUntil: content.BusinessLogic.FeaturedUntil,
			AccessControl: content.BusinessLogic.AccessControl,
			PriorityScore: content.BusinessLogic.PriorityScore,
			ContentOwner:  content.BusinessLogic.ContentOwner,
			ApprovalStatus: content.BusinessLogic.ApprovalStatus,
			CreatedAt:     content.BusinessLogic.CreatedAt,
			UpdatedAt:     content.BusinessLogic.UpdatedAt,
		}
	}

	return contentResp
}

func (h *CMSHandlers) convertToListContentResponse(contents []*domain.Content, req request.ListContentRequest) *response.ListContentResponse {
	contentResponses := make([]response.ContentResponse, len(contents))
	for i, content := range contents {
		contentResponse := h.convertToContentResponse(content)
		contentResponses[i] = *contentResponse
	}

	listResponse := &response.ListContentResponse{
		Content: contentResponses,
	}
	listResponse.CalculateHasMore(len(contentResponses), req.Limit, req.Offset)

	return listResponse
}
