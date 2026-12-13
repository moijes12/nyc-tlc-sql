package main

import (
	"log"
	"os"

	"github.com/moijes12/nyc-tlc-sql/go/boroughzonemapper/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		log.Fatalf("Error Occurred during launch : %v", err)
		os.Exit(1)
	}
}
