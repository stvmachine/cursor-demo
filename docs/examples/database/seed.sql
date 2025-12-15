-- Sample data for the demo database

-- Insert sample users
INSERT INTO users (email, name) VALUES
    ('alice@example.com', 'Alice Johnson'),
    ('bob@example.com', 'Bob Smith'),
    ('charlie@example.com', 'Charlie Brown'),
    ('diana@example.com', 'Diana Prince')
ON CONFLICT (email) DO NOTHING;

-- Insert sample products
INSERT INTO products (name, description, price, stock_quantity) VALUES
    ('Laptop', 'High-performance laptop for developers', 1299.99, 15),
    ('Mouse', 'Wireless ergonomic mouse', 29.99, 50),
    ('Keyboard', 'Mechanical keyboard with RGB lighting', 149.99, 30),
    ('Monitor', '27-inch 4K monitor', 399.99, 20),
    ('Webcam', '1080p HD webcam', 79.99, 25)
ON CONFLICT DO NOTHING;

-- Insert sample orders
INSERT INTO orders (user_id, total_amount, status) VALUES
    (1, 1329.98, 'completed'),
    (1, 179.98, 'pending'),
    (2, 479.98, 'completed'),
    (3, 149.99, 'shipped')
ON CONFLICT DO NOTHING;

-- Insert sample order items
INSERT INTO order_items (order_id, product_id, quantity, price) VALUES
    (1, 1, 1, 1299.99),  -- Alice: Laptop
    (1, 2, 1, 29.99),    -- Alice: Mouse
    (2, 3, 1, 149.99),   -- Alice: Keyboard
    (2, 2, 1, 29.99),    -- Alice: Mouse
    (3, 4, 1, 399.99),   -- Bob: Monitor
    (3, 5, 1, 79.99),    -- Bob: Webcam
    (4, 3, 1, 149.99)    -- Charlie: Keyboard
ON CONFLICT DO NOTHING;

