package maputil

func Merge[K comparable, V any](maps ...map[K]V) map[K]V {
	res := make(map[K]V)
	for _, m := range maps {
		for key, val := range m {
			res[key] = val
		}
	}
	return res
}
