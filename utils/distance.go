package utils

import "math"

func HaversineDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKM = 6371

	dLat := toRadians(lat2 - lat1)
	dLng := toRadians(lng2 - lng1)
	lat1Rad := toRadians(lat1)
	lat2Rad := toRadians(lat2)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKM * c
}

func RoundDistance(distance float64) float64 {
	return math.Round(distance*100) / 100
}

func toRadians(value float64) float64 {
	return value * math.Pi / 180
}
