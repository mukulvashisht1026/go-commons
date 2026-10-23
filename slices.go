// Package commons contains small, dependency-free helpers. This is a library scaffold.
package commons

// UniqueStrings returns the first occurrence of each string, preserving order.
// It returns an empty slice for empty input and does not modify values.
func UniqueStrings(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if _, exists := seen[value]; !exists {
			seen[value] = struct{}{}
			result = append(result, value)
		}
	}
	return result
}
