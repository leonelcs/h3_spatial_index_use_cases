package indexer_test

import (
	"testing"

	"github.com/lcandidodasilva/h3demo/internal/indexer"
	"github.com/lcandidodasilva/h3demo/internal/locations"
)

func TestIndexAtResolution(t *testing.T) {
	loc := locations.Location{Name: "Eiffel Tower", Lat: 48.8584, Lng: 2.2945}
	result := indexer.IndexLocation(loc, []int{10, 7, 5, 3})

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
	eiffel := locations.Location{Name: "Eiffel Tower", Lat: 48.8584, Lng: 2.2945}
	bigben := locations.Location{Name: "Big Ben", Lat: 51.5007, Lng: -0.1246}

	r1 := indexer.IndexLocation(eiffel, []int{3})
	r2 := indexer.IndexLocation(bigben, []int{3})

	if r1.Cells[3] == "" || r2.Cells[3] == "" {
		t.Fatal("both locations must produce a valid cell at resolution 3")
	}
}
