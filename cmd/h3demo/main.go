package main

import (
	"fmt"
	"strconv"

	"github.com/lcandidodasilva/h3demo/internal/indexer"
	"github.com/lcandidodasilva/h3demo/internal/locations"
	"github.com/lcandidodasilva/h3demo/internal/store"
)

const outputPath = "data/h3index.json"

var resolutions = []int{10, 7, 5, 3}

// resolutionLabel maps each resolution to a short human label for CLI output.
var resolutionLabel = map[int]string{
	10: "~15m   — building level",
	7:  "~1.2km — neighborhood",
	5:  "~8.5km — district",
	3:  "~59km  — region",
}

func main() {
	fmt.Println("┌─────────────────────────────────────────────────────────────┐")
	fmt.Println("│              H3 Spatial Index — Learning Demo               │")
	fmt.Println("└─────────────────────────────────────────────────────────────┘")
	fmt.Println()
	fmt.Println("H3 is Uber's hierarchical hexagonal geospatial indexing system.")
	fmt.Println("It divides the Earth into hexagonal cells at 16 resolution levels.")
	fmt.Println("Each cell has a unique 64-bit ID. Coarser resolutions = larger cells.")
	fmt.Println()
	fmt.Printf("[Step 1] Indexing %d GPS locations at resolution 10 (~15m precision)\n\n", len(locations.Samples))

	indexed := indexer.IndexAll(locations.Samples, resolutions)

	for _, il := range indexed {
		fmt.Printf("  %-30s (%.4f, %.4f)\n", il.Location.Name, il.Location.Lat, il.Location.Lng)
		for _, res := range resolutions {
			fmt.Printf("    → Cell [res %2d]: %-20s  %s\n",
				res, il.Cells[res], resolutionLabel[res])
		}
		fmt.Println()
	}

	fmt.Println("[Step 2] Detecting aggregation — locations sharing the same cell")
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
	fmt.Printf("  %d locations × %d resolutions = %d cells total\n\n",
		len(indexed), len(resolutions), len(indexed)*len(resolutions))
	fmt.Println("  ✓ Open frontend/ and run: npm install && npm run dev")
	fmt.Println("  ✓ Then visit http://localhost:5173 to see the map")
}

// printAggregation scans all resolutions and prints cells shared by 2+ locations.
func printAggregation(indexed []indexer.IndexedLocation) {
	for _, res := range resolutions {
		cellToNames := make(map[string][]string)
		for _, il := range indexed {
			cell := il.Cells[res]
			cellToNames[cell] = append(cellToNames[cell], il.Location.Name)
		}
		for cell, names := range cellToNames {
			if len(names) > 1 {
				fmt.Printf("  Resolution %d — cell %s contains %d locations:\n", res, cell, len(names))
				for _, n := range names {
					fmt.Printf("    • %s\n", n)
				}
				fmt.Printf("  → At res %d (%s), these locations collapse into ONE hexagon.\n", res, resolutionLabel[res])
				fmt.Printf("    This is H3's aggregation power: proximity becomes shared identity.\n\n")
			}
		}
	}
}

// buildIndex converts indexed locations into the JSON-serializable store.Index.
func buildIndex(indexed []indexer.IndexedLocation) store.Index {
	records := make([]store.LocationRecord, len(indexed))
	for i, il := range indexed {
		cells := make(store.CellMap, len(resolutions))
		for _, res := range resolutions {
			cells[strconv.Itoa(res)] = il.Cells[res]
		}
		records[i] = store.LocationRecord{
			Name:  il.Location.Name,
			Lat:   il.Location.Lat,
			Lng:   il.Location.Lng,
			Cells: cells,
		}
	}
	return store.Index{
		ResolutionDescriptions: store.ResolutionDescriptions,
		Locations:              records,
	}
}
