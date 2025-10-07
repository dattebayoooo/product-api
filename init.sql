CREATE DATABASE products_db;

\c products_db;

CREATE TABLE measures (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE
);

CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity >= 0),
    unit_cost DECIMAL(10,2) NOT NULL CHECK (unit_cost >= 0),
    measure_id INTEGER REFERENCES measures(id) ON DELETE RESTRICT
);

INSERT INTO measures (name) VALUES 
('шт'),
('кг'),
('г'),
('л'),
('м');