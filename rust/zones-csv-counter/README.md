# zones-csv-counter
A simple utility written in **Rust** to count the number of lines the [Taxi Zone Lookup Table](https://d37ci6vzurychx.cloudfront.net/misc/taxi_zone_lookup.csv).

## Instructions

### Pre-requisities
- **Build**: The current version of the utility was built using `rustc 1.100.0 (0ef1bc386 2026-11-09)`. It is recommended that a version of the compiler and runtime of the same or higher version be installed on the target machine.
- **Running**: The binary executable compiled for the target machine should be copied to the machine.

### Building
```bash
cargo build --release --manifest-path nyc-tlc-sql/rust/zones-csv-counter/Cargo.toml
```

### Running

### Usage


```bash
$ ./zones-csv-counter --help
Usage: zones-csv-counter [OPTIONS] <FILE>

Arguments:
  <FILE>  

Options:
  -i, --include-header  
  -h, --help            Print help
  -V, --version         Print version

$ ./zones-csv-counter /workspaces/nyc-tlc-sql/data/taxi_zone_lookup.csv 

File: /workspaces/nyc-tlc-sql/data/taxi_zone_lookup.csv
Rows: 265

$ ./zones-csv-counter /workspaces/nyc-tlc-sql/data/taxi_zone_lookup.csv -i

File: /workspaces/nyc-tlc-sql/data/taxi_zone_lookup.csv
Rows: 266
``` 

### In Development
```bash
# Count data rows (excludes header)
cargo run --manifest-path nyc-tlc-sql/rust/zones-csv-counter/Cargo.toml -- path/to/data.csv

# Include the header row
cargo run --manifest-path nyc-tlc-sql/rust/zones-csv-counter/Cargo.toml -- path/to/data.csv --include-header

# See the auto-generated help menu
cargo run --manifest-path nyc-tlc-sql/rust/zones-csv-counter/Cargo.toml -- --help
```

