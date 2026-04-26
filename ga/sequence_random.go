package ga

type SequenceRandom struct {
	values []float64
	index  int
}

func NewSequenceRandom(values []float64) *SequenceRandom {
	return &SequenceRandom{
		values: values,
		index:  0,
	}
}

func (s *SequenceRandom) next() float64 {
	if len(s.values) == 0 {
		panic("SequenceRandom: empty sequence")
	}

	v := s.values[s.index]
	s.index = (s.index + 1) % len(s.values)
	return v
}

func (s *SequenceRandom) Float64() float64 {
	return s.next()
}
