package main

import (
	"os"
)

func main() {
	world := HittableList{}
	world.add(NewSphere(Point3{e: []float64{0, 0, -1}}, 0.5))
	world.add(NewSphere(Point3{e: []float64{0, -100.5, -1}}, 100))

	cam := NewCamera(16.0/9.0, 400, 100, 50)
	cam.Render(&world, os.Stdout)
}
