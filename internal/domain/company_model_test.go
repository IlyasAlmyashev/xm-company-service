package domain

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestNewCompany(t *testing.T) {
	id := uuid.New()

	t.Run("Valid Company Creation", func(t *testing.T) {
		c, err := NewCompany(id, "Valid Corp", "Desc", 100, true, Corporations)

		assert.NoError(t, err)
		assert.NotNil(t, c)
		assert.Equal(t, "Valid Corp", c.Name())
		assert.Equal(t, 100, c.AmountOfEmployees())
	})

	t.Run("Invalid Name - Too Long", func(t *testing.T) {
		// 16 characters (limit is 15)
		c, err := NewCompany(id, "ThisNameIsTooLong", "Desc", 100, true, Corporations)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrDomainValidation)
		assert.Nil(t, c)
	})

	t.Run("Invalid Employees - Negative", func(t *testing.T) {
		c, err := NewCompany(id, "Valid Name", "Desc", -1, true, Corporations)

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrDomainValidation)
		assert.Nil(t, c)
	})

	t.Run("Invalid Type", func(t *testing.T) {
		c, err := NewCompany(id, "Valid Name", "Desc", 10, true, CompanyType("FakeType"))

		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrDomainValidation)
		assert.Nil(t, c)
	})
}

func TestCompanySetters(t *testing.T) {
	id := uuid.New()
	c, _ := NewCompany(id, "Initial", "Desc", 10, true, Corporations)

	t.Run("Update Name - Invalid", func(t *testing.T) {
		err := c.SetName("ThisNameIsOverFifteenChars")
		assert.Error(t, err)
		assert.Equal(t, "Initial", c.Name()) // Ensure the state didn't change
	})

	t.Run("Update Employees - Valid", func(t *testing.T) {
		err := c.SetAmountOfEmployees(500)
		assert.NoError(t, err)
		assert.Equal(t, 500, c.AmountOfEmployees())
	})
}
