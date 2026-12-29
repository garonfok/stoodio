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

// GroupBy splits items by key, and keeps their order in each group
func GroupBy[T any, K comparable](items []T, key func(T) K) map[K][]T {
	groups := map[K][]T{}
	for _, item := range items {
		k := key(item)
		groups[k] = append(groups[k], item)
	}
	return groups
}
