CREATE TABLE materials (
    id SERIAL PRIMARY KEY,
    material_code VARCHAR(100) UNIQUE NOT NULL,
    material_description TEXT,
    product_type VARCHAR(50) DEFAULT 'kanban',
    current_quantity INT DEFAULT 0,
    max_bin_qty INT DEFAULT 100,
    pack_quantity INT DEFAULT 10,
    vendor_stock INT DEFAULT 0,
    location VARCHAR(100),
    vendor_code VARCHAR(100),
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);