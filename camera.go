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
	samplesPerPixel          int
	pixelSamplesScale        float64
	maxDepth                 int
}

// Could probably do with a buffio.Writer to buffer calls to stdout instead and reduce overhead
func (c *Camera) Render(world hittable, writer io.Writer) {
	fmt.Fprintf(writer, "P3\n%d %d\n255\n", c.imageWidth, c.imageHeight)

	for row := range c.imageHeight {
		log.Printf("Scanlines remaining: %d", c.imageHeight-row)
		for column := range c.imageWidth {
			pixelColour := NewColour(0, 0, 0)
			for range c.samplesPerPixel {
				r := c.getRay(column, row)
				pixelColour = pixelColour.Add(c.rayColour(&r, c.maxDepth, world))
			}
			writeColour(writer, pixelColour.Scale(c.pixelSamplesScale))
		}
	}

	log.Println("Done")
}

func NewCamera(aspectRatio float64, imageWidth, samplesPerPixel, maxDepth int) Camera {
	center := Point3{
		e: []float64{0, 0, 0},
	}

	imageHeight := int(float64(imageWidth) / aspectRatio)
	imageHeight = int(math.Max(1, float64(imageHeight)))

	pixelSamplesScale := 1.0 / float64(samplesPerPixel)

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
		imageWidth:        imageWidth,
		imageHeight:       imageHeight,
		aspectRatio:       aspectRatio,
		pixelDeltaU:       pixelDeltaU,
		PixelDeltaV:       pixelDeltaV,
		pixel00Loc:        pixel00Loc,
		center:            center,
		samplesPerPixel:   samplesPerPixel,
		pixelSamplesScale: pixelSamplesScale,
		maxDepth:          maxDepth,
	}
}

func (c *Camera) rayColour(r *Ray, depth int, world hittable) Colour {
	if depth <= 0 {
		return NewColour(0, 0, 0)
	}
	if rec, hit := world.Hit(*r, NewIntervalMinMax(0.001, positiveInf)); hit {
		if attenuation, scattered, done := rec.mat.scatter(r, *rec); done {
			col := c.rayColour(scattered, depth-1, world)
			return attenuation.Multiply(col)
		}
		return NewColour(0, 0, 0)
	}

	unitDir := r.dir.UnitVector()
	a := (unitDir.Y() + 1.0) * 0.5

	white := NewColour(1, 1, 1)
	blue := NewColour(0.5, 0.6, 1.0)

	whiteAspect := white.Scale(1.0 - a)
	blueAspect := blue.Scale(a)

	return whiteAspect.Add(blueAspect)
}

func (c *Camera) getRay(column, row int) Ray {
	offset := c.sampleSquare()

	xAddition := c.pixelDeltaU.Scale((float64(column) + offset.X()))
	yAddition := c.PixelDeltaV.Scale((float64(row) + offset.Y()))

	pixelSample := c.pixel00Loc.Add(xAddition)
	pixelSample = pixelSample.Add(yAddition)

	rayOrigin := c.center
	rayDirection := pixelSample.Subtract(rayOrigin)

	return Ray{
		origin: rayOrigin,
		dir:    rayDirection,
	}
}

func (c *Camera) sampleSquare() Vec3 {
	return Vec3{
		e: []float64{
			RandomDouble() - 0.5,
			RandomDouble() - 0.5,
			0,
		},
	}
}
