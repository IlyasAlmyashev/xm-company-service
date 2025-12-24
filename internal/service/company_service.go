package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"xm-company-service/internal/domain"
)

type CompanyRepository interface {
	Create(ctx context.Context, company *domain.Company) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Company, error)
	Update(ctx context.Context, company *domain.Company) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type EventProducer interface {
	PublishCompanyCreated(ctx context.Context, company *domain.Company) error
	PublishCompanyUpdated(ctx context.Context, company *domain.Company) error
	PublishCompanyDeleted(ctx context.Context, id uuid.UUID) error
	Close() error
}

type CompanyService struct {
	repo     CompanyRepository
	producer EventProducer
}

func NewCompanyService(repo CompanyRepository, producer EventProducer) *CompanyService {
	return &CompanyService{
		repo:     repo,
		producer: producer,
	}
}

func (s *CompanyService) Create(ctx context.Context, req CreateCompanyRequest) (*domain.Company, error) {
	// 1. Map DTO to Domain Entity (This triggers domain validation logic)
	newID := uuid.New()
	company, err := domain.NewCompany(
		newID,
		req.Name,
		req.Description,
		req.AmountOfEmployees,
		*req.Registered,
		domain.CompanyType(req.Type),
	)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	// 2. Persist to Repository
	if err := s.repo.Create(ctx, company); err != nil {
		return nil, fmt.Errorf("failed to save company: %w", err)
	}

	// 3. Emit Kafka Event
	if err := s.producer.PublishCompanyCreated(ctx, company); err != nil {
		// We log the error but might not want to fail the whole request
		// depending on consistency requirements (an Outbox pattern is better for production)
		fmt.Printf("failed to publish event: %v\n", err)
	}

	return company, nil
}

func (s *CompanyService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Company, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *CompanyService) Update(ctx context.Context, id uuid.UUID, req PatchCompanyRequest) (*domain.Company, error) {
	// 1. Fetch existing entity
	company, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 2. Apply partial updates via Domain Setters (enforcing business rules)
	if req.Name != nil {
		if err := company.SetName(*req.Name); err != nil {
			return nil, err
		}
	}
	if req.Description != nil {
		if err := company.SetDescription(*req.Description); err != nil {
			return nil, err
		}
	}
	if req.AmountOfEmployees != nil {
		if err := company.SetAmountOfEmployees(*req.AmountOfEmployees); err != nil {
			return nil, err
		}
	}
	if req.Registered != nil {
		if err := company.SetRegistered(*req.Registered); err != nil {
			return nil, err
		}
	}
	if req.Type != nil {
		if err := company.SetType(domain.CompanyType(*req.Type)); err != nil {
			return nil, err
		}
	}

	// 3. Persist changes
	if err := s.repo.Update(ctx, company); err != nil {
		return nil, err
	}

	// 4. Emit Kafka Event
	_ = s.producer.PublishCompanyUpdated(ctx, company)

	return company, nil
}

func (s *CompanyService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	_ = s.producer.PublishCompanyDeleted(ctx, id)
	return nil
}
