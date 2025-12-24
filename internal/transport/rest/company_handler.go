package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"xm-company-service/internal/auth"
	"xm-company-service/internal/domain"
	"xm-company-service/internal/repository"
	"xm-company-service/internal/service"

	"github.com/google/uuid"
)

type CompanyService interface {
	Create(ctx context.Context, req service.CreateCompanyRequest) (*domain.Company, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Company, error)
	Update(ctx context.Context, id uuid.UUID, req service.PatchCompanyRequest) (*domain.Company, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type CompanyHandler struct {
	service    CompanyService
	jwtManager *auth.JWTManager // Add manager to handler
}

func NewCompanyHandler(s CompanyService, jm *auth.JWTManager) *CompanyHandler {
	return &CompanyHandler{service: s, jwtManager: jm}
}

func (h *CompanyHandler) RegisterRoutes(mux *http.ServeMux) {
	authMW := AuthMiddleware(h.jwtManager)

	// Protected routes
	mux.Handle("POST /companies", authMW(http.HandlerFunc(h.CreateCompany)))
	mux.Handle("PATCH /companies/{id}", authMW(http.HandlerFunc(h.PatchCompany)))
	mux.Handle("DELETE /companies/{id}", authMW(http.HandlerFunc(h.DeleteCompany)))

	// Public routes
	mux.HandleFunc("GET /companies/{id}", h.GetCompany)
}

func (h *CompanyHandler) CreateCompany(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var req service.CreateCompanyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	company, err := h.service.Create(ctx, req)
	if err != nil {
		if errors.Is(err, domain.ErrDomainValidation) {
			h.respondWithError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, repository.ErrDuplicateName) {
			h.respondWithError(w, http.StatusConflict, "Company name already exists")
			return
		}
		h.respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondWithJSON(w, http.StatusCreated, toResponse(company))
}

func (h *CompanyHandler) GetCompany(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid UUID format")
		return
	}

	company, err := h.service.GetByID(ctx, id)
	if err != nil {
		h.respondWithError(w, http.StatusNotFound, "Company not found")
		return
	}

	h.respondWithJSON(w, http.StatusOK, toResponse(company))
}

func (h *CompanyHandler) PatchCompany(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid UUID format")
		return
	}

	var req service.PatchCompanyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	company, err := h.service.Update(ctx, id, req)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			h.respondWithError(w, http.StatusNotFound, "Company not found")
			return
		}
		if errors.Is(err, domain.ErrDomainValidation) {
			h.respondWithError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, repository.ErrDuplicateName) {
			h.respondWithError(w, http.StatusConflict, "New company name already exists")
			return
		}
		h.respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondWithJSON(w, http.StatusOK, toResponse(company))
}

func (h *CompanyHandler) DeleteCompany(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid UUID format")
		return
	}

	if err := h.service.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			h.respondWithError(w, http.StatusNotFound, "Company not found")
			return
		}
		h.respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Helpers

func (h *CompanyHandler) respondWithError(w http.ResponseWriter, code int, message string) {
	h.respondWithJSON(w, code, service.ErrorResponse{Code: code, Message: message})
}

func (h *CompanyHandler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload)
}

func toResponse(c *domain.Company) service.CompanyResponse {
	return service.CompanyResponse{
		ID:                c.ID().String(),
		Name:              c.Name(),
		Description:       c.Description(),
		AmountOfEmployees: c.AmountOfEmployees(),
		Registered:        c.Registered(),
		Type:              string(c.Type()),
	}
}
