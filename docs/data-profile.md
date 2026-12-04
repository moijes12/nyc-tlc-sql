# Data Profile: Yellow Taxi Trip Data for September 2026

- **Source / Location** - [yellow_tripdata_2026-09.parquet](https://d37ci6vzurychx.cloudfront.net/trip-data/yellow_tripdata_2026-09.parquet)
- **Last Profiled** - 2026/12/04
- **Row Count** - 3876044 (3.88 million)
- **Update Cadence** - 0 (This dataset is frozen)
- **Earliest Pickup time** - 00:00:00 (62 records)
- **Latest Pickup time** - 23:59:59 (41 records)
- **Verified Content Length** - 67374896 (verified using `curl -I`)

## Schema
```shell
┌────────────────────────────────────────────────────────────────────┐
│                  yellow_tripdata_2026-09.parquet                   │
│                                                                    │
│ VendorID              integer      tpep_pickup_datetime  timestamp │
│ tpep_dropoff_datetime timestamp    passenger_count       bigint    │
│ trip_distance         double       RatecodeID            bigint    │
│ store_and_fwd_flag    varchar      PULocationID          integer   │
│ DOLocationID          integer      payment_type          bigint    │
│ fare_amount           double       extra                 double    │
│ mta_tax               double       tip_amount            double    │
│ tolls_amount          double       improvement_surcharge double    │
│ total_amount          double       congestion_surcharge  double    │
│ Airport_fee           double       cbd_congestion_fee    double    │
│ request_source        varchar                                      │
└────────────────────────────────────────────────────────────────────┘
```

## Overview & Intended Use
- Understand the NYC Yellow Taxi Cab data
- Design a relational schema from it to answer real world questions with SQL

## Column Summary
|      column_name      | column_type |         min         |         max         | approx_unique |            avg             |         std         |            q25             |            q50             |            q75             |  count  | null_percentage |
|-----------------------|-------------|---------------------|---------------------|--------------:|----------------------------|---------------------|----------------------------|----------------------------|----------------------------|--------:|----------------:|
| VendorID              | INTEGER     | 1                   | 7                   | 4             | 1.8879003953515492         | 0.7051491297899081  | 2                          | 2                          | 2                          | 3876044 | 0.00            |
| tpep_pickup_datetime  | TIMESTAMP   | 2009-01-01 09:32:44 | 2026-10-07 07:40:40 | 1736590       | 2026-09-16 12:39:30.448867 | NULL                | 2026-09-09 18:57:25.839669 | 2026-09-16 16:52:41.029097 | 2026-09-23 18:46:28.601258 | 3876044 | 0.00            |
| tpep_dropoff_datetime | TIMESTAMP   | 2009-01-01 10:22:44 | 2026-10-07 07:59:16 | 1736714       | 2026-09-16 12:58:15.609074 | NULL                | 2026-09-09 18:59:25.9125   | 2026-09-16 17:22:54.941591 | 2026-09-23 19:52:19.467336 | 3876044 | 0.00            |
| passenger_count       | BIGINT      | 0                   | 8                   | 8             | 1.224202059031937          | 0.6051485652246088  | 1                          | 1                          | 1                          | 3876044 | 30.71           |
| trip_distance         | DOUBLE      | 0.0                 | 232644.8            | 5120          | 4.969443553787382          | 463.4327463163651   | 1.0524937810774504         | 1.96219980703964           | 4.16672050400709           | 3876044 | 0.00            |
| RatecodeID            | BIGINT      | 1                   | 99                  | 6             | 4.625147311749083          | 18.246875544554605  | 1                          | 1                          | 1                          | 3876044 | 30.71           |
| store_and_fwd_flag    | VARCHAR     | N                   | Y                   | 2             | NULL                       | NULL                | NULL                       | NULL                       | NULL                       | 3876044 | 30.71           |
| PULocationID          | INTEGER     | 1                   | 265                 | 261           | 161.73240680446352         | 66.91350274989813   | 116                        | 161                        | 233                        | 3876044 | 0.00            |
| DOLocationID          | INTEGER     | 1                   | 265                 | 261           | 161.19649673739514         | 70.83622819925675   | 109                        | 162                        | 234                        | 3876044 | 0.00            |
| payment_type          | BIGINT      | 0                   | 5                   | 6             | 0.7980900113621001         | 0.6409984697551581  | 0                          | 1                          | 1                          | 3876044 | 0.00            |
| fare_amount           | DOUBLE      | -1800.0             | 9999.7              | 13193         | 23.097958998923808         | 20.197852042062355  | 10.722272337227823         | 17.45608229779875          | 29.243901736700025         | 3876044 | 0.00            |
| extra                 | DOUBLE      | -7.5                | 42.43               | 211           | 1.1489438406787968         | 1.7810716051915512  | 0.0                        | 0.0                        | 2.5                        | 3876044 | 0.00            |
| mta_tax               | DOUBLE      | -0.5                | 11.5                | 9             | 0.49019198182476753        | 0.08199984317119591 | 0.5                        | 0.5                        | 0.5                        | 3876044 | 0.00            |
| tip_amount            | DOUBLE      | -94.1               | 220.3               | 4571          | 2.783129110505291          | 4.063447619776126   | 0.0                        | 1.9885285082753748         | 3.97254483419385           | 3876044 | 0.00            |
| tolls_amount          | DOUBLE      | -80.0               | 180.0               | 1209          | 0.6156454441694807         | 2.3298540467986366  | 0.0                        | 0.0                        | 0.0                        | 3876044 | 0.00            |
| improvement_surcharge | DOUBLE      | -1.0                | 1.0                 | 4             | 0.9912023444522585         | 0.1261665735473098  | 1.0                        | 1.0                        | 1.0                        | 3876044 | 0.00            |
| total_amount          | DOUBLE      | -1801.0             | 10003.7             | 20339         | 32.13504304390094          | 23.941670933126836  | 18.20904197276952          | 25.265367569375854         | 37.521695514124296         | 3876044 | 0.00            |
| congestion_surcharge  | DOUBLE      | -2.5                | 2.75                | 5             | 2.287166219037537          | 0.7351315422279657  | 2.5                        | 2.5                        | 2.5                        | 3876044 | 30.71           |
| Airport_fee           | DOUBLE      | -2.0                | 27.0                | 8             | 0.1872442640109531         | 0.6128569845352653  | 0.0                        | 0.0                        | 0.0                        | 3876044 | 30.71           |
| cbd_congestion_fee    | DOUBLE      | -0.75               | 0.75                | 3             | 0.5633206176194079         | 0.3285599687478317  | 0.5588515399297224         | 0.75                       | 0.75                       | 3876044 | 0.00            |
| request_source        | VARCHAR     | A                   | HV0005              | 6             | NULL                       | NULL                | NULL                       | NULL                       | NULL                       | 3876044 | 69.30           |

