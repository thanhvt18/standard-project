package slice_util

// Map array type A to array type B
func Map[A, B any](arrayA []A, mapFunc func(a A) B) []B {
	bList := make([]B, 0, len(arrayA))
	for _, itemA := range arrayA {
		b := mapFunc(itemA)
		bList = append(bList, b)
	}
	return bList
}

// Filter array type A
func Filter[A any](arrayA []A, filterFunc func(a A) bool) []A {
	result := make([]A, 0, len(arrayA))
	for _, itemA := range arrayA {
		if filterFunc(itemA) {
			result = append(result, itemA)
		}
	}
	return result
}

func Distinct[T comparable](input []T) []T {
	uniqueMap := make(map[T]bool)
	var result []T

	for _, item := range input {
		if !uniqueMap[item] {
			uniqueMap[item] = true
			result = append(result, item)
		}
	}

	return result
}
