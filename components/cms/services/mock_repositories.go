package services

import (
	"context"
	"fmt"
	"thmanyah/shared/domain"
	"thmanyah/shared/ports"
)

type MockContentReferenceRepository struct {
	refs map[string]*domain.ContentReference
}

func NewMockContentReferenceRepository() ports.ContentReferenceRepository {
	return &MockContentReferenceRepository{
		refs: make(map[string]*domain.ContentReference),
	}
}

func (m *MockContentReferenceRepository) Create(ctx context.Context, ref *domain.ContentReference) error {
	if ref.ID == "" {
		ref.ID = "mock-ref-" + ref.ExternalID
	}
	m.refs[ref.ID] = ref
	return nil
}

func (m *MockContentReferenceRepository) GetByID(ctx context.Context, id string) (*domain.ContentReference, error) {
	ref, exists := m.refs[id]
	if !exists {
		return nil, fmt.Errorf("content reference not found: %s", id)
	}
	return ref, nil
}

func (m *MockContentReferenceRepository) GetByExternalID(ctx context.Context, externalID, sourceType string) (*domain.ContentReference, error) {
	for _, ref := range m.refs {
		if ref.ExternalID == externalID && ref.SourceType == sourceType {
			return ref, nil
		}
	}
	return nil, fmt.Errorf("content reference not found: %s:%s", sourceType, externalID)
}

func (m *MockContentReferenceRepository) Update(ctx context.Context, ref *domain.ContentReference) error {
	if _, exists := m.refs[ref.ID]; !exists {
		return fmt.Errorf("content reference not found: %s", ref.ID)
	}
	m.refs[ref.ID] = ref
	return nil
}

func (m *MockContentReferenceRepository) Delete(ctx context.Context, id string) error {
	if _, exists := m.refs[id]; !exists {
		return fmt.Errorf("content reference not found: %s", id)
	}
	delete(m.refs, id)
	return nil
}

func (m *MockContentReferenceRepository) List(ctx context.Context, limit, offset int) ([]*domain.ContentReference, error) {
	var refs []*domain.ContentReference
	count := 0
	for _, ref := range m.refs {
		if count >= offset && len(refs) < limit {
			refs = append(refs, ref)
		}
		count++
	}
	return refs, nil
}

type MockCustomMetadataRepository struct {
	metadata map[string]*domain.CustomMetadata
}

func NewMockCustomMetadataRepository() ports.CustomMetadataRepository {
	return &MockCustomMetadataRepository{
		metadata: make(map[string]*domain.CustomMetadata),
	}
}

func (m *MockCustomMetadataRepository) Create(ctx context.Context, metadata *domain.CustomMetadata) error {
	if metadata.ID == "" {
		metadata.ID = "mock-metadata-" + metadata.ContentRefID
	}
	m.metadata[metadata.ContentRefID] = metadata
	return nil
}

func (m *MockCustomMetadataRepository) GetByContentRefID(ctx context.Context, contentRefID string) (*domain.CustomMetadata, error) {
	metadata, exists := m.metadata[contentRefID]
	if !exists {
		return nil, fmt.Errorf("custom metadata not found: %s", contentRefID)
	}
	return metadata, nil
}

func (m *MockCustomMetadataRepository) Update(ctx context.Context, metadata *domain.CustomMetadata) error {
	if _, exists := m.metadata[metadata.ContentRefID]; !exists {
		return fmt.Errorf("custom metadata not found: %s", metadata.ContentRefID)
	}
	m.metadata[metadata.ContentRefID] = metadata
	return nil
}

func (m *MockCustomMetadataRepository) Delete(ctx context.Context, id string) error {
	for contentRefID, metadata := range m.metadata {
		if metadata.ID == id {
			delete(m.metadata, contentRefID)
			return nil
		}
	}
	return fmt.Errorf("custom metadata not found: %s", id)
}

type MockBusinessLogicRepository struct {
	logic map[string]*domain.BusinessLogic
}

func NewMockBusinessLogicRepository() ports.BusinessLogicRepository {
	return &MockBusinessLogicRepository{
		logic: make(map[string]*domain.BusinessLogic),
	}
}

func (m *MockBusinessLogicRepository) Create(ctx context.Context, logic *domain.BusinessLogic) error {
	if logic.ID == "" {
		logic.ID = "mock-logic-" + logic.ContentRefID
	}
	m.logic[logic.ContentRefID] = logic
	return nil
}

func (m *MockBusinessLogicRepository) GetByContentRefID(ctx context.Context, contentRefID string) (*domain.BusinessLogic, error) {
	logic, exists := m.logic[contentRefID]
	if !exists {
		return nil, fmt.Errorf("business logic not found: %s", contentRefID)
	}
	return logic, nil
}

func (m *MockBusinessLogicRepository) Update(ctx context.Context, logic *domain.BusinessLogic) error {
	if _, exists := m.logic[logic.ContentRefID]; !exists {
		return fmt.Errorf("business logic not found: %s", logic.ContentRefID)
	}
	m.logic[logic.ContentRefID] = logic
	return nil
}

