package list

// Map converts every item. A nil list stays nil, and an empty one stays empty
func Map[T, U any](items []T, convert func(T) U) []U {
	if items == nil {
		return nil
	}
	result := make([]U, 0, len(items))
	for _, item := range items {
		result = append(result, convert(item))
	}
	return result
}
