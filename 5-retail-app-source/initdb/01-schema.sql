CREATE TABLE IF NOT EXISTS inventory_ledger (
    id VARCHAR(50) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    price NUMERIC(10, 2) NOT NULL,
    category VARCHAR(50) NOT NULL,
    active BOOLEAN DEFAULT true,
    status VARCHAR(20) DEFAULT 'IN_STOCK'
);

INSERT INTO inventory_ledger (id, name, price, category, active, status) VALUES
('PROD-001', 'Premium DevOps Engineering Manual', 1499.00, 'Books', true, 'IN_STOCK'),
('PROD-002', 'Cloud Native Kubernetes Orchestration Guide', 2499.00, 'Books', true, 'IN_STOCK'),
('PROD-003', 'Enterprise Infra-as-Code Mastery Course', 4999.00, 'Digital', true, 'IN_STOCK')
ON CONFLICT (id) DO NOTHING;