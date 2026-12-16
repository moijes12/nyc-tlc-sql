# NYC Yellow Taxi Schema & Modeling Notes (`yellow_tripdata_2026-09`)

## 1. Architectural Decisions & Justifications

### A. Primary Key: Surrogate Key (`trip_id BIGINT`) vs. Natural Key
* **Decision**: Use an auto-generated `BIGINT` surrogate primary key (`trip_id`).
* **Justification**: As noted in the NYC TLC dataset specification, the source file contains no medallion number, hack license, or trip UUID. Any candidate natural composite key—such as `(vendor_id, tpep_pickup_datetime, tpep_dropoff_datetime, pickup_location_id, dropoff_location_id)`—is **not guaranteed unique** (two cabs from the same TPEP vendor frequently pick up and drop off within the same taxi zone pair at the exact same second) and relies on mutable/dirty timestamps. Following Korth's relational design principles, a narrow 8-byte surrogate key guarantees entity integrity and keeps secondary/foreign-key indexes compact.

### B. Money Type: `NUMERIC(10,2)` vs. `DOUBLE PRECISION`
* **Decision**: Cast all 10 monetary columns from Parquet `DOUBLE` to fixed-point `NUMERIC(10,2)` (or `DECIMAL(10,2)`).
* **Justification**: IEEE-754 binary floating-point (`DOUBLE`) cannot represent base-10 fractions like `$0.30` (`improvement_surcharge`) or `$2.75` (`congestion_surcharge`) exactly, causing silent rounding drift across millions of summed rows (`SUM(total_amount)`). `NUMERIC(10,2)` provides exact base-10 arithmetic up to `$99,999,999.99` while avoiding the locale-dependent formatting quirks of PostgreSQL's `MONEY` type.

### C. Timestamp Type: `TIMESTAMPTZ` vs. `TIMESTAMP WITHOUT TIME ZONE`
* **Decision**: Store `tpep_pickup_datetime` and `tpep_dropoff_datetime` as `TIMESTAMPTZ` (timestamp with time zone), interpreting raw Parquet values as `America/New_York` during ingestion.
* **Justification**: TLC taximeters record local wall-clock time in New York (`America/New_York`). Storing naive `TIMESTAMP` loses timezone context when queried by distributed BI tools or joined with UTC-based event logs, and creates ambiguity during Daylight Saving Time fall-back transitions (e.g., November 1:00–2:00 AM). `TIMESTAMPTZ` normalizes instants to UTC under the hood while preserving exact chronological ordering.

### D. Lookup Tables: `PAYMENT_TYPE` and `RATE_CODE` (and `VENDOR`)
* **Decision**: Promote `payment_type`, `RatecodeID`, and `VendorID` into normalized dimension/lookup tables (`dim_payment_type`, `dim_rate_code`, `dim_vendor`) with foreign keys from `TRIP`.
* **Justification**:
  1. **Domain Enforcement**: Prevents silent drift when TPEP vendors introduce new codes (e.g., `VendorID` `6` = Myle Technologies, `7` = Helix; `payment_type` `0` = Flex Fare).
  2. **3NF Compliance**: Removes transitive/code-description dependencies from the fact table while storing compact 2-byte `SMALLINT` FKs instead of repeating strings across ~3.5M rows/month.
  3. **Self-Documenting BI**: Eliminates hardcoded `CASE WHEN payment_type = 1 THEN 'Credit card'` logic duplicated across downstream queries.

### E. Bad Row Strategy: Reject into Quarantine Table (`TRIP_QUARANTINE`)
* **Decision**: Validate rows at the ETL boundary and route malformed records into `etl_quarantine` (`TRIP_QUARANTINE`) with `rejection_reasons TEXT[]` and the full `raw_payload JSONB`.
* **Justification**: TLC explicitly disclaims data accuracy ("TLC makes no representations as to the accuracy of these data"). Raw files routinely contain negative distances, dropoffs preceding pickups (`dropoff < pickup`), `LocationID` values outside `1..265`, and corrupted fares. Quarantining bad rows:
  * Keeps `TRIP` strictly clean so downstream analysts never accidentally include impossible trips in revenue or duration aggregations.
  * Preserves **100% auditability and replayability**—once a bug or new valid vendor code is understood, quarantined rows can be reprocessed without re-downloading source files.

