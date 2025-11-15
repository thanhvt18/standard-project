package map_util

func PutAll[A comparable, B any](m1, m2 map[A]B) map[A]B {
	for key, value := range m2 {
		m1[key] = value
	}
	return m1
}

func KeySet[A comparable, B any](m map[A]B) []A {
	keys := make([]A, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	return keys
}

func Values[A comparable, B any](m map[A]B) []B {
	values := make([]B, 0, len(m))
	for _, value := range m {
		values = append(values, value)
	}
	return values
}
