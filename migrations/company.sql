CREATE TYPE company_type AS ENUM (
    'Corporations', 
    'NonProfit', 
    'Cooperative', 
    'Sole Proprietorship'
);

CREATE TABLE IF NOT EXISTS companies (
    id UUID PRIMARY KEY,
    name VARCHAR(15) NOT NULL,
    description VARCHAR(3000),
    amount_of_employees INTEGER NOT NULL CHECK (amount_of_employees >= 0),
    registered BOOLEAN NOT NULL,
    type company_type NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Ensure names are unique across the table
    CONSTRAINT uk_company_name UNIQUE (name)
);

-- Add an index on name for faster lookups if needed (redundant due to UNIQUE constraint but good for clarity)
CREATE INDEX idx_companies_name ON companies(name);
