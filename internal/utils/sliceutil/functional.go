package sliceutil

func Map[S, D any](sources []S, convert func(src S) D) []D {
	results := make([]D, 0)
	for _, src := range sources {
		results = append(results, convert(src))
	}
	return results
}
