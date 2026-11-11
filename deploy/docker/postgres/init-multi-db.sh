#!/usr/bin/env bash
# =============================================================================
# OmniFlow PostgreSQL Multi-Database Initialization Script
# Creates isolated databases for each microservice (Database-per-Service pattern)
# and enables uuid-ossp & pgcrypto extensions.
# =============================================================================
set -e
set -u

function create_user_and_database() {
    local database=$1
    echo "  ==> Creating database '$database' and enabling extensions..."
    psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" <<-EOSQL
        SELECT 'CREATE DATABASE $database'
        WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = '$database')\gexec
        GRANT ALL PRIVILEGES ON DATABASE $database TO $POSTGRES_USER;
EOSQL

    psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$database" <<-EOSQL
        CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
        CREATE EXTENSION IF NOT EXISTS "pgcrypto";
EOSQL
}

if [ -n "${POSTGRES_MULTIPLE_DATABASES:-}" ]; then
    echo "🚀 Initializing OmniFlow multi-database PostgreSQL cluster: $POSTGRES_MULTIPLE_DATABASES"
    for db in $(echo "$POSTGRES_MULTIPLE_DATABASES" | tr ',' ' '); do
        create_user_and_database "$db"
    done
    echo "✅ All microservice databases initialized successfully!"
fi
