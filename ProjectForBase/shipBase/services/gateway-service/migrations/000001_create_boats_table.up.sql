CREATE TABLE IF NOT EXISTS boats (
    id SERIAL PRIMARY KEY,
    state_number VARCHAR(20) NOT NULL UNIQUE,
    trailer_number VARCHAR(20) NOT NULL,
    owner_full_name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
    );