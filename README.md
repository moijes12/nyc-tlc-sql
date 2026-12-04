# nyc-tlc-sql

## Goal

## Dataset
- [Taxi Zone Lookup Table](https://d37ci6vzurychx.cloudfront.net/misc/taxi_zone_lookup.csv)
- [September 2026 NYC Yellow Taxi Trip Records](https://d37ci6vzurychx.cloudfront.net/trip-data/yellow_tripdata_2026-09.parquet)

## How to reproduce
### How to load data for creating raw staging tables
#### Step 1 - Download Datasets
```bash
# Download the datasets to the folder `data/`
mkdir -p data
cd data

# Download the lookup table
wget https://d37ci6vzurychx.cloudfront.net/misc/taxi_zone_lookup.csv

# Download the trip records
wget https://d37ci6vzurychx.cloudfront.net/trip-data/yellow_tripdata_2026-09.parquet

# Come back to source directory
cd ..
```

#### Step 2 - Run the ingestion pipeline
```bash
# Run the pipeline script
bash ingest_nyc_taxi.sh
```

### Commands used to generate data profile
```bash
# duckdb
memory D .mode markdown
memory D .last
memory D .once profile.md
memory D SUMMARIZE SELECT * FROM 'yellow_tripdata_2026-09.parquet';
memory D .q
```

## Schema
See [Schema](docs/er-diagram.md)

## Data-quality notes

## Queries

## What I learned