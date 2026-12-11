package utils

func Map[T, U any](elements []T, mapper func(T) U) []U {
	output := make([]U, len(elements))
	for i, value := range elements {
		output[i] = mapper(value)
	}
	return output
}

func FlatMap[T, U any](elements []T, mapper func(T) []U) []U {
	var output []U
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

func Without[T any](elements []T, index int) []T {
	return append(elements[:index], elements[index+1:]...)
}
