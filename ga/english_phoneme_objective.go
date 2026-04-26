package ga

func EnglishPhonemeLikelihood(genes []int) int {
	seq := decodePhonemes(genes)

	if len(seq) == 0 {
		return 0
	}

	score := 0

	for i, p := range seq {
		if isVowel(p) {
			score += 2
		} else {
			score += 1
		}

		if i > 0 {
			prev := seq[i-1]

			if isGoodTransition(prev, p) {
				score += 4
			} else {
				score -= 3
			}

			if isVowel(prev) && isVowel(p) {
				score -= 4
			}

			if !isVowel(prev) && !isVowel(p) && !isCommonCluster(prev, p) {
				score -= 3
			}

			if isBadBigram(prev, p) {
				score -= 6
			}
		}

		if p == "h" && i != 0 {
			score -= 8
		}
	}

	if hasVowel(seq) {
		score += 5
	} else {
		score -= 20
	}

	score += wordShapeScore(seq)
	score += edgeScore(seq)

	if score < 0 {
		return 0
	}

	return score
}

var phonemes = []string{
	"p", "b", "t", "d", "k", "g",
	"f", "v", "s", "z", "sh", "zh",
	"ch", "j", "m", "n", "ng",
	"l", "r", "w", "y", "h",
	"aa", "ae", "ah", "ao", "eh", "er", "ih", "iy", "uh", "uw",
}

func decodePhonemes(genes []int) []string {
	const bitsPerPhoneme = 5

	seq := make([]string, 0, len(genes)/bitsPerPhoneme)

	for i := 0; i+bitsPerPhoneme <= len(genes); i += bitsPerPhoneme {
		id := 0

		for j := 0; j < bitsPerPhoneme; j++ {
			id = id*2 + genes[i+j]
		}

		id = id % len(phonemes)
		seq = append(seq, phonemes[id])
	}

	return seq
}

func DecodePhonemes(genes []int) []string {
	return decodePhonemes(genes)
}

func PhonemeWord(genes []int) string {
	seq := decodePhonemes(genes)

	word := ""
	for _, p := range seq {
		word += p
	}

	return word
}

func isVowel(p string) bool {
	switch p {
	case "aa", "ae", "ah", "ao", "eh", "er", "ih", "iy", "uh", "uw":
		return true
	default:
		return false
	}
}

func isGoodTransition(a, b string) bool {
	if !isVowel(a) && isVowel(b) {
		return true
	}

	if isVowel(a) && !isVowel(b) {
		return true
	}

	if isCommonCluster(a, b) {
		return true
	}

	return false
}

func isCommonCluster(a, b string) bool {
	switch a + " " + b {
	case
		"s p",
		"s t",
		"s k",
		"p r",
		"b r",
		"t r",
		"d r",
		"k r",
		"g r",
		"f r",
		"p l",
		"b l",
		"k l",
		"g l",
		"f l",
		"s l",
		"s m",
		"s n",
		"t w",
		"d w",
		"k w",
		"s w",
		"ch r",
		"sh r":
		return true
	default:
		return false
	}
}

func isBadBigram(a, b string) bool {
	switch a + " " + b {
	case
		"uw j",
		"uw y",
		"uw w",
		"ao uh",
		"uh h",
		"uw h",
		"iy h",
		"ae h",
		"eh h",
		"ao h",
		"aa h",
		"h h",
		"ng h",
		"ng w",
		"ng y",
		"j j",
		"ch j",
		"sh j",
		"zh j":
		return true
	default:
		return false
	}
}

func wordShapeScore(seq []string) int {
	pattern := ""

	for _, p := range seq {
		if isVowel(p) {
			pattern += "V"
		} else {
			pattern += "C"
		}
	}

	switch pattern {
	case "CV", "VC", "CVC", "CVCC", "CCVC", "CCV", "CVCV", "CCVCV", "CVCCV":
		return 10
	case "VCV", "CVCVC", "CVCCVC", "CCVCVC":
		return 6
	default:
		return -4
	}
}

func edgeScore(seq []string) int {
	score := 0

	first := seq[0]
	last := seq[len(seq)-1]

	if first == "uw" {
		score -= 10
	}

	if first == "ng" || first == "zh" {
		score -= 10
	}

	if first == "h" {
		score += 3
	}

	if isCommonInitial(first) {
		score += 4
	}

	if isCommonFinal(last) {
		score += 5
	}

	if last == "h" || last == "w" || last == "y" {
		score -= 12
	}

	return score
}

func isCommonInitial(p string) bool {
	switch p {
	case "p", "b", "t", "d", "k", "g", "f", "v", "s", "z", "sh", "ch", "m", "n", "l", "r", "w", "y", "h":
		return true
	default:
		return false
	}
}

func isCommonFinal(p string) bool {
	switch p {
	case "p", "b", "t", "d", "k", "g", "f", "v", "s", "z", "sh", "ch", "m", "n", "ng", "l", "r":
		return true
	default:
		return false
	}
}

func hasVowel(seq []string) bool {
	for _, p := range seq {
		if isVowel(p) {
			return true
		}
	}
	return false
}