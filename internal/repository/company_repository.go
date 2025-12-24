package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"xm-company-service/internal/domain"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, c *domain.Company) error {
	query := `
		INSERT INTO companies (id, name, description, amount_of_employees, registered, type, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())`

	_, err := r.db.ExecContext(ctx, query,
		c.ID(),
		c.Name(),
		c.Description(),
		c.AmountOfEmployees(),
		c.Registered(),
		c.Type(),
	)

	return r.handleError(err)
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Company, error) {
	query := `SELECT id, name, description, amount_of_employees, registered, type FROM companies WHERE id = $1`

	var (
		name, desc, cType string
		employees         int
		registered        bool
		resID             uuid.UUID
	)

	err := r.db.QueryRowContext(ctx, query, id).Scan(&resID, &name, &desc, &employees, &registered, &cType)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("query failed: %w", err)
	}

	return domain.NewCompany(resID, name, desc, employees, registered, domain.CompanyType(cType))
}

func (r *PostgresRepository) Update(ctx context.Context, c *domain.Company) error {
	query := `
		UPDATE companies 
		SET name = $2, description = $3, amount_of_employees = $4, registered = $5, type = $6, updated_at = NOW()
		WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query,
		c.ID(),
		c.Name(),
		c.Description(),
		c.AmountOfEmployees(),
		c.Registered(),
		c.Type(),
	)
	if err != nil {
		return r.handleError(err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *PostgresRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM companies WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete failed: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

// handleError maps PostgreSQL specific errors to domain repository errors.
func (r *PostgresRepository) handleError(err error) error {
	if err == nil {
		return nil
	}

	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case "23505": // unique_violation
			return ErrDuplicateName
		}
	}

	return fmt.Errorf("database operation failed: %w", err)
}
