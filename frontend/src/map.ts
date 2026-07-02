import maplibregl from 'maplibre-gl'

// initMap creates and returns a MapLibre GL map centered on Amsterdam.
// Using OpenFreeMap liberty style — no API key required.
export function initMap(containerId: string): maplibregl.Map {
  const map = new maplibregl.Map({
    container: containerId,
    style: 'https://tiles.openfreemap.org/styles/liberty',
    center: [4.9041, 52.3676],
    zoom: 11,
  })

  map.addControl(new maplibregl.NavigationControl(), 'top-right')
  return map
}
