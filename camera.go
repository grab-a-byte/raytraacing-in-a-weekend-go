package main

import (
	"fmt"
	"io"
	"log"
	"math"
)

type Camera struct {
	aspectRatio              float64
	imageWidth, imageHeight  int
	center, pixel00Loc       Vec3
	pixelDeltaU, PixelDeltaV Vec3
}

// Could probably do with a buffio.Writer to buffer calls to stdout instead and reduce overhead
func (c *Camera) Render(world hittable, writer io.Writer) {
	fmt.Fprintf(writer, "P3\n%d %d\n255\n", c.imageWidth, c.imageHeight)

	for j := range c.imageHeight {
		log.Printf("Scanlines remaining: %d", c.imageHeight-j)
		for i := range c.imageWidth {
			scaledU := c.pixelDeltaU.Scale(float64(i))
			scaledV := c.PixelDeltaV.Scale(float64(j))
			pixelCentre := c.pixel00Loc.Add(scaledU)
			pixelCentre = pixelCentre.Add(scaledV)

			ray_direction := pixelCentre.Subtract(c.center)
			r := Ray{
				origin: c.center,
				dir:    ray_direction,
			}

			pixelColour := c.rayColour(&r, world)

			writeColour(writer, pixelColour)
		}
	}

	log.Println("Done")
}

func NewCamera(aspectRatio float64, imageWidth int) Camera {
	center := Point3{
		e: []float64{0, 0, 0},
	}

	imageHeight := int(float64(imageWidth) / aspectRatio)
	imageHeight = int(math.Max(1, float64(imageHeight)))

	focalLength := 1.0
	viewportHeight := 2.0
	viewportWidth := viewportHeight * (float64(imageWidth) / float64(imageHeight))

	viewportU := Vec3{
		e: []float64{viewportWidth, 0, 0},
	}

	viewportV := Vec3{
		e: []float64{0, -viewportHeight, 0},
	}

	pixelDeltaU := viewportU.Divide(float64(imageWidth))
	pixelDeltaV := viewportV.Divide(float64(imageHeight))

	viewportUpperLeft := center.Subtract(Vec3{
		e: []float64{0, 0, focalLength},
	})

	viewportUpperLeft = viewportUpperLeft.Subtract(viewportU.Divide(2.0))
	viewportUpperLeft = viewportUpperLeft.Subtract(viewportV.Divide(2.0))

	additive := pixelDeltaU.Add(pixelDeltaV)
	pixel00Loc := viewportUpperLeft.Add(additive.Scale(0.5))

	return Camera{
		imageWidth:  imageWidth,
		imageHeight: imageHeight,
		aspectRatio: aspectRatio,
		pixelDeltaU: pixelDeltaU,
		PixelDeltaV: pixelDeltaV,
		pixel00Loc:  pixel00Loc,
		center:      center,
	}
}

func (c *Camera) rayColour(r *Ray, world hittable) Colour {
	if rec, hit := world.Hit(*r, NewIntervalMinMax(0, positiveInf)); hit {
		ret := rec.normal.Add(NewColour(1, 1, 1))
		return ret.Scale(0.5)
	}

	unitDir := r.dir.UnitVector()
	a := (unitDir.Y() + 1.0) * 0.5

	white := NewColour(1, 1, 1)
	blue := NewColour(0.5, 0.6, 1.0)

	whiteAspect := white.Scale(1.0 - a)
	blueAspect := blue.Scale(a)

	return whiteAspect.Add(blueAspect)
}
