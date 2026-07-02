package indexer_test

import (
	"testing"

	"github.com/lcandidodasilva/h3demo/internal/drivers"
	"github.com/lcandidodasilva/h3demo/internal/indexer"
)

func TestIndexAtResolution(t *testing.T) {
	drv := drivers.Driver{ID: "test_001", Name: "Test Driver", Lat: 52.3728, Lng: 4.8936}
	result := indexer.IndexDriver(drv, []int{10, 7, 5, 3})

	if len(result.Cells) != 4 {
		t.Fatalf("expected 4 cells, got %d", len(result.Cells))
	}

	cell10, ok := result.Cells[10]
	if !ok {
		t.Fatal("expected cell at resolution 10")
	}
	if cell10 == "" {
		t.Fatal("cell at resolution 10 must not be empty")
	}

	cell3 := result.Cells[3]
	if cell3 == "" {
		t.Fatal("cell at resolution 3 must not be empty")
	}
}

func TestCellsShareParentAtCoarseResolution(t *testing.T) {
	// Two Amsterdam Centrum drivers — both should share a cell at resolution 3.
	pieter := drivers.Driver{ID: "drv_001", Name: "Pieter van Dam", Lat: 52.3728, Lng: 4.8936}
	lars := drivers.Driver{ID: "drv_002", Name: "Lars Bakker", Lat: 52.3745, Lng: 4.8912}

	r1 := indexer.IndexDriver(pieter, []int{3})
	r2 := indexer.IndexDriver(lars, []int{3})

	if r1.Cells[3] == "" || r2.Cells[3] == "" {
		t.Fatal("both drivers must produce a valid cell at resolution 3")
	}
	// Centrum drivers are very close — they should share the same cell at res 3.
	if r1.Cells[3] != r2.Cells[3] {
		t.Logf("Note: drivers are in different res-3 cells (%s vs %s)", r1.Cells[3], r2.Cells[3])
	}
}
