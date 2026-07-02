import maplibregl from 'maplibre-gl'
import { cellToBoundary, cellToLatLng } from 'h3-js'
import type { CellGroup, DriverRecord } from './types'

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
const LABEL_LAYER_ID = 'h3-labels'
const LABEL_SOURCE_ID = 'h3-centroids'

// buildCellGroups groups drivers by their shared H3 cell at a given resolution.
// This is where aggregation becomes visible: two drivers with the same cell ID
// at a coarse resolution are inside the same hexagon.
export function buildCellGroups(drivers: DriverRecord[], resolution: number): CellGroup[] {
  const map = new Map<string, DriverRecord[]>()
  for (const drv of drivers) {
    const cellId = drv.cells[String(resolution)]
    if (!cellId) continue
    const existing = map.get(cellId) ?? []
    existing.push(drv)
    map.set(cellId, existing)
  }
  return Array.from(map.entries()).map(([cellId, drvs]) => ({
    cellId,
    resolution,
    drivers: drvs,
  }))
}

// cellGroupsToGeoJSON converts CellGroups into a GeoJSON FeatureCollection.
// h3-js cellToBoundary returns [lat, lng] pairs — MapLibre needs [lng, lat].
function cellGroupsToGeoJSON(groups: CellGroup[], maxCount: number): GeoJSON.FeatureCollection {
  return {
    type: 'FeatureCollection',
    features: groups.map((group) => {
      const boundary = cellToBoundary(group.cellId)
      // Close the polygon ring by repeating the first coordinate at the end
      const ring = [...boundary.map(([lat, lng]) => [lng, lat] as [number, number])]
      ring.push(ring[0])
      const intensity = maxCount > 0 ? group.drivers.length / maxCount : 0
      return {
        type: 'Feature',
        geometry: {
          type: 'Polygon',
          coordinates: [ring],
        },
        properties: {
          cellId: group.cellId,
          resolution: group.resolution,
          count: group.drivers.length,
          intensity,
          driverNames: group.drivers.map((d) => d.name).join('||'),
          driverIds: group.drivers.map((d) => d.id).join(','),
        },
      } satisfies GeoJSON.Feature
    }),
  }
}

// centroidsToGeoJSON builds point features at H3 cell centers for count labels.
function centroidsToGeoJSON(groups: CellGroup[]): GeoJSON.FeatureCollection {
  return {
    type: 'FeatureCollection',
    features: groups.map((group) => {
      const [lat, lng] = cellToLatLng(group.cellId)
      return {
        type: 'Feature',
        geometry: { type: 'Point', coordinates: [lng, lat] },
        properties: { count: group.drivers.length },
      } satisfies GeoJSON.Feature
    }),
  }
}

// renderCells replaces the current H3 hexagon layer with cells for the given resolution.
// Fill opacity is driven by driver count (intensity) — busier cells appear darker.
// A symbol layer renders the driver count at each cell's center.
export function renderCells(
  map: maplibregl.Map,
  drivers: DriverRecord[],
  resolution: number,
  onCellClick: (cellId: string, count: number, driverNames: string[]) => void,
): void {
  const groups = buildCellGroups(drivers, resolution)
  const maxCount = Math.max(...groups.map((g) => g.drivers.length), 1)
  const geojson = cellGroupsToGeoJSON(groups, maxCount)
  const centroids = centroidsToGeoJSON(groups)
  const color = RESOLUTION_COLORS[resolution] ?? '#4a90d9'

  // Remove existing layers and source before re-adding
  if (map.getLayer(LABEL_LAYER_ID)) map.removeLayer(LABEL_LAYER_ID)
  if (map.getLayer(OUTLINE_LAYER_ID)) map.removeLayer(OUTLINE_LAYER_ID)
  if (map.getLayer(FILL_LAYER_ID)) map.removeLayer(FILL_LAYER_ID)
  if (map.getSource(SOURCE_ID)) map.removeSource(SOURCE_ID)
  if (map.getSource(LABEL_SOURCE_ID)) map.removeSource(LABEL_SOURCE_ID)

  map.addSource(SOURCE_ID, { type: 'geojson', data: geojson })
  map.addSource(LABEL_SOURCE_ID, { type: 'geojson', data: centroids })

  map.addLayer({
    id: FILL_LAYER_ID,
    type: 'fill',
    source: SOURCE_ID,
    paint: {
      'fill-color': color,
      // Intensity-based opacity: sparse cells are faint, dense cells are solid.
      'fill-opacity': ['interpolate', ['linear'], ['get', 'intensity'], 0, 0.15, 1, 0.75],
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

  map.addLayer({
    id: LABEL_LAYER_ID,
    type: 'symbol',
    source: LABEL_SOURCE_ID,
    layout: {
      'text-field': ['to-string', ['get', 'count']],
      'text-size': 13,
      'text-font': ['Open Sans Bold', 'Arial Unicode MS Bold'],
      'text-anchor': 'center',
    },
    paint: {
      'text-color': '#ffffff',
      'text-halo-color': '#000000',
      'text-halo-width': 1.5,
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
    const props = e.features[0].properties as {
      cellId: string
      count: number
      driverNames: string
    }
    onCellClick(props.cellId, props.count, props.driverNames.split('||'))
  })
}
