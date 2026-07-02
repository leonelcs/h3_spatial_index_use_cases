package locations

// Location represents a named GPS coordinate.
type Location struct {
	Name string
	Lat  float64
	Lng  float64
}

// Samples holds 10 famous landmarks spread across different continents.
// Spread across continents so coarse H3 resolutions show visible aggregation.
var Samples = []Location{
	{Name: "Eiffel Tower", Lat: 48.8584, Lng: 2.2945},
	{Name: "Times Square", Lat: 40.7580, Lng: -73.9855},
	{Name: "Sydney Opera House", Lat: -33.8568, Lng: 151.2153},
	{Name: "Tokyo Tower", Lat: 35.6586, Lng: 139.7454},
	{Name: "Christ the Redeemer", Lat: -22.9519, Lng: -43.2105},
	{Name: "Big Ben", Lat: 51.5007, Lng: -0.1246},
	{Name: "Colosseum", Lat: 41.8902, Lng: 12.4922},
	{Name: "Burj Khalifa", Lat: 25.1972, Lng: 55.2744},
	{Name: "Machu Picchu", Lat: -13.1631, Lng: -72.5450},
	{Name: "Table Mountain", Lat: -33.9628, Lng: 18.4098},
}
