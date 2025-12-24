package domain

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

type CompanyType string

const (
	Corporations       CompanyType = "Corporations"
	NonProfit          CompanyType = "NonProfit"
	Cooperative        CompanyType = "Cooperative"
	SoleProprietorship CompanyType = "Sole Proprietorship"
)

// ErrDomainValidation is a sentinel error to identify business rule violations.
var ErrDomainValidation = errors.New("domain validation failed")

type Company struct {
	id                uuid.UUID
	name              string
	description       string
	amountOfEmployees int
	registered        bool
	companyType       CompanyType
}

func NewCompany(id uuid.UUID, name, description string, employees int, registered bool, cType CompanyType) (*Company, error) {
	c := &Company{}

	if err := c.SetID(id); err != nil {
		return nil, err
	}
	if err := c.SetName(name); err != nil {
		return nil, err
	}
	if err := c.SetDescription(description); err != nil {
		return nil, err
	}
	if err := c.SetAmountOfEmployees(employees); err != nil {
		return nil, err
	}
	if err := c.SetRegistered(registered); err != nil {
		return nil, err
	}
	if err := c.SetType(cType); err != nil {
		return nil, err
	}

	return c, nil
}

// --- Getters ---

func (c *Company) ID() uuid.UUID          { return c.id }
func (c *Company) Name() string           { return c.name }
func (c *Company) Description() string    { return c.description }
func (c *Company) AmountOfEmployees() int { return c.amountOfEmployees }
func (c *Company) Registered() bool       { return c.registered }
func (c *Company) Type() CompanyType      { return c.companyType }

// --- Setters (with validation logic) ---

func (c *Company) SetID(id uuid.UUID) error {
	if id.String() == "" {
		return fmt.Errorf("id is required")
	}
	c.id = id
	return nil
}

func (c *Company) SetName(name string) error {
	if name == "" || len(name) > 15 {
		return fmt.Errorf("%w: name is required and must be between 1 and 15 characters", ErrDomainValidation)
	}
	c.name = name
	return nil
}

func (c *Company) SetDescription(desc string) error {
	if len(desc) > 3000 {
		return fmt.Errorf("%w: description cannot exceed 3000 characters", ErrDomainValidation)
	}
	c.description = desc
	return nil
}

func (c *Company) SetAmountOfEmployees(count int) error {
	if count < 0 {
		return fmt.Errorf("%w: amount of employees cannot be negative", ErrDomainValidation)
	}
	c.amountOfEmployees = count
	return nil
}

func (c *Company) SetRegistered(registered bool) error {
	c.registered = registered
	return nil
}

func (c *Company) SetType(cType CompanyType) error {
	switch cType {
	case Corporations, NonProfit, Cooperative, SoleProprietorship:
		c.companyType = cType
		return nil
	default:
		return fmt.Errorf("%w: invalid company type %s", ErrDomainValidation, cType)
	}
}
