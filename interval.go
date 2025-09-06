package main

import "math"

var positiveInf float64 = math.Inf(1)
var negativeInf float64 = math.Inf(-1)

var emptyInterval = Interval{min: positiveInf, max: negativeInf}
var universeInterval = Interval{min: negativeInf, max: positiveInf}

type Interval struct {
	min, max float64
}

func NewInterval() Interval {
	return Interval{
		min: positiveInf,
		max: negativeInf,
	}
}
func NewIntervalMinMax(min, max float64) Interval {
	return Interval{
		min: min,
		max: max,
	}
}

func (i *Interval) size() float64 {
	return i.max - i.min
}

func (i *Interval) contains(x float64) bool {
	return i.min <= x && x <= i.max
}

func (i *Interval) surrounds(x float64) bool {
	return i.min < x && x < i.max
}

func (i *Interval) clamp(x float64) float64 {
	if x < i.min {
		return i.min
	}

	return math.Min(x, i.max)
}