---

## 2. Rejected Alternatives

1. **Rejected Bad-Row Alternative 1 — Keep in `TRIP` with Data-Quality Flags (`is_valid BOOLEAN`, `dq_errors TEXT[]`)**:
   * *Why rejected*: Every downstream analyst and BI dashboard must remember to append `WHERE is_valid = TRUE` to every query. A single forgotten filter corrupts financial rollups with negative fares or impossible trip durations, and prevents us from enforcing strict database `CHECK` and `FOREIGN KEY` constraints on `TRIP`.
2. **Rejected Bad-Row Alternative 2 — Keep As-Is with Constraints Omitted**:
   * *Why rejected*: Omitting `NOT NULL`, `CHECK`, and `FOREIGN KEY` constraints turns the relational warehouse into a schema-less swamp. Orphaned `LocationID`s break inner joins against `TAXI_ZONE`, and silent `NaN`/`Infinity` values in `DOUBLE` columns crash downstream aggregations.
3. **Rejected Primary-Key Alternative — Composite Natural Key `(vendor_id, tpep_pickup_datetime, tpep_dropoff_datetime, pickup_location_id, dropoff_location_id)`**:
   * *Why rejected*: Empirical profiling of NYC TLC Parquet files shows exact timestamp/zone collisions within the same vendor (especially when batch-flushed via store-and-forward), violating primary key uniqueness and requiring wide multi-column indexes.

---

## 3. Column-by-Column Specification (`yellow_tripdata_2026-09.parquet`)

All 21 source columns are mapped below (`21/21` accounted for):

