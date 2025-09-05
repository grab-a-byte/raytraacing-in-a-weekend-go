package main

import (
	"fmt"
	"io"
	"log"
	"math"
	"os"
)

var f64Inf = math.Inf(1)

func main() {
	//Image calcuations
	aspect_ratio := 16.0 / 9.0
	image_width := 400
	image_height := int(float64(image_width) / aspect_ratio)
	image_height = int(math.Max(1, float64(image_height)))

	//World
	world := HittableList{}
	world.add(NewSphere(Point3{e: []float64{0, 0, -1}}, 0.5))
	world.add(NewSphere(Point3{e: []float64{0, -100.5, -1}}, 100))

	// Camera
	focal_length := 1.0
	viewport_height := 2.0
	viewport_width := viewport_height * (float64(image_width) / float64(image_height))
	camera_center := Point3{
		e: []float64{0, 0, 0},
	}

	viewport_u := Vec3{
		e: []float64{viewport_width, 0, 0},
	}

	viewport_v := Vec3{
		e: []float64{0, -viewport_height, 0},
	}

	//Calculate deltas
	pixel_delta_u := viewport_u.Divide(float64(image_width))
	pixel_delta_v := viewport_v.Divide(float64(image_height))

	//Calculate location of the upper left pixel
	viewport_upper_left := camera_center.Subtract(Vec3{
		e: []float64{0, 0, focal_length},
	})

	viewport_upper_left = viewport_upper_left.Subtract(viewport_u.Divide(2.0))
	viewport_upper_left = viewport_upper_left.Subtract(viewport_v.Divide(2.0))

	additive := pixel_delta_u.Add(pixel_delta_v)
	pixel00_loc := viewport_upper_left.Add(additive.Scale(0.5))

	//Render
	var writer io.Writer = os.Stdout

	fmt.Fprintf(writer, "P3\n%d %d\n255\n", image_width, image_height)

	for j := range image_height {
		log.Printf("Scanlines remaining: %d", image_height-j)
		for i := range image_width {
			scaledU := pixel_delta_u.Scale(float64(i))
			scaledV := pixel_delta_v.Scale(float64(j))
			pixel_centre := pixel00_loc.Add(scaledU)
			pixel_centre = pixel_centre.Add(scaledV)

			ray_direction := pixel_centre.Subtract(camera_center)
			r := Ray{
				origin: camera_center,
				dir:    ray_direction,
			}

			pixelColour := rayColour(r, &world)

			writeColour(writer, pixelColour)
		}
	}

	log.Println("Done")
}

func rayColour(r Ray, world hittable) Colour {
	rec, hit := world.Hit(r, 0, f64Inf)
	if hit {
		c := rec.normal.Add(Colour{[]float64{1, 1, 1}})
		return c.Scale(0.5)
	}

	unit_dir := r.dir.UnitVector()
	a := 0.5 * (unit_dir.Y() + 1)

	white := Colour{e: []float64{1, 1, 1}}
	blue := Colour{e: []float64{0.5, 0.7, 1}}

	whiteAspect := white.Scale(1.0 - a)
	blueAspect := blue.Scale(a)

	return whiteAspect.Add(blueAspect)
}
