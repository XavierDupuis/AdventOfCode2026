package utils

func Map[TIn, TOut any](elements []TIn, mapper func(TIn) TOut) []TOut {
	output := make([]TOut, len(elements))
	for i, value := range elements {
		output[i] = mapper(value)
	}
	return output
}

func MapWithIndex[TIn, TOut any](elements []TIn, mapper func(TIn, int) TOut) []TOut {
	output := make([]TOut, len(elements))
	for i, value := range elements {
		output[i] = mapper(value, i)
	}
	return output
}

func Reduce[TIn, TOut any](elements []TIn, reducer func(TIn, TOut) TOut, base TOut) TOut {
	acc := base
	for _, value := range elements {
		acc = reducer(value, acc)
	}
	return acc
}

func ReduceWithIndex[TIn, TOut any](elements []TIn, reducer func(TIn, TOut, int) TOut, base TOut) TOut {
	acc := base
	for i, value := range elements {
		acc = reducer(value, acc, i)
	}
	return acc
}

func FlatMap[TIn, TOut any](elements []TIn, mapper func(TIn) []TOut) []TOut {
	var output []TOut
	for _, value := range elements {
		output = append(output, mapper(value)...)
	}
	return output
}

func Filter[T any](elements []T, keep func(T) bool) []T {
	result := make([]T, 0, len(elements))
	for _, value := range elements {
		if keep(value) {
			result = append(result, value)
		}
	}
	return result
}

func All[T any](elements []T, predicate func(T) bool) bool {
	for _, element := range elements {
		if !predicate(element) {
			return false
		}
	}
	return true
}

func Any[T any](elements []T, predicate func(T) bool) bool {
	for _, element := range elements {
		if predicate(element) {
			return true
		}
	}
	return false
}

func Without[T any](elements []T, index int) []T {
	return append(elements[:index], elements[index+1:]...)
}

func MinIndexFunc[S ~[]E, E any](s S, compare func(E, E) int) int {
	if len(s) == 0 {
		return -1
	}

	minIndex := 0
	for i := 1; i < len(s); i++ {
		if compare(s[i], s[minIndex]) < 0 {
			minIndex = i
		}
	}
	return minIndex
}

func MaxIndexFunc[S ~[]E, E any](s S, compare func(E, E) int) int {
	if len(s) == 0 {
		return -1
	}

	maxIndex := 0
	for i := 1; i < len(s); i++ {
		if compare(s[i], s[maxIndex]) > 0 {
			maxIndex = i
		}
	}
	return maxIndex
}
