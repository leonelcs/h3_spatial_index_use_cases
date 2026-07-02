// Mirrors the Go store.Index JSON structure exactly.

export interface LocationRecord {
  name: string
  lat: number
  lng: number
  cells: Record<string, string> // key = resolution string ("3","5","7","10"), value = H3 cell ID
}

export interface H3Index {
  resolution_descriptions: Record<string, string>
  locations: LocationRecord[]
}

// CellGroup groups locations that share the same H3 cell at a given resolution.
export interface CellGroup {
  cellId: string
  resolution: number
  locations: LocationRecord[]
}
