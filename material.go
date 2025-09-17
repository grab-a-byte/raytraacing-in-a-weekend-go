package main

type Material interface {
	scatter(ray *Ray, rec HitRecord) (*Colour, *Ray, bool)
}

var _ Material = DefaultMaterial{}
var _ Material = Lambertian{}
var _ Material = Metal{}

type DefaultMaterial struct{}

func (d DefaultMaterial) scatter(ray *Ray, rec HitRecord) (*Colour, *Ray, bool) {
	return nil, nil, false
}

type Lambertian struct {
	albedo Colour
}

func (l Lambertian) scatter(ray *Ray, rec HitRecord) (*Colour, *Ray, bool) {
	scatterDir := rec.normal.Add(RandomUnitVector())
	if scatterDir.NearZero() {
		scatterDir = rec.normal
	}
	scattered := Ray{rec.p, scatterDir}
	return &l.albedo, &scattered, true
}

type Metal struct {
	albedo Colour
}

func (m Metal) scatter(ray *Ray, rec HitRecord) (*Colour, *Ray, bool) {
	reflected := Vec3Reflect(&ray.dir, &rec.normal)
	scattered := Ray{rec.p, reflected}
	return &m.albedo, &scattered, true
}
