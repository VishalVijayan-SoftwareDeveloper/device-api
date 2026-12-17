CREATE TABLE devices (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    brand VARCHAR(255) NOT NULL,
    state VARCHAR(50) NOT NULL
        CHECK (state IN ('available', 'in-use', 'inactive')),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT devices_name_not_empty
        CHECK (LENGTH(TRIM(name)) > 0),

    CONSTRAINT devices_brand_not_empty
        CHECK (LENGTH(TRIM(brand)) > 0)
);

CREATE INDEX idx_devices_brand
    ON devices (brand);

CREATE INDEX idx_devices_state
    ON devices (state);
