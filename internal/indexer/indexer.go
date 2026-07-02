package indexer

import (
	"github.com/lcandidodasilva/h3demo/internal/locations"
	h3 "github.com/uber/h3-go/v4"
)

// IndexedLocation holds a location with its H3 cell IDs at multiple resolutions.
type IndexedLocation struct {
	Location locations.Location
	// Cells maps resolution (int) to H3 cell ID string.
	Cells map[int]string
}

// IndexLocation computes the H3 cell for a GPS coordinate at each requested resolution.
func IndexLocation(loc locations.Location, resolutions []int) IndexedLocation {
	cells := make(map[int]string, len(resolutions))
	for _, res := range resolutions {
		cell, err := h3.LatLngToCell(h3.LatLng{Lat: loc.Lat, Lng: loc.Lng}, res)
		if err != nil {
			panic(err)
		}
		cells[res] = cell.String()
	}
	return IndexedLocation{Location: loc, Cells: cells}
}

// IndexAll indexes a slice of locations at all given resolutions.
func IndexAll(locs []locations.Location, resolutions []int) []IndexedLocation {
	result := make([]IndexedLocation, len(locs))
	for i, loc := range locs {
		result[i] = IndexLocation(loc, resolutions)
	}
	return result
}
