# Example Database Setup

This directory contains SQL files to set up a sample PostgreSQL database for demonstrating the Database Inspector MCP.

## Database Schema

The example database represents a simple e-commerce system with:
- **users** - Customer information
- **products** - Product catalog
- **orders** - Customer orders
- **order_items** - Order line items

## Quick Setup (Automated)

**Easiest way - run the setup script:**

```bash
cd docs/examples/database
./setup.sh
```

This script will:
- Create the database and user
- Load the schema
- Load sample data
- Show connection details

## Manual Setup Instructions

### 1. Install PostgreSQL

**macOS:**
```bash
brew install postgresql@15
brew services start postgresql@15
```

**Linux (Ubuntu/Debian):**
```bash
sudo apt-get install postgresql postgresql-contrib
sudo systemctl start postgresql
```

**Windows:**
Download and install from https://www.postgresql.org/download/windows/

### 2. Create Database

```bash
# Connect to PostgreSQL
psql postgres

# Create database and user
CREATE DATABASE cursor_demo;
CREATE USER demo_user WITH PASSWORD 'demo_password';
GRANT ALL PRIVILEGES ON DATABASE cursor_demo TO demo_user;

# Exit psql
\q
```

### 3. Load Schema and Data

```bash
# Connect to the new database
psql -U demo_user -d cursor_demo

# Or if using default postgres user:
psql -d cursor_demo

# Load schema
\i docs/examples/database/schema.sql

# Load sample data
\i docs/examples/database/seed.sql

# Verify data
SELECT COUNT(*) FROM users;
SELECT COUNT(*) FROM products;
SELECT COUNT(*) FROM orders;
```

### 4. Quick Setup Script

Alternatively, you can use this one-liner (adjust paths as needed):

```bash
psql -d cursor_demo -f docs/examples/database/schema.sql
psql -d cursor_demo -f docs/examples/database/seed.sql
```

## Database Connection String

For MCP configuration, use:

```
postgresql://demo_user:demo_password@localhost:5432/cursor_demo
```

Or individual environment variables:
- `DB_HOST=localhost`
- `DB_PORT=5432`
- `DB_USER=demo_user`
- `DB_PASSWORD=demo_password`
- `DB_NAME=cursor_demo`

## Example Queries

Once the database is set up, you can test it:

```sql
-- List all users
SELECT * FROM users;

-- Get user orders with totals
SELECT u.name, o.id, o.total_amount, o.status
FROM users u
JOIN orders o ON u.id = o.user_id;

-- Get product sales summary
SELECT p.name, SUM(oi.quantity) as total_sold, SUM(oi.quantity * oi.price) as revenue
FROM products p
JOIN order_items oi ON p.id = oi.product_id
GROUP BY p.name
ORDER BY revenue DESC;
```

## Using with MCP

Once configured, you can ask Cline:

```
"Show me the database schema for the cursor_demo database"
"List all tables and their columns"
"Find all orders for user alice@example.com"
"Suggest indexes to optimize query performance"
"Generate a query to find the top-selling products"
```

