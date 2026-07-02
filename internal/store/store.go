package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// CellMap maps resolution string ("10", "7", etc.) to H3 cell ID.
type CellMap map[string]string

// DriverRecord is one entry in the JSON output.
type DriverRecord struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Lat   float64 `json:"lat"`
	Lng   float64 `json:"lng"`
	Cells CellMap `json:"cells"`
}

// Index is the root JSON structure written to disk.
type Index struct {
	ResolutionDescriptions map[string]string `json:"resolution_descriptions"`
	Drivers                []DriverRecord    `json:"drivers"`
}

// ResolutionDescriptions maps resolution numbers to human-readable descriptions.
// Shared between CLI printed output and the JSON file.
var ResolutionDescriptions = map[string]string{
	"3":  "~59km — city/region level",
	"5":  "~8.5km — district level",
	"7":  "~1.2km — neighborhood level",
	"10": "~15m — individual building level",
}

// Write serializes idx to a JSON file at path, creating parent dirs if needed.
func Write(path string, idx Index) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(idx); err != nil {
		return fmt.Errorf("encode JSON: %w", err)
	}
	return nil
}

// Read deserializes an Index from the JSON file at path.
func Read(path string) (Index, error) {
	f, err := os.Open(path)
	if err != nil {
		return Index{}, fmt.Errorf("open file: %w", err)
	}
	defer f.Close()

	var idx Index
	if err := json.NewDecoder(f).Decode(&idx); err != nil {
		return Index{}, fmt.Errorf("decode JSON: %w", err)
	}
	return idx, nil
}
