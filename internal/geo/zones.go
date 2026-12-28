package geo

import (
	"strings"

	"github.com/ringsaturn/tzf/v2"
)

var zoneFinder = loadZoneFinder()

func loadZoneFinder() tzf.F {
	finder, err := tzf.NewEmbeddedFinder()
	if err != nil {
		panic(err)
	}
	return finder
}

// zoneAt returns the timezone observed at the coordinates, or "" at sea, where
// the map only has nautical zones.
func zoneAt(latitude, longitude float64) string {
	name := zoneFinder.GetTimezoneName(longitude, latitude)
	if strings.HasPrefix(name, "Etc/") {
		return ""
	}
	return name
}
