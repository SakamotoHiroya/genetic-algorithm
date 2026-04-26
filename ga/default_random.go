package ga

import(
	"math/rand"
)

type DefaultRandom struct {
	r *rand.Rand
}

func NewDefaultRandom(seed int64) *DefaultRandom {
	return &DefaultRandom{
		r: rand.New(rand.NewSource(seed)),
	}
}

func (d *DefaultRandom) Float64() float64 {
	return d.r.Float64()
}