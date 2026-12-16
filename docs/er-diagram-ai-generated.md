```mermaid
erDiagram
    DIM_VENDOR ||--o{ FACT_YELLOW_TRIP : "operates_tpep (1:N)"
    DIM_RATE_CODE |o--o{ FACT_YELLOW_TRIP : "classifies_rate (0..1:N)"
    DIM_PAYMENT_TYPE ||--o{ FACT_YELLOW_TRIP : "settles_fare (1:N)"
    DIM_TAXI_ZONE ||--o{ FACT_YELLOW_TRIP : "pickup_zone (1:N)"
    DIM_TAXI_ZONE ||--o{ FACT_YELLOW_TRIP : "dropoff_zone (1:N)"
    FACT_YELLOW_TRIP ||..o{ ETL_TRIP_QUARANTINE : "rejected_during_load"

    FACT_YELLOW_TRIP {
        bigint trip_id PK "Surrogate PK"
        smallint vendor_id FK "NOT NULL"
        smallint rate_code_id FK "NULL (partial participation)"
        smallint pickup_location_id FK "NOT NULL"
        smallint dropoff_location_id FK "NOT NULL"
        smallint payment_type_id FK "NOT NULL"
        timestamptz tpep_pickup_datetime "NOT NULL"
        timestamptz tpep_dropoff_datetime "NOT NULL"
        smallint passenger_count "NULL (0..9)"
        numeric_8_2 trip_distance "NOT NULL (>= 0)"
        boolean store_and_fwd_flag "NULL"
        varchar_32 request_source "NULL"
        numeric_10_2 fare_amount "NOT NULL"
        numeric_10_2 extra "NOT NULL"
        numeric_10_2 mta_tax "NOT NULL"
        numeric_10_2 tip_amount "NOT NULL"
        numeric_10_2 tolls_amount "NOT NULL"
        numeric_10_2 improvement_surcharge "NOT NULL"
        numeric_10_2 congestion_surcharge "NULL"
        numeric_10_2 airport_fee "NULL"
        numeric_10_2 cbd_congestion_fee "NULL"
        numeric_10_2 total_amount "NOT NULL"
    }

    DIM_TAXI_ZONE {
        smallint location_id PK "1..265"
        varchar_32 borough "NOT NULL"
        varchar_64 zone_name "NOT NULL"
        varchar_32 service_zone "NOT NULL"
    }

    DIM_VENDOR {
        smallint vendor_id PK
        varchar_100 vendor_name "NOT NULL"
    }

    DIM_RATE_CODE {
        smallint rate_code_id PK
        varchar_64 rate_code_desc "NOT NULL"
    }

    DIM_PAYMENT_TYPE {
        smallint payment_type_id PK
        varchar_64 payment_type_desc "NOT NULL"
    }

    ETL_TRIP_QUARANTINE {
        bigint quarantine_id PK "Surrogate PK"
        varchar_128 source_file "NOT NULL"
        bigint source_row_num "NOT NULL"
        text_array rejection_reasons "NOT NULL"
        jsonb raw_payload "NOT NULL"
        timestamptz ingested_at "NOT NULL"
    }
```