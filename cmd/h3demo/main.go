package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lcandidodasilva/h3demo/internal/drivers"
	"github.com/lcandidodasilva/h3demo/internal/indexer"
	"github.com/lcandidodasilva/h3demo/internal/store"
)

const outputPath = "data/h3index.json"

var resolutions = []int{10, 7, 5, 3}

var resolutionLabel = map[int]string{
	10: "~15m   — building level",
	7:  "~1.2km — neighborhood",
	5:  "~8.5km — district",
	3:  "~59km  — region",
}

func main() {
	fmt.Println("┌─────────────────────────────────────────────────────────────┐")
	fmt.Println("│              H3 Spatial Index — Amsterdam Drivers           │")
	fmt.Println("└─────────────────────────────────────────────────────────────┘")
	fmt.Println()
	fmt.Println("H3 is Uber's hierarchical hexagonal geospatial indexing system.")
	fmt.Println("It divides the Earth into hexagonal cells at 16 resolution levels.")
	fmt.Println("Each cell has a unique 64-bit ID. Coarser resolutions = larger cells.")
	fmt.Println()
	fmt.Printf("[Step 1] Indexing %d Amsterdam drivers at resolutions 10, 7, 5, 3\n\n", len(drivers.Amsterdam))

	indexed := indexer.IndexAll(drivers.Amsterdam, resolutions)

	// Print first 5 drivers as sample
	fmt.Println("  Sample (first 5 drivers):")
	for _, id := range indexed[:5] {
		fmt.Printf("  %-30s (%.4f, %.4f)\n", id.Driver.Name, id.Driver.Lat, id.Driver.Lng)
		for _, res := range resolutions {
			fmt.Printf("    → Cell [res %2d]: %-20s  %s\n",
				res, id.Cells[res], resolutionLabel[res])
		}
		fmt.Println()
	}

	fmt.Printf("  ... and %d more drivers indexed.\n\n", len(indexed)-5)

	fmt.Println("[Step 2] Aggregation — drivers sharing the same cell per resolution")
	fmt.Println()
	printAggregation(indexed)

	fmt.Println("[Step 3] Writing index to disk")
	fmt.Println()

	idx := buildIndex(indexed)
	if err := store.Write(outputPath, idx); err != nil {
		fmt.Printf("  ERROR: %v\n", err)
		return
	}

	fmt.Printf("  Wrote %s\n", outputPath)
	fmt.Printf("  %d drivers × %d resolutions = %d cells total\n\n",
		len(indexed), len(resolutions), len(indexed)*len(resolutions))
	fmt.Println("  ✓ Open frontend/ and run: npm install && npm run dev")
	fmt.Println("  ✓ Then visit http://localhost:5173 to see the map")
}

// printAggregation scans all resolutions and prints cells shared by 2+ drivers.
func printAggregation(indexed []indexer.IndexedDriver) {
	for _, res := range resolutions {
		cellToNames := make(map[string][]string)
		for _, id := range indexed {
			cell := id.Cells[res]
			cellToNames[cell] = append(cellToNames[cell], id.Driver.Name)
		}

		fmt.Printf("  Resolution %d (%s):\n", res, resolutionLabel[res])
		printed := 0
		for cell, names := range cellToNames {
			if len(names) < 2 {
				continue
			}
			if printed >= 3 {
				fmt.Printf("    ... and more cells with multiple drivers\n")
				break
			}
			preview := names
			suffix := ""
			if len(names) > 4 {
				preview = names[:4]
				suffix = fmt.Sprintf(" (+%d more)", len(names)-4)
			}
			fmt.Printf("    Cell %s — %d drivers: %s%s\n",
				cell, len(names), strings.Join(preview, ", "), suffix)
			printed++
		}
		if printed == 0 {
			fmt.Println("    (no cells shared at this resolution)")
		}
		fmt.Println()
	}
}

// buildIndex converts indexed drivers into the JSON-serializable store.Index.
func buildIndex(indexed []indexer.IndexedDriver) store.Index {
	records := make([]store.DriverRecord, len(indexed))
	for i, id := range indexed {
		cells := make(store.CellMap, len(resolutions))
		for _, res := range resolutions {
			cells[strconv.Itoa(res)] = id.Cells[res]
		}
		records[i] = store.DriverRecord{
			ID:    id.Driver.ID,
			Name:  id.Driver.Name,
			Lat:   id.Driver.Lat,
			Lng:   id.Driver.Lng,
			Cells: cells,
		}
	}
	return store.Index{
		ResolutionDescriptions: store.ResolutionDescriptions,
		Drivers:                records,
	}
}
