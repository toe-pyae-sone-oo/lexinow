package sliceutil

func Map[S, D any](sources []S, convert func(src S) D) []D {
	results := make([]D, 0)
	for _, src := range sources {
		results = append(results, convert(src))
	}
	return results
}

func FilterDuplicates[T comparable](slice []T) []T {
	valueMap := make(map[T]bool)
	result := make([]T, 0)

	for _, s := range slice {
		if !valueMap[s] {
			result = append(result, s)
		}
		valueMap[s] = true
	}

	return result
}
