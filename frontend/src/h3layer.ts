import maplibregl from 'maplibre-gl'
import { cellToBoundary } from 'h3-js'
import type { CellGroup, LocationRecord } from './types'

// One fill color per resolution level.
const RESOLUTION_COLORS: Record<number, string> = {
  3: '#e74c3c',
  5: '#f39c12',
  7: '#27ae60',
  10: '#4a90d9',
}

const SOURCE_ID = 'h3-cells'
const FILL_LAYER_ID = 'h3-fill'
const OUTLINE_LAYER_ID = 'h3-outline'

// buildCellGroups groups locations by their shared H3 cell at a given resolution.
// This is where aggregation becomes visible: two locations with the same cell ID
// at a coarse resolution are inside the same hexagon.
export function buildCellGroups(locations: LocationRecord[], resolution: number): CellGroup[] {
  const map = new Map<string, LocationRecord[]>()
  for (const loc of locations) {
    const cellId = loc.cells[String(resolution)]
    if (!cellId) continue
    const existing = map.get(cellId) ?? []
    existing.push(loc)
    map.set(cellId, existing)
  }
  return Array.from(map.entries()).map(([cellId, locs]) => ({
    cellId,
    resolution,
    locations: locs,
  }))
}

// cellGroupsToGeoJSON converts CellGroups into a GeoJSON FeatureCollection.
// h3-js cellToBoundary returns [lat, lng] pairs — MapLibre needs [lng, lat].
function cellGroupsToGeoJSON(groups: CellGroup[]): GeoJSON.FeatureCollection {
  return {
    type: 'FeatureCollection',
    features: groups.map((group) => {
      const boundary = cellToBoundary(group.cellId)
      // Close the polygon ring by repeating the first coordinate at the end
      const ring = [...boundary.map(([lat, lng]) => [lng, lat] as [number, number])]
      ring.push(ring[0])
      return {
        type: 'Feature',
        geometry: {
          type: 'Polygon',
          coordinates: [ring],
        },
        properties: {
          cellId: group.cellId,
          resolution: group.resolution,
          locationNames: group.locations.map((l) => l.name).join(', '),
          count: group.locations.length,
        },
      } satisfies GeoJSON.Feature
    }),
  }
}

// renderCells replaces the current H3 hexagon layer with cells for the given resolution.
// Old layers and source are removed before adding new ones to avoid conflicts.
export function renderCells(
  map: maplibregl.Map,
  locations: LocationRecord[],
  resolution: number,
  onCellClick: (cellId: string, locationNames: string[]) => void,
): void {
  const groups = buildCellGroups(locations, resolution)
  const geojson = cellGroupsToGeoJSON(groups)
  const color = RESOLUTION_COLORS[resolution] ?? '#4a90d9'

  // Remove existing layers and source before re-adding
  if (map.getLayer(OUTLINE_LAYER_ID)) map.removeLayer(OUTLINE_LAYER_ID)
  if (map.getLayer(FILL_LAYER_ID)) map.removeLayer(FILL_LAYER_ID)
  if (map.getSource(SOURCE_ID)) map.removeSource(SOURCE_ID)

  map.addSource(SOURCE_ID, { type: 'geojson', data: geojson })

  map.addLayer({
    id: FILL_LAYER_ID,
    type: 'fill',
    source: SOURCE_ID,
    paint: {
      'fill-color': color,
      'fill-opacity': 0.35,
    },
  })

  map.addLayer({
    id: OUTLINE_LAYER_ID,
    type: 'line',
    source: SOURCE_ID,
    paint: {
      'line-color': color,
      'line-width': 1.5,
      'line-opacity': 0.8,
    },
  })

  map.on('mouseenter', FILL_LAYER_ID, () => {
    map.getCanvas().style.cursor = 'pointer'
  })
  map.on('mouseleave', FILL_LAYER_ID, () => {
    map.getCanvas().style.cursor = ''
  })

  map.on('click', FILL_LAYER_ID, (e) => {
    if (!e.features || e.features.length === 0) return
    const props = e.features[0].properties as { cellId: string; locationNames: string }
    onCellClick(props.cellId, props.locationNames.split(', '))
  })
}
