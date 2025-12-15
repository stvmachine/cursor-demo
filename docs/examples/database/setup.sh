#!/bin/bash

# Setup script for example PostgreSQL database
# This script creates the database, user, and loads sample data

set -e

DB_NAME="cursor_demo"
DB_USER="demo_user"
DB_PASSWORD="demo_password"
SCHEMA_FILE="schema.sql"
SEED_FILE="seed.sql"

echo "Setting up example database for MCP PostgreSQL demo..."
echo ""

# Check if PostgreSQL is running
if ! command -v psql &> /dev/null; then
    echo "Error: PostgreSQL (psql) is not installed or not in PATH"
    echo "Install PostgreSQL first:"
    echo "  macOS: brew install postgresql@15"
    echo "  Linux: sudo apt-get install postgresql postgresql-contrib"
    exit 1
fi

# Get the directory where this script is located
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"

# Try to use postgres user, fall back to current user if it doesn't exist
PSQL_USER="postgres"
if ! psql -U postgres -d postgres -c "SELECT 1;" &>/dev/null; then
    PSQL_USER=$(whoami)
    echo "Note: Using current user ($PSQL_USER) instead of postgres user"
fi

echo "Step 1: Creating database and user..."
psql -U $PSQL_USER -d postgres -c "CREATE DATABASE $DB_NAME;" 2>/dev/null || echo "Database $DB_NAME already exists (skipping)"
psql -U $PSQL_USER -d postgres -c "CREATE USER $DB_USER WITH PASSWORD '$DB_PASSWORD';" 2>/dev/null || echo "User $DB_USER already exists (skipping)"
psql -U $PSQL_USER -d postgres -c "GRANT ALL PRIVILEGES ON DATABASE $DB_NAME TO $DB_USER;" 2>/dev/null || echo "Privileges already granted (skipping)"

echo "Step 2: Loading schema..."
psql -U $PSQL_USER -d $DB_NAME -f "$SCRIPT_DIR/$SCHEMA_FILE"

echo "Step 3: Loading sample data..."
psql -U $PSQL_USER -d $DB_NAME -f "$SCRIPT_DIR/$SEED_FILE"

echo ""
echo "✅ Database setup complete!"
echo ""
echo "Connection details:"
echo "  Database: $DB_NAME"
echo "  User: $DB_USER"
echo "  Password: $DB_PASSWORD"
echo "  Host: localhost"
echo "  Port: 5432"
echo ""
echo "Connection string:"
echo "  postgresql://$DB_USER:$DB_PASSWORD@localhost:5432/$DB_NAME"
echo ""
echo "To verify, run:"
echo "  psql -U $DB_USER -d $DB_NAME -c 'SELECT COUNT(*) FROM users;'"

