package main

import (
	"fmt"
	"io"
)

type Colour = Vec3

func NewColour(r, g, b float64) Colour {
	return Colour{
		e: []float64{r, g, b},
	}
}

func writeColour(out io.Writer, colour Colour) {

	r := LinearToGamma(colour.X())
	g := LinearToGamma(colour.Y())
	b := LinearToGamma(colour.Z())

	intensity := NewIntervalMinMax(0.000, 0.999)

	rbyte := int(255.999 * intensity.clamp(r))
	gbyte := int(255.999 * intensity.clamp(g))
	bbyte := int(255.999 * intensity.clamp(b))

	output := fmt.Sprintf("%d %d %d \n", rbyte, gbyte, bbyte)
	out.Write([]byte(output))
}
