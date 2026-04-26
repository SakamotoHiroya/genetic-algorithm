package ga

type ObjectiveFunc func([]int) int

func OneMax(genes []int) int {
	sum := 0
	for _, g := range genes {
		sum += g
	}
	return sum
}