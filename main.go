package main

import (
	"os"
)

func main() {
	matGround := Lambertian{NewColour(0.8, 0.8, 0)}
	matCentre := Lambertian{NewColour(0.1, 0.2, 0.5)}
	matLeft := Metal{NewColour(0.8, 0.8, 0.8)}
	matRight := Metal{NewColour(0.8, 0.6, 0.2)}

	world := HittableList{}
	world.add(NewSphere(Point3{e: []float64{0, -100.5, -1}}, 100, matGround))
	world.add(NewSphere(Point3{e: []float64{0, 0, -1.2}}, 0.5, matCentre))
	world.add(NewSphere(Point3{e: []float64{-1, 0, -1}}, 0.5, matLeft))
	world.add(NewSphere(Point3{e: []float64{1, 0, -1}}, 0.5, matRight))

	cam := NewCamera(16.0/9.0, 400, 100, 50)
	cam.Render(&world, os.Stdout)
}
