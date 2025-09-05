package main

type Ray struct {
	origin Point3
	dir    Vec3
}

func (r *Ray) at(t float64) Point3 {
	add := r.dir.Scale(t)
	return r.origin.Add(add)
}