| # | Source Column | Source Type | Target Column | Target Type | Nullability | Rationale & Constraints |
|---|---|---|---|---|---|---|
| — | *(generated)* | — | `trip_id` | `BIGINT` | `NOT NULL` | Surrogate PK (`GENERATED ALWAYS AS IDENTITY`). |
| 1 | `VendorID` | `integer` | `vendor_id` | `SMALLINT` | `NOT NULL` | FK $\rightarrow$ `dim_vendor(vendor_id)`. Codes `1, 2, 6, 7`; unknown codes quarantined. |
| 2 | `tpep_pickup_datetime` | `timestamp` | `tpep_pickup_datetime` | `TIMESTAMPTZ` | `NOT NULL` | Meter engagement instant localized to `America/New_York`. |
| 3 | `tpep_dropoff_datetime` | `timestamp` | `tpep_dropoff_datetime` | `TIMESTAMPTZ` | `NOT NULL` | Meter disengagement instant; `CHECK (tpep_dropoff_datetime >= tpep_pickup_datetime)`. |
| 4 | `passenger_count` | `bigint` | `passenger_count` | `SMALLINT` | `NULL` | Driver-entered; genuinely `NULL` on e-hail/app trips. `CHECK (passenger_count BETWEEN 0 AND 9)`. |
| 5 | `trip_distance` | `double` | `trip_distance` | `NUMERIC(8,2)` | `NOT NULL` | Elapsed miles; `NUMERIC(8,2)` prevents float drift. `CHECK (trip_distance >= 0)`. |
| 6 | `RatecodeID` | `bigint` | `rate_code_id` | `SMALLINT` | `NULL` | FK $\rightarrow$ `dim_rate_code(rate_code_id)`. Nullable in 2026 files for flex-fare/new vendors. |
| 7 | `store_and_fwd_flag` | `varchar` | `store_and_fwd_flag` | `BOOLEAN` | `NULL` | Mapped `'Y' -> TRUE`, `'N' -> FALSE`, `NULL -> NULL`. Cleaner and 1 byte vs `VARCHAR`. |
| 8 | `PULocationID` | `integer` | `pickup_location_id` | `SMALLINT` | `NOT NULL` | FK $\rightarrow$ `dim_taxi_zone(location_id)`. Valid domain `1..265` (includes `264=Unknown`, `265=Outside NYC`). |
| 9 | `DOLocationID` | `integer` | `dropoff_location_id` | `SMALLINT` | `NOT NULL` | FK $\rightarrow$ `dim_taxi_zone(location_id)`. Valid domain `1..265`. |
| 10 | `payment_type` | `bigint` | `payment_type_id` | `SMALLINT` | `NOT NULL` | FK $\rightarrow$ `dim_payment_type(payment_type_id)`. Codes `0..6` (`0` = Flex Fare). |
| 11 | `fare_amount` | `double` | `fare_amount` | `NUMERIC(10,2)` | `NOT NULL` | Time-and-distance meter fare. Negative values allowed only for valid void/dispute rows (`payment_type` 3/4) or quarantined. |
| 12 | `extra` | `double` | `extra` | `NUMERIC(10,2)` | `NOT NULL` | Rush-hour/overnight surcharges; exact decimal required. |
| 13 | `mta_tax` | `double` | `mta_tax` | `NUMERIC(10,2)` | `NOT NULL` | `$0.50` MTA tax triggered by metered rate. |
| 14 | `tip_amount` | `double` | `tip_amount` | `NUMERIC(10,2)` | `NOT NULL` | Auto-populated for credit cards (`$0.00` for cash). |
| 15 | `tolls_amount` | `double` | `tolls_amount` | `NUMERIC(10,2)` | `NOT NULL` | Total bridge/tunnel tolls paid. |
| 16 | `improvement_surcharge` | `double` | `improvement_surcharge` | `NUMERIC(10,2)` | `NOT NULL` | Flag-drop improvement surcharge (`$0.30` / `$1.00`). |
| 17 | `total_amount` | `double` | `total_amount` | `NUMERIC(10,2)` | `NOT NULL` | Total passenger charge (excludes cash tips). |
| 18 | `congestion_surcharge` | `double` | `congestion_surcharge` | `NUMERIC(10,2)` | `NULL` | NYS congestion surcharge (`$2.50` Manhattan south of 96th St); nullable on legacy/exempt rows. |
| 19 | `Airport_fee` | `double` | `airport_fee` | `NUMERIC(10,2)` | `NULL` | Normalized to snake_case; `$1.75` LGA/JFK pickup fee. Nullable when not applicable. |
| 20 | `cbd_congestion_fee` | `double` | `cbd_congestion_fee` | `NUMERIC(10,2)` | `NULL` | MTA Congestion Relief Zone fee (`$0.75`, effective Jan 5, 2025). Nullable on exempt/non-CBD trips. |
| 21 | `request_source` | `varchar` | `request_source` | `VARCHAR(32)` | `NULL` | Added in 2026 TLC schema indicating hail/dispatch channel; sparsely populated (`NULL` on street hails). |

### Reference Table: `dim_taxi_zone` (`taxi_zone_lookup.csv`)

| Source Column | Source Type | Target Column | Target Type | Nullability | Rationale |
|---|---|---|---|---|---|
| `LocationID` | `integer` | `location_id` | `SMALLINT` | `NOT NULL` | Primary key (`1..265`). |
| `Borough` | `string` | `borough` | `VARCHAR(32)` | `NOT NULL` | NYC borough name (includes `'Unknown'`, `'N/A'`). |
| `Zone` | `string` | `zone_name` | `VARCHAR(64)` | `NOT NULL` | Neighborhood/airport zone name (`'N/A'` for `264/265`). |
| `service_zone` | `string` | `service_zone` | `VARCHAR(32)` | `NOT NULL` | TLC service tier (`'Yellow Zone'`, `'Boro Zone'`, `'Airports'`, `'EWR'`, `'N/A'`). |
