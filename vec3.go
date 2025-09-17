package main

import (
	"fmt"
	"math"
)

type Vec3 struct {
	e []float64
}

type Point3 = Vec3

func (v *Vec3) X() float64 {
	return v.e[0]
}

func (v *Vec3) Y() float64 {
	return v.e[1]
}

func (v *Vec3) Z() float64 {
	return v.e[2]
}

func (v *Vec3) Negate() Vec3 {
	return Vec3{
		[]float64{-v.e[0], -v.e[1], -v.e[2]},
	}
}

func (v *Vec3) PlusEqual(v2 Vec3) *Vec3 {
	v.e[0] += v2.e[0]
	v.e[1] += v2.e[1]
	v.e[2] += v2.e[2]
	return v
}

func (v *Vec3) MultiplyEqual(t float64) *Vec3 {
	v.e[0] *= t
	v.e[1] *= t
	v.e[2] *= t
	return v
}

func (v *Vec3) DivideEqual(t float64) *Vec3 {
	return v.MultiplyEqual(1 / t)
}

func (v *Vec3) Length() float64 {
	return math.Sqrt(v.LengthSquared())
}

func (v *Vec3) LengthSquared() float64 {
	return v.e[0]*v.e[0] + v.e[1]*v.e[1] + v.e[2]*v.e[2]
}

func (v *Vec3) String() string {
	return fmt.Sprintf("%f %f %f", v.e[0], v.e[1], v.e[2])
}

func (v *Vec3) Add(other Vec3) Vec3 {
	return Vec3{
		[]float64{
			v.e[0] + other.e[0],
			v.e[1] + other.e[1],
			v.e[2] + other.e[2],
		},
	}
}

func (v *Vec3) Subtract(other Vec3) Vec3 {
	return Vec3{
		[]float64{
			v.e[0] - other.e[0],
			v.e[1] - other.e[1],
			v.e[2] - other.e[2],
		},
	}
}

func (v *Vec3) Multiply(other Vec3) Vec3 {
	return Vec3{
		[]float64{
			v.e[0] * other.e[0],
			v.e[1] * other.e[1],
			v.e[2] * other.e[2],
		},
	}
}

func (v *Vec3) Scale(factor float64) Vec3 {
	return Vec3{
		[]float64{
			v.e[0] * factor,
			v.e[1] * factor,
			v.e[2] * factor,
		},
	}
}

func (v *Vec3) Divide(t float64) Vec3 {
	return v.Scale(1 / t)
}

func (v *Vec3) Dot(v2 Vec3) float64 {
	return v.e[0]*v2.e[0] + v.e[1]*v2.e[1] + v.e[2]*v2.e[2]
}

func (v *Vec3) Cross(v2 Vec3) Vec3 {
	return Vec3{
		[]float64{
			v.e[1]*v2.e[2] - v.e[2]*v2.e[1],
			v.e[2]*v2.e[0] - v.e[0]*v2.e[2],
			v.e[0]*v2.e[1] - v.e[1]*v2.e[0],
		},
	}
}

func (v *Vec3) UnitVector() Vec3 {
	return v.Divide(v.Length())
}

func (v *Vec3) NearZero() bool {
	s := 1e-8
	return (math.Abs(v.e[0]) < s) && (math.Abs(v.e[1]) < s) && (math.Abs(v.e[2]) < s)
}

func (v *Vec3) RandomOnHemisphere() Vec3 {
	onUnitSphere := RandomVec3()
	if onUnitSphere.Dot(*v) > 0 {
		return onUnitSphere
	}
	return onUnitSphere.Negate()
}

func RandomVec3() Vec3 {
	return Vec3{
		e: []float64{
			RandomDouble(),
			RandomDouble(),
			RandomDouble(),
		},
	}
}

func RandomVec3MinMax(min, max float64) Vec3 {
	return Vec3{
		e: []float64{
			RandomDoubleMinMax(min, max),
			RandomDoubleMinMax(min, max),
			RandomDoubleMinMax(min, max),
		},
	}
}
func RandomUnitVector() Vec3 {
	for {
		vec := RandomVec3MinMax(-1, 1)
		lengthSquared := vec.LengthSquared()
		if 1e-160 < lengthSquared && lengthSquared <= 1 {
			return vec.Divide(lengthSquared)
		}
	}
}

func Vec3Reflect(v, n *Vec3) Vec3 {
	d := v.Dot(*n)
	scaled := n.Scale(2 * d)
	return v.Subtract(scaled)
}
