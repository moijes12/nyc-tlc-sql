#!/usr/bin/env bash
set -euo pipefail

# ==========================================
# CONFIGURATION
# ==========================================
DB_HOST="db"
DB_PORT="5432"
DB_NAME="postgres"
DB_USER="postgres"
PGPASSWORD="postgres"

PARQUET_FILE="data/yellow_tripdata_2026-09.parquet"
CSV_FILE="data/yellow_tripdata_2026-09.csv"
ZONE_CSV="data/taxi_zone_lookup.csv"
SAMPLE_ROWS=1000

echo "=== 1. Creating 'raw' schema and staging tables in Postgres ==="
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 <<'EOF'
CREATE SCHEMA IF NOT EXISTS raw;

DROP TABLE IF EXISTS raw.yellow_taxi_trips;
CREATE TABLE raw.yellow_taxi_trips (
    vendorid INTEGER,
    tpep_pickup_datetime TIMESTAMP,
    tpep_dropoff_datetime TIMESTAMP,
    passenger_count BIGINT,
    trip_distance DOUBLE PRECISION,
    ratecodeid BIGINT,
    store_and_fwd_flag VARCHAR,
    pulocationid INTEGER,
    dolocationid INTEGER,
    payment_type BIGINT,
    fare_amount DOUBLE PRECISION,
    extra DOUBLE PRECISION,
    mta_tax DOUBLE PRECISION,
    tip_amount DOUBLE PRECISION,
    tolls_amount DOUBLE PRECISION,
    improvement_surcharge DOUBLE PRECISION,
    total_amount DOUBLE PRECISION,
    congestion_surcharge DOUBLE PRECISION,
    airport_fee DOUBLE PRECISION,
    cbd_congestion_fee DOUBLE PRECISION,
    request_source VARCHAR
);

DROP TABLE IF EXISTS raw.taxi_zone_lookup;
CREATE TABLE raw.taxi_zone_lookup (
    locationid INTEGER,
    borough VARCHAR(50),
    zone VARCHAR(100),
    service_zone VARCHAR(50)
);
EOF

echo "=== 2. Exporting Parquet to CSV via DuckDB ==="
duckdb -c "
COPY (
    SELECT * FROM '${PARQUET_FILE}'
) TO '${CSV_FILE}' (
    FORMAT CSV,
    HEADER TRUE,
    DELIMITER ',',
    QUOTE '\"',
    ESCAPE '\"',
    NULL ''
);
"

echo "=== 3. Running ${SAMPLE_ROWS}-row sample load test ==="
# Add 1 to SAMPLE_ROWS to account for the CSV header line
HEAD_LINES=$((SAMPLE_ROWS + 1))

psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 -c \
"\copy raw.yellow_taxi_trips FROM PROGRAM 'head -n ${HEAD_LINES} ${CSV_FILE}' WITH (FORMAT csv, HEADER true, DELIMITER ',', QUOTE '\"', NULL '');"

echo "Sample test succeeded! Truncating staging table for full load..."
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 -c \
"TRUNCATE TABLE raw.yellow_taxi_trips;"

echo "=== 4. Loading full Trips CSV and Zone Lookup CSV ==="
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 -c \
"\copy raw.yellow_taxi_trips FROM '${CSV_FILE}' WITH (FORMAT csv, HEADER true, DELIMITER ',', QUOTE '\"', NULL '');"

psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 -c \
"\copy raw.taxi_zone_lookup FROM '${ZONE_CSV}' WITH (FORMAT csv, HEADER true, DELIMITER ',', QUOTE '\"', NULL '');"

echo "=== 5. Verifying final row counts ==="
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 -c \
"SELECT 'yellow_taxi_trips' AS table_name, COUNT(*) AS row_count FROM raw.yellow_taxi_trips
 UNION ALL
 SELECT 'taxi_zone_lookup' AS table_name, COUNT(*) AS row_count FROM raw.taxi_zone_lookup;"

echo "=== Pipeline completed successfully! ==="
