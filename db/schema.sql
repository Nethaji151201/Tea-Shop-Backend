-- Automatically generated schema from GORM AutoMigrate is preferred, 
-- but here are the table definitions as requested.

CREATE TABLE IF NOT EXISTS ts_broker_master (
    id INT AUTO_INCREMENT PRIMARY KEY,
    broker_name VARCHAR(255) NOT NULL,
    broker_code VARCHAR(50) NOT NULL UNIQUE,
    status VARCHAR(20) DEFAULT 'active',
    created_by VARCHAR(20),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_by VARCHAR(20),
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS ts_roles (
    id INT AUTO_INCREMENT PRIMARY KEY,
    role_name VARCHAR(50) NOT NULL,
    broker_id INT NOT NULL,
    created_by VARCHAR(20),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_by VARCHAR(20),
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS ts_users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(100) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    role_id INT NOT NULL,
    broker_id INT NOT NULL,
    status VARCHAR(20) DEFAULT 'active',
    created_by VARCHAR(20),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_by VARCHAR(20),
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS ts_role_menu (
    id INT AUTO_INCREMENT PRIMARY KEY,
    role_id INT NOT NULL,
    menu_name VARCHAR(100) NOT NULL,
    menu_path VARCHAR(255) NOT NULL,
    icon VARCHAR(50),
    display_order INT DEFAULT 0,
    created_by VARCHAR(20),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_by VARCHAR(20),
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS ts_products (
    id INT AUTO_INCREMENT PRIMARY KEY,
    product_name VARCHAR(255) NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    stock INT NOT NULL DEFAULT 0,
    discount DECIMAL(5, 2) DEFAULT 0,
    broker_id INT NOT NULL,
    created_by VARCHAR(20),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_by VARCHAR(20),
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS ts_orders (
    id INT AUTO_INCREMENT PRIMARY KEY,
    broker_id INT NOT NULL,
    product_id INT,
    quantity INT,
    discount_amount DECIMAL(10, 2),
    total_amount DECIMAL(10, 2) NOT NULL,
    created_by VARCHAR(20),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_by VARCHAR(20),
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS ts_order_items (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_id INT NOT NULL,
    product_id INT NOT NULL,
    quantity INT NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    discount DECIMAL(5, 2) DEFAULT 0,
    created_by VARCHAR(20),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_by VARCHAR(20),
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- Basic Data Seeding (Optional)
-- INSERT INTO ts_broker_master (broker_name, broker_code) VALUES ('Main Tea Shop', 'MTS_01');
-- INSERT INTO ts_roles (role_name, broker_id) VALUES ('super_admin', 1);
-- INSERT INTO ts_users (username, password, role_id, broker_id) VALUES ('admin', 'admin123', 1, 1);
-- INSERT INTO ts_role_menu (role_id, menu_name, menu_path, icon, display_order) VALUES 
-- (1, 'Home', '/home', 'home', 1),
-- (1, 'Billing', '/billing', 'receipt', 2),
-- (1, 'Product', '/product', 'inventory', 3),
-- (1, 'Dashboard', '/dashboard', 'dashboard', 4),
-- (1, 'Users', '/users', 'group', 5);
