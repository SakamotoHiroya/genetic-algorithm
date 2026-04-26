package ga

import (
	"sort"
)

type Config struct {
	GeneLength     int
	PopulationSize int
	CrossoverRate  float64
	MutationRate   float64
	Generations    int
}

type Individual struct {
	Genes   []int
	Fitness int
}

type GA struct {
	cfg       Config
	rand      RandomGenerator
	objective ObjectiveFunc
}

type GenerationResult struct {
	Generation int
	Population []Individual
}

type Result struct {
	Best    Individual
	History []GenerationResult
}

func New(cfg Config, r RandomGenerator, obj ObjectiveFunc) *GA {
	return &GA{cfg: cfg, rand: r, objective: obj}
}

func (ga *GA) Run() Result {
	pop := ga.initPopulation()
	ga.evaluate(pop)

	history := []GenerationResult{
		{
			Generation: 0,
			Population: copyPopulation(pop),
		},
	}

	for generation := 0; generation < ga.cfg.Generations; generation++ {
		parents := make([]Individual, 0, ga.cfg.PopulationSize)

		for len(parents) < ga.cfg.PopulationSize {
			parents = append(parents, ga.rouletteSelection(pop))
		}

		next := make([]Individual, 0, ga.cfg.PopulationSize)

		for i := 0; i < len(parents); i += 2 {
			c1, c2 := ga.crossover(parents[i].Genes, parents[i+1].Genes)

			next = append(next, Individual{Genes: c1})
			if len(next) < ga.cfg.PopulationSize {
				next = append(next, Individual{Genes: c2})
			}
		}

		for i := range next {
			ga.mutate(next[i].Genes)
		}

		ga.evaluate(next)
		pop = next

		history = append(history, GenerationResult{
			Generation: generation + 1,
			Population: copyPopulation(pop),
		})
	}

	sort.Slice(pop, func(i, j int) bool {
		return pop[i].Fitness > pop[j].Fitness
	})

	return Result{
		Best:    pop[0],
		History: history,
	}
}

func (ga *GA) initPopulation() []Individual {
	pop := make([]Individual, ga.cfg.PopulationSize)

	for i := range pop {
		genes := make([]int, ga.cfg.GeneLength)

		for j := range genes {
			genes[j] = int(ga.rand.Float64() * 2)
		}

		pop[i] = Individual{Genes: genes}
	}

	return pop
}

func (ga *GA) evaluate(pop []Individual) {
	for i := range pop {
		pop[i].Fitness = ga.objective(pop[i].Genes)
	}
}

func (ga *GA) rouletteSelection(pop []Individual) Individual {
	totalFitness := 0

	for _, ind := range pop {
		totalFitness += ind.Fitness
	}

	r := ga.rand.Float64()
	cumulative := 0.0

	for _, ind := range pop {
		probability := float64(ind.Fitness) / float64(totalFitness)
		cumulative += probability

		if r <= cumulative {
			return ind
		}
	}

	return pop[len(pop)-1]
}

func (ga *GA) crossover(a, b []int) ([]int, []int) {
	c1 := copyGenes(a)
	c2 := copyGenes(b)

	if ga.rand.Float64() > ga.cfg.CrossoverRate {
		ga.rand.Float64()//課題の都合上乱数を消費
		return c1, c2
	}

	r := ga.rand.Float64()

	point := int(r * float64(len(a) - 1)) + 1
	if point >= len(a) {
		point = len(a) - 1
	}

	for i := point; i < len(a); i++ {
		c1[i], c2[i] = c2[i], c1[i]
	}

	return c1, c2
}

func (ga *GA) mutate(genes []int) {
	for i := range genes {
		r := ga.rand.Float64()

		if r < ga.cfg.MutationRate {
			if genes[i] == 0 {
				genes[i] = 1
			} else {
				genes[i] = 0
			}
		}
	}
}

func copyGenes(src []int) []int {
	dst := make([]int, len(src))
	copy(dst, src)
	return dst
}

func copyPopulation(src []Individual) []Individual {
	dst := make([]Individual, len(src))

	for i, ind := range src {
		dst[i] = Individual{
			Genes:   copyGenes(ind.Genes),
			Fitness: ind.Fitness,
		}
	}

	return dst
}