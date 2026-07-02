package indexer

import (
	"github.com/lcandidodasilva/h3demo/internal/drivers"
	h3 "github.com/uber/h3-go/v4"
)

// IndexedDriver holds a driver with its H3 cell IDs at multiple resolutions.
type IndexedDriver struct {
	Driver drivers.Driver
	// Cells maps resolution (int) to H3 cell ID string.
	Cells map[int]string
}

// IndexDriver computes the H3 cell for a GPS coordinate at each requested resolution.
func IndexDriver(drv drivers.Driver, resolutions []int) IndexedDriver {
	cells := make(map[int]string, len(resolutions))
	for _, res := range resolutions {
		cell, err := h3.LatLngToCell(h3.LatLng{Lat: drv.Lat, Lng: drv.Lng}, res)
		if err != nil {
			panic(err)
		}
		cells[res] = cell.String()
	}
	return IndexedDriver{Driver: drv, Cells: cells}
}

// IndexAll indexes a slice of drivers at all given resolutions.
func IndexAll(drvs []drivers.Driver, resolutions []int) []IndexedDriver {
	result := make([]IndexedDriver, len(drvs))
	for i, drv := range drvs {
		result[i] = IndexDriver(drv, resolutions)
	}
	return result
}
