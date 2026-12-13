package mapper

import (
	"encoding/csv"
	"io"
	"log"
	"os"
	"strconv"
)

// A generic set type
type Set[T comparable] map[T]struct{}

func (s Set[T]) Add(v T) {
	s[v] = struct{}{}
}

func (s Set[T]) Contains(v T) bool {
	_, ok := s[v]
	return ok
}

type TaxiZone struct {
	LocationID   uint8
	Borough      string
	Zone         string
	service_zone string
}

func GetBoroughZoneCountMap(filePath string) (map[string]int, error) {

	// Open the CSV file for reading
	file, err := os.Open(filePath)
	if err != nil {
		log.Fatalf("Failed to open file: %v\n", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Skip the header row
	if _, err := reader.Read(); err != nil {
		log.Fatalf("failed to read header: %v\n", err)
	}

	var taxiZone TaxiZone

	// A map of Boroughs against their zones
	boroughZoneMap := make(map[string]Set[string])

	for {
		row, err := reader.Read()
		if err == io.EOF {
			// End of file reached
			break
		}

		// Convert only zone id as all others are already strings
		id, err := strconv.Atoi(row[0])
		if err != nil {
			log.Fatalf("Invalid ID %q: %v", row[0], err)
		}
		taxiZone = TaxiZone{LocationID: uint8(id), Borough: row[1], Zone: row[2], service_zone: row[3]}

		if _, exists := boroughZoneMap[taxiZone.Borough]; exists {
			boroughZoneMap[taxiZone.Borough].Add(taxiZone.Zone)
		} else {
			// If the Borough does not exist in the map, initialize it and add Zone
			boroughZoneMap[taxiZone.Borough] = make(Set[string])
			boroughZoneMap[taxiZone.Borough].Add(taxiZone.Zone)
		}
	}

	// A map of Boroughs against their zones
	boroughZoneCountMap := make(map[string]int)

	// fmt.Println("Printing the list of Boroughs with their Zones")
	zoneCount := 0
	boroughCount := 0
	for boroughs, zones := range boroughZoneMap {
		// fmt.Printf("Borough = %v : Number of Zones = %d\n", boroughs, len(zones))
		boroughZoneCountMap[boroughs] = len(zones)
		zoneCount += len(zones)
		boroughCount++
	}
	// fmt.Printf("Total number of Boroughs = %d\n", boroughCount)
	// fmt.Printf("Total number of Zones = %d\n", zoneCount)

	return boroughZoneCountMap, nil
}
