package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"xm-company-service/internal/auth"
	"xm-company-service/internal/domain"
	"xm-company-service/internal/repository"
	"xm-company-service/internal/service"
	"xm-company-service/internal/transport/rest"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockCompanyService struct {
	mock.Mock
}

func (m *MockCompanyService) Create(ctx context.Context, req service.CreateCompanyRequest) (*domain.Company, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Company), args.Error(1)
}

func (m *MockCompanyService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Company, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Company), args.Error(1)
}

func (m *MockCompanyService) Update(ctx context.Context, id uuid.UUID, req service.PatchCompanyRequest) (*domain.Company, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Company), args.Error(1)
}

func (m *MockCompanyService) Delete(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}

func TestCompanyIntegration(t *testing.T) {
	// Setup
	testSecret := "test-secret-key"
	mockSvc := new(MockCompanyService)
	jwtManager := auth.NewJWTManager(testSecret)
	handler := rest.NewCompanyHandler(mockSvc, jwtManager)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	t.Run("Create Company - Success", func(t *testing.T) {
		// 1. Setup Expectations
		id := uuid.New()
		reqBody := service.CreateCompanyRequest{
			Name:              "Valid Corp",
			AmountOfEmployees: 50,
			Type:              "Corporations",
		}
		registered := true
		reqBody.Registered = &registered

		// Create the domain object that the service would return
		company, _ := domain.NewCompany(id, reqBody.Name, "", 50, true, domain.Corporations)
		mockSvc.On("Create", mock.Anything, reqBody).Return(company, nil)

		// 2. Prepare Request with JWT
		token, _ := jwtManager.Generate("test-user")
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/companies", bytes.NewBuffer(body))
		req.Header.Set("Authorization", "Bearer "+token)

		w := httptest.NewRecorder()

		// 3. Execute
		mux.ServeHTTP(w, req)

		// 4. Assert
		assert.Equal(t, http.StatusCreated, w.Code)

		var resp service.CompanyResponse
		json.NewDecoder(w.Body).Decode(&resp)
		assert.Equal(t, id.String(), resp.ID)
		assert.Equal(t, "Valid Corp", resp.Name)
		mockSvc.AssertExpectations(t)
	})

	t.Run("Create Company - Validation Error", func(t *testing.T) {
		reqBody := service.CreateCompanyRequest{
			Name: "InvalidNameTooLongForConstraint",
		}
		registered := false
		reqBody.Registered = &registered

		// The handler should return 400 when service returns ErrDomainValidation
		mockSvc.On("Create", mock.Anything, reqBody).Return(nil, domain.ErrDomainValidation)

		token, _ := jwtManager.Generate("test-user")
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/companies", bytes.NewBuffer(body))
		req.Header.Set("Authorization", "Bearer "+token)

		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("Create Company - Status Unauthorized", func(t *testing.T) {
		reqBody := service.CreateCompanyRequest{
			Name:              "Valid Name",
			AmountOfEmployees: 10,
			Type:              "Corporations",
		}
		registered := true
		reqBody.Registered = &registered

		// Mock the domain error that would be returned by the service
		mockSvc.On("Create", mock.Anything, reqBody).Return(nil, domain.ErrDomainValidation)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/companies", bytes.NewBuffer(body))

		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("Get Company - Not Found", func(t *testing.T) {
		id := uuid.New()
		mockSvc.On("GetByID", mock.Anything, id).Return(nil, repository.ErrNotFound)

		req := httptest.NewRequest(http.MethodGet, "/companies/"+id.String(), nil)
		w := httptest.NewRecorder()

		mux.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)

		var errResp service.ErrorResponse
		json.NewDecoder(w.Body).Decode(&errResp)
		assert.Contains(t, errResp.Message, "not found")
	})
}
