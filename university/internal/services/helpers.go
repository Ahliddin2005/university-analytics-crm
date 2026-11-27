package services

import (
	"fmt"
	"math"
)

func round(v float64, d int) float64 {
	p := math.Pow(10, float64(d))
	return math.Round(v*p) / p
}

func formatPeriod(year, sem int) string {
	return fmt.Sprintf("%d-S%d", year, sem)
}

func clamp(v, minV, maxV float64) float64 {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}
