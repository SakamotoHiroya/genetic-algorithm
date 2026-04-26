package main

import (
	"fmt"
	"time"

	"github.com/SakamotoHiroya/genetic-algorithm/ga"
)

func main() {
	cfg := ga.Config{
		GeneLength:     40,
		PopulationSize: 50,
		CrossoverRate:  0.9,
		MutationRate:   0.01,
		Generations:    10000,
	}

	r := ga.NewDefaultRandom(time.Now().UnixNano())
	algorithm := ga.New(cfg, r, ga.EnglishPhonemeLikelihood)

	result := algorithm.Run()

	for _, gen := range result.History {
		fmt.Printf("Generation %d\n", gen.Generation)
	
		for i, ind := range gen.Population {
			fmt.Printf(
				"  Individual %d: Word=%s Phonemes=%v Genes=%v Fitness=%d\n",
				i,
				ga.PhonemeWord(ind.Genes),
				ga.DecodePhonemes(ind.Genes),
				ind.Genes,
				ind.Fitness,
			)
		}
	}
	
	fmt.Println("----- Best -----")
	fmt.Printf(
		"Word=%s Phonemes=%v Genes=%v Fitness=%d\n",
		ga.PhonemeWord(result.Best.Genes),
		ga.DecodePhonemes(result.Best.Genes),
		result.Best.Genes,
		result.Best.Fitness,
	)
}