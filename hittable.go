package main

import "math"

type HitRecord struct {
	p      Point3
	normal Vec3
	t      float64
}

func (hr *HitRecord) setFaceNormal(ray Ray, outwardNormal Vec3) {

	if ray.dir.Dot(outwardNormal) < 0 {
		hr.normal = outwardNormal
	} else {
		hr.normal = outwardNormal.Negate()
	}
}

type hittable interface {
	Hit(ray Ray, ray_tmin float64, ray_tmax float64) (*HitRecord, bool)
}

var _ hittable = Sphere{}
var _ hittable = &HittableList{}

type Sphere struct {
	center Point3
	radius float64
}

func NewSphere(center Point3, radius float64) Sphere {
	return Sphere{
		center: center,
		radius: math.Max(0, radius),
	}
}

func (s Sphere) Hit(ray Ray, ray_tmin float64, ray_tmax float64) (*HitRecord, bool) {
	oc := s.center.Subtract(ray.origin)
	a := ray.dir.LengthSquared()
	h := ray.dir.Dot(oc)
	c := oc.LengthSquared() - s.radius*s.radius

	discriminant := h*h - a*c

	if discriminant < 0 {
		return nil, false
	}

	sqrtd := math.Sqrt(discriminant)

	root := (h - sqrtd) / a
	if root <= ray_tmin || ray_tmax <= root {
		root = (h + sqrtd) / a
		if root <= ray_tmin || ray_tmax <= root {
			return nil, false
		}
	}

	rec := HitRecord{}
	rec.t = root
	rec.p = ray.at(rec.t)

	outwardNormal := (rec.p.Subtract(s.center))
	outwardNormal = outwardNormal.Divide(s.radius)
	rec.setFaceNormal(ray, outwardNormal)

	rec.normal = (rec.p.Subtract(s.center))
	rec.normal = rec.normal.Divide(s.radius)

	return &rec, true
}

type HittableList struct {
	objects []hittable
}

func (hl *HittableList) add(h hittable) {
	hl.objects = append(hl.objects, h)
}

func (hl *HittableList) clear() {
	hl.objects = make([]hittable, 0)
}

func (hl *HittableList) Hit(ray Ray, ray_tmin float64, ray_tmax float64) (*HitRecord, bool) {
	hitAnything := false
	closest := ray_tmax
	tempRec := &HitRecord{}

	for _, h := range hl.objects {
		if rec, hit := h.Hit(ray, ray_tmin, closest); hit {
			hitAnything = true
			closest = rec.t
			tempRec = rec
		}
	}

	return tempRec, hitAnything
}
