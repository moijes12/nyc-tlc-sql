# boroughzonemapper

A simple `go` utility to read the NYC Taxi Zone Lookup CSV and print the list of Boroughs with the number of zones in them

## Pre-requisite to building and installing
The `go` compiler and runtime (minimum version 1.27) should be installed. The current version of `boroughzonemapper` was built using version `1.27.4`.

## How to install
```bash
# From inside the local repo directory
cd nyc-tlc-sql/go/boroughzonemapper
go install ./cmd/boroughzonemapper

# Or remotely from GitHub repo
go install github.com/nyc-tlc-sql/go/boroughzonemapper
```

## How to build
A pre-requisite to building the tool locally in
```bash
# From inside the local repo directory
go build ./cmd/boroughzonemapper
```

## How to run
The `boroughzonemapper` can be run as below after the tool has been installed or if an executable compatible with the local OS has been downloaded.
```bash
Usage:
  boroughzonemapper <file.csv> [flags]

Flags:
  -h, --help[=true|false]   help for boroughzonemapper
  -s, --sort[=true|false]   Sort output by highest count
```

Examples of successful runs are as below:
```bash
# Default run with no sorting
$ boroughzonemapper /workspaces/nyc-tlc-sql/data/taxi_zone_lookup.csv 
 Summary: /workspaces/nyc-tlc-sql/data/taxi_zone_lookup.csv 
                                                            
╭───────────────┬────────────╮
│ BOROUGH       │ ZONE COUNT │
├───────────────┼────────────┤
│ Bronx         │ 43         │
│ Brooklyn      │ 61         │
│ EWR           │ 1          │
│ Manhattan     │ 67         │
│ N/A           │ 1          │
│ Queens        │ 68         │
│ Staten Island │ 20         │
│ Unknown       │ 1          │
╰───────────────┴────────────╯
Total rows counted: 262

# Print results sorted in descending order of zone count
$ boroughzonemapper /workspaces/nyc-tlc-sql/data/taxi_zone_lookup.csv --sort=true
 Summary: /workspaces/nyc-tlc-sql/data/taxi_zone_lookup.csv 
                                                            
╭───────────────┬────────────╮
│ BOROUGH       │ ZONE COUNT │
├───────────────┼────────────┤
│ Queens        │ 68         │
│ Manhattan     │ 67         │
│ Brooklyn      │ 61         │
│ Bronx         │ 43         │
│ Staten Island │ 20         │
│ N/A           │ 1          │
│ EWR           │ 1          │
│ Unknown       │ 1          │
╰───────────────┴────────────╯
Total rows counted: 262
```


