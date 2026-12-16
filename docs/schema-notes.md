# NYC Yellow Taxi Schema, Taxi Zone Schma & Modeling Notes 

## Data Sets
- [Taxi Zone Lookup Table](https://d37ci6vzurychx.cloudfront.net/misc/taxi_zone_lookup.csv)
- [September 2026 NYC Yellow Taxi Trip Records](https://d37ci6vzurychx.cloudfront.net/trip-data/yellow_tripdata_2026-09.parquet)

## Architectural Decisions

### 1. Self generating key used as Primary Key for Trip Table
**Decision**: A new attribute `id` was added to the Trip table as a self generating/auto incrementing primary key
**Justification**: The [TLC Trip Record User Guide](https://www.nyc.gov/assets/tlc/downloads/pdf/trip_record_user_guide.pdf) and [Yello Taxi Trip Record Data Dictionary](https://www.nyc.gov/assets/tlc/downloads/pdf/data_dictionary_trip_records_yellow.pdf) do not contain any identifier for a trip record. It is also not possible to uniquely identify a trip using any composite keys from among it's attributes. Therefore, an auto incrementing integer attribute may be used as primary key to identify each trip record.

### 2. Decimal field used for storing fares
**Decision**: A decimal field with two digits after decimal is to be used for storing fields and not float or double.
**Justification**: The fares will always have 2 digits after decimal. Therefore, this will avoid rounding issues that using a float or double may bring.

### 3. Fares to be part of Trip table and not in a separate table
**Decision**: Fares will be part of trip records and not part of their own table with foreign key referencing Trip record
**Justification**: Queries such as **Find average fare by Borough**, **Trips by payment type with share of total** would result in huge `JOIN` in case the data was modeled separately. 

### 4. Separate Tables for Vendor, TaxiZone, RequestSource, RateCode, PaymentType
**Decision**: Auxilary well-defined entities will be modeled in their own entity sets
**Justification**: The auxilary tables are well defined in the data dictionary. They can easily be referenced with foreign keys.

### 5. Bad row strategy: Quarantine into own fields
**Decision**: Validate rows at the ETL boundary and route malformed records into `etl_quarantine` (`TRIP_QUARANTINE`) with `rejection_reasons TEXT[]` and the full `raw_payload JSONB`.
**Justification**: TLC explicitly disclaims data accuracy ("TLC makes no representations as to the accuracy of these data"). Raw files routinely contain negative distances, dropoffs preceding pickups (`dropoff < pickup`), `LocationID` values outside `1..265`, and corrupted fares. Quarantining bad rows:
  * Keeps `TRIP` strictly clean so downstream analysts never accidentally include impossible trips in revenue or duration aggregations.
  * Preserves **100% auditability and replayability**—once a bug or new valid vendor code is understood, quarantined rows can be reprocessed without re-downloading source files.