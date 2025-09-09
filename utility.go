package main

import (
	"math"
	"math/rand"
)

func RandomDouble() float64 {
	return rand.Float64()
}

func RandomDoubleMinMax(min, max float64) float64 {
	return min + (max-min)*RandomDouble()
}

func LinearToGamma(linearComponent float64) float64 {
	if linearComponent > 0 {
		return math.Sqrt(linearComponent)
	}
	return 0
}
