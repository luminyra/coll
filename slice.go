package coll

// Map transforms every item of s with f and returns the results in order.
func Map[T, R any](s []T, f func(T) R) []R {
	result := make([]R, len(s))
	for i, v := range s {
		result[i] = f(v)
	}
	return result
}

// TryMap transforms every item of s with f and returns the results in order.
// It stops at the first error and returns it unchanged with a nil slice, so f
// should add any context the caller needs, such as which item failed.
func TryMap[T, R any](s []T, f func(T) (R, error)) ([]R, error) {
	result := make([]R, len(s))
	for i, v := range s {
		r, err := f(v)
		if err != nil {
			return nil, err
		}
		result[i] = r
	}
	return result, nil
}

// Filter returns the items of s for which keep reports true, in order. The
// result is never nil, even when no item is kept, so it encodes to JSON as
// [] rather than null. It does not share memory with s, but its capacity is
// len(s), preallocated so that filtering appends without regrowing: to keep
// a short result of a large input for long, store [slices.Clone] of it so
// the large backing array can be freed.
func Filter[S ~[]T, T any](s S, keep func(T) bool) S {
	result := make(S, 0, len(s))
	for _, v := range s {
		if keep(v) {
			result = append(result, v)
		}
	}
	return result
}

// Partition splits s into the items for which match reports true and the
// rest. Both results keep the input order. Unlike [Filter], a result with no
// items is nil, which encodes to JSON as null.
func Partition[S ~[]T, T any](s S, match func(T) bool) (matched, rest S) {
	for _, v := range s {
		if match(v) {
			matched = append(matched, v)
		} else {
			rest = append(rest, v)
		}
	}
	return matched, rest
}

// GroupBy groups the items of s by the key computed by key. Items keep their
// order within each group.
func GroupBy[S ~[]T, T any, K comparable](s S, key func(T) K) map[K]S {
	groups := make(map[K]S)
	for _, v := range s {
		k := key(v)
		groups[k] = append(groups[k], v)
	}
	return groups
}

// KeyBy builds a map from the key computed by key to the item. Later items
// overwrite earlier ones with the same key.
func KeyBy[T any, K comparable](s []T, key func(T) K) map[K]T {
	result := make(map[K]T, len(s))
	for _, v := range s {
		result[key(v)] = v
	}
	return result
}

// ToMap builds a map from the key-value pairs returned by f. Later pairs
// overwrite earlier ones with the same key.
func ToMap[T any, K comparable, V any](s []T, f func(T) (K, V)) map[K]V {
	result := make(map[K]V, len(s))
	for _, item := range s {
		k, v := f(item)
		result[k] = v
	}
	return result
}

// Uniq returns the items of s with duplicates removed, keeping the first
// occurrence of each value.
func Uniq[S ~[]T, T comparable](s S) S {
	return UniqBy(s, func(v T) T { return v })
}

// UniqBy removes items whose key, computed by key, has already been seen,
// keeping the first occurrence. Like [Filter], it returns a non-nil slice
// that does not share memory with s and has capacity len(s).
func UniqBy[S ~[]T, T any, K comparable](s S, key func(T) K) S {
	seen := make(map[K]struct{}, len(s))
	result := make(S, 0, len(s))
	for _, v := range s {
		k := key(v)
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		result = append(result, v)
	}
	return result
}

// Counts returns how many times each value appears in s.
func Counts[T comparable](s []T) map[T]int {
	result := make(map[T]int)
	for _, v := range s {
		result[v]++
	}
	return result
}
