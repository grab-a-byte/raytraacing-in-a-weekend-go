package main

import (
	"fmt"
	"io"
)

type Colour = Vec3

func writeColour(out io.Writer, colour Colour) {
	rbyte := int(255.999 * colour.X())
	gbyte := int(255.999 * colour.Y())
	bbyte := int(255.999 * colour.Z())

	output := fmt.Sprintf("%d %d %d \n", rbyte, gbyte, bbyte)
	out.Write([]byte(output))
}
