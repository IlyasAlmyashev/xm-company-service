package service

type CreateCompanyRequest struct {
	Name              string `json:"name" validate:"required,max=15"`
	Description       string `json:"description" validate:"omitempty,max=3000"`
	AmountOfEmployees int    `json:"amount_of_employees" validate:"required,min=0"`
	Registered        *bool  `json:"registered" validate:"required"` // Pointer to distinguish false from nil
	Type              string `json:"type" validate:"required,oneof=Corporations NonProfit Cooperative 'Sole Proprietorship'"`
}

// PatchCompanyRequest defines the input for partial updates.
// All fields are pointers to determine if they were provided in the JSON body.
type PatchCompanyRequest struct {
	Name              *string `json:"name" validate:"omitempty,max=15"`
	Description       *string `json:"description" validate:"omitempty,max=3000"`
	AmountOfEmployees *int    `json:"amount_of_employees" validate:"omitempty,min=0"`
	Registered        *bool   `json:"registered"`
	Type              *string `json:"type" validate:"omitempty,oneof=Corporations NonProfit Cooperative 'Sole Proprietorship'"`
}

type CompanyResponse struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Description       string `json:"description,omitempty"`
	AmountOfEmployees int    `json:"amount_of_employees"`
	Registered        bool   `json:"registered"`
	Type              string `json:"type"`
}

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}
