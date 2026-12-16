```mermaid
erDiagram
    TaxiZone {
      smallint locationId PK
      varchar_50 borough
      varchar_100 zone
      varchar_50 serviceZone
    }

    Vendor {
      smallint  id PK
      varchar_100 name "NOT NULL"
    }

    RateCode {
      smallint id PK
      varchar_100 name
    }

    RequestSource {
      varchar_50 id PK
      varchar_100 name
    }

    PaymentType {
      smallint id PK
      varchar_50 name
    }

    Trip {
      int id PK
      timestamp pickup_time "NOT NULL"
      timestamp dropoff_time "NOT NULL"
      smallint passenger_count "min: 1"
      smallint distance "min: 0"
      smallint ratecode FK "references RateCode(id)"
      char(1) store_and_fwd_flag "Y or N (default: N)"
      smallint pickup_location FK "references TaxiZone(id)"
      smallint drop_location FK "references TaxiZone(id)"
      smallint payment FK "references PaymentType(id)"
      decimal fare_amount "DECIMAL(10,2)"
      decimal extra "DECIMAL(10,2)"
      decimal mta_tax "DECIMAL(10,2)"
      decimal tip_amount "DECIMAL(10,2)"
      decimal tolls_amount "DECIMAL(10,2)"
      decimal improvement_surcharge "DECIMAL(10,2)"
      decimal total_amount "DECIMAL(10,2)"
      decimal congestion_surcharge "DECIMAL(10,2)"
      decimal airport_fee "DECIMAL(10,2)"
      decimal cbd_congestion_fee "DECIMAL(10,2)"
      varchar_50 request_source FK "references RequestSource(id)"
    }

    TripQuarantine {
        bigint quarantine_id PK "Surrogate PK"
        varchar_128 source_file "NOT NULL"
        bigint source_row_num "NOT NULL"
        text_array rejection_reasons "NOT NULL"
        jsonb raw_payload "NOT NULL"
        timestamptz ingested_at "NOT NULL"
    }

    Vendor ||--o{ Trip : "operates (1: N)"
    TaxiZone ||--o{ Trip: "pickup (1: N)"
    TaxiZone ||--o{ Trip: "drop (1: N)"
    RateCode ||--o{ Trip: "set rate (1: N)"
    PaymentType ||--o{ Trip: "settle payment (1: N)"
    RequestSource ||--o{ Trip: "settle payment (1: N)"
    Trip ||..o{ TripQuarantine : "rejected_during_load"
```