package main

import "math/rand"

func RandomDouble() float64 {
	return rand.Float64()
}

func RandomDoubleMinMax(min, max float64) float64 {
	return min + (max-min)*RandomDouble()
}
