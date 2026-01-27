-- 1. Pembersihan Tabel & Tipe Sebelumnya
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS vendors;
DROP TYPE IF EXISTS user_role;

-- 2. Definisi Role Pengguna
CREATE TYPE user_role AS ENUM ('Superuser', 'Admin', 'Vendor', 'Viewer');

-- 3. Tabel Master Vendor (Company)
CREATE TABLE vendors (
    id SERIAL PRIMARY KEY,
    company_name VARCHAR(100) UNIQUE NOT NULL,
    vendor_type VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- 4. Tabel Manajemen User
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(100) UNIQUE NOT NULL,
    password TEXT NOT NULL,
    role user_role NOT NULL,
    
    -- Relasi ke Vendor (Opsional, diisi jika role = 'Vendor')
    company_name VARCHAR(100),
    vendor_type VARCHAR(50),
    
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_user_vendor 
        FOREIGN KEY(company_name) 
        REFERENCES vendors(company_name)
        ON UPDATE CASCADE
        ON DELETE SET NULL
);

-- 5. Trigger Otomatis untuk 'updated_at' di tabel Vendors
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
   NEW.updated_at = NOW();
   RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_vendors_updated_at
BEFORE UPDATE ON vendors
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

-- 6. Data Inisialisasi (Admin Utama)
INSERT INTO users (username, password, role) 
VALUES ('superuser', 'adminpass', 'Superuser');

SELECT '✅ Template Vendor & User berhasil dibuat!';