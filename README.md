# nyc-tlc-sql

## Goal

## Dataset
- [Taxi Zone Lookup Table](https://d37ci6vzurychx.cloudfront.net/misc/taxi_zone_lookup.csv)
- [September 2026 NYC Yellow Taxi Trip Records](https://d37ci6vzurychx.cloudfront.net/misc/taxi_zone_lookup.csv)

## How to reproduce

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

## Data-quality notes

## Queries

## What I learned