func (m *MockBusinessLogicRepository) Delete(ctx context.Context, id string) error {
	for contentRefID, logic := range m.logic {
		if logic.ID == id {
			delete(m.logic, contentRefID)
			return nil
		}
	}
	return fmt.Errorf("business logic not found: %s", id)
}

type MockUserInteractionRepository struct {
	interactions map[string][]*domain.UserInteraction
}

func NewMockUserInteractionRepository() ports.UserInteractionRepository {
	return &MockUserInteractionRepository{
		interactions: make(map[string][]*domain.UserInteraction),
	}
}

func (m *MockUserInteractionRepository) Create(ctx context.Context, interaction *domain.UserInteraction) error {
	if interaction.ID == "" {
		interaction.ID = "mock-interaction-" + interaction.ContentRefID + "-" + interaction.UserID
	}
	m.interactions[interaction.ContentRefID] = append(m.interactions[interaction.ContentRefID], interaction)
	return nil
}

func (m *MockUserInteractionRepository) GetByContentRefID(ctx context.Context, contentRefID string) ([]*domain.UserInteraction, error) {
	interactions, exists := m.interactions[contentRefID]
	if !exists {
		return []*domain.UserInteraction{}, nil
	}
	return interactions, nil
}

func (m *MockUserInteractionRepository) Update(ctx context.Context, interaction *domain.UserInteraction) error {
	interactions, exists := m.interactions[interaction.ContentRefID]
	if !exists {
		return fmt.Errorf("user interactions not found: %s", interaction.ContentRefID)
	}
	
	for i, existing := range interactions {
		if existing.ID == interaction.ID {
			interactions[i] = interaction
			return nil
		}
	}
	return fmt.Errorf("user interaction not found: %s", interaction.ID)
}

func (m *MockUserInteractionRepository) Delete(ctx context.Context, id string) error {
	for contentRefID, interactions := range m.interactions {
		for i, interaction := range interactions {
			if interaction.ID == id {
				m.interactions[contentRefID] = append(interactions[:i], interactions[i+1:]...)
				return nil
			}
		}
	}
	return fmt.Errorf("user interaction not found: %s", id)
}

type MockContentAggregateRepository struct {
	contentRefRepo    ports.ContentReferenceRepository
	customMetadataRepo ports.CustomMetadataRepository
	businessLogicRepo  ports.BusinessLogicRepository
	userInteractionRepo ports.UserInteractionRepository
}

func NewMockContentAggregateRepository(
	contentRefRepo ports.ContentReferenceRepository,
	customMetadataRepo ports.CustomMetadataRepository,
	businessLogicRepo ports.BusinessLogicRepository,
	userInteractionRepo ports.UserInteractionRepository,
) ports.ContentAggregateRepository {
	return &MockContentAggregateRepository{
		contentRefRepo:     contentRefRepo,
		customMetadataRepo: customMetadataRepo,
		businessLogicRepo:  businessLogicRepo,
		userInteractionRepo: userInteractionRepo,
	}
}

func (m *MockContentAggregateRepository) GetContentByID(ctx context.Context, id string) (*domain.Content, error) {
	ref, err := m.contentRefRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get content reference: %w", err)
	}

	content := domain.NewContent(ref)

	metadata, err := m.customMetadataRepo.GetByContentRefID(ctx, id)
	if err == nil {
		content.AddCustomMetadata(metadata)
	}

	logic, err := m.businessLogicRepo.GetByContentRefID(ctx, id)
	if err == nil {
		content.AddBusinessLogic(logic)
	}

	interactions, err := m.userInteractionRepo.GetByContentRefID(ctx, id)
	if err == nil {
		for _, interaction := range interactions {
			content.AddUserInteraction(interaction)
		}
	}

	return content, nil
}

func (m *MockContentAggregateRepository) GetContentByExternalID(ctx context.Context, externalID, sourceType string) (*domain.Content, error) {
	ref, err := m.contentRefRepo.GetByExternalID(ctx, externalID, sourceType)
	if err != nil {
		return nil, fmt.Errorf("failed to get content reference: %w", err)
	}

	content := domain.NewContent(ref)

	metadata, err := m.customMetadataRepo.GetByContentRefID(ctx, ref.ID)
	if err == nil {
		content.AddCustomMetadata(metadata)
	}

	logic, err := m.businessLogicRepo.GetByContentRefID(ctx, ref.ID)
	if err == nil {
		content.AddBusinessLogic(logic)
	}

	interactions, err := m.userInteractionRepo.GetByContentRefID(ctx, ref.ID)
	if err == nil {
		for _, interaction := range interactions {
			content.AddUserInteraction(interaction)
		}
	}

	return content, nil
}

func (m *MockContentAggregateRepository) ListContent(ctx context.Context, limit, offset int) ([]*domain.Content, error) {
	contentRefs, err := m.contentRefRepo.List(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list content references: %w", err)
	}

	var contents []*domain.Content
	for _, ref := range contentRefs {
		content, err := m.GetContentByID(ctx, ref.ID)
		if err != nil {
			continue
		}
		contents = append(contents, content)
	}

	return contents, nil
}
