#!/bin/bash
set -e

# Notice NO QUOTES around EOSQL so variables expand
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<EOSQL
    CREATE DATABASE ${DB_NAME};
EOSQL
