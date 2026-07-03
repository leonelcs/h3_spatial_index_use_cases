# H3 Spatial Index — Amsterdam Drivers Demo

A small demo of [Uber's H3](https://h3geo.org/) hierarchical hexagonal
geospatial indexing system, using 200 simulated ride-share drivers scattered
across Amsterdam neighborhoods.

H3 divides the Earth into hexagonal cells at 16 resolution levels — each
coarser resolution merges finer cells into larger hexagons, each with its own
64-bit cell ID. This project indexes driver GPS coordinates at four
resolutions and visualizes how drivers cluster together as resolution gets
coarser.

## How it works

1. **Go backend** (`cmd/h3demo`) — indexes all 200 drivers at resolutions
   `10, 7, 5, 3` (building → neighborhood → district → region level), prints
   a sample and cell-aggregation summary to the console, then writes the
   result to `data/h3index.json`.
2. **TypeScript/MapLibre frontend** (`frontend/`) — loads `h3index.json`,
   renders each resolution's H3 cells as colored hexagons on a map, with
   fill opacity and a count label showing how many drivers share a cell.
   Clicking a hexagon lists the drivers inside it.

## Project layout

```
cmd/h3demo/          CLI entry point — indexes drivers, writes data/h3index.json
internal/drivers/    Static list of ~200 simulated Amsterdam drivers
internal/indexer/    Converts lat/lng to H3 cell IDs at given resolutions
internal/store/      JSON (de)serialization of the index file
data/h3index.json    Generated output consumed by the frontend
frontend/            Vite + TypeScript + MapLibre GL map viewer
```

## Running it

**1. Generate the index:**

```bash
go run ./cmd/h3demo
```

This writes `data/h3index.json`.

**2. Run the frontend:**

```bash
cd frontend
npm install
npm run dev
```

Open http://localhost:5173, then use the resolution buttons to switch
between building/neighborhood/district/region level views and click any
hexagon to see which drivers are inside it.

## Tech stack

- Go 1.26, [`uber/h3-go`](https://github.com/uber/h3-go) for H3 indexing
- TypeScript, Vite, [`h3-js`](https://github.com/uber/h3-js), MapLibre GL for the map viewer

## Tests

```bash
go test ./...
```
