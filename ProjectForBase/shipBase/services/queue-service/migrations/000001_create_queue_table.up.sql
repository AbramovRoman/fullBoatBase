CREATE TABLE IF NOT EXISTS queue (
    id SERIAL PRIMARY KEY,
    state_number VARCHAR(20) NOT NULL,
    trailer_number VARCHAR(20) NOT NULL,
    return_time VARCHAR(10) NOT NULL,
    return_date VARCHAR(20) NOT NULL,
    swimming_area VARCHAR(100) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ожидает спуска',
    created_at TIMESTAMP DEFAULT NOW()
    );