// Package group provides grouping helpers for puzzle work.
//
// The results are plain maps, so everything from the stdlib maps and slices
// packages applies:
//
//	antennas := group.Collect(slices.All(rows)) // values grouped by row
//	group.Remove(neighbors, node, dead)         // deletes empty buckets
package group

import (
	"iter"
	"slices"

	"go.krafteer.com/adventutil/set"
)

// Collect returns the values yielded by seq grouped under their keys, the
// collecting counterpart of freq.CountSeq. Values under a key keep their
// yield order, duplicates included:
//
//	group.Collect(slices.All(input)) // input grouped by row number
func Collect[K comparable, V any](seq iter.Seq2[K, V]) map[K][]V {
	grouped := make(map[K][]V)
	for k, v := range seq {
		grouped[k] = append(grouped[k], v)
	}
	return grouped
}

// BySet returns the values yielded by seq grouped under their keys as sets,
// dropping duplicate (key, value) pairs. It builds adjacency lists and other
// unique-valued buckets without the nil-init dance:
//
//	group.BySet(slices.All(rows)) // distinct values per row
func BySet[K comparable, V comparable](seq iter.Seq2[K, V]) map[K]*set.Set[V] {
	grouped := make(map[K]*set.Set[V])
	for k, v := range seq {
		AddSet(grouped, k, v)
	}
	return grouped
}

// Add appends v to the bucket under k in m, a multimap of slices, creating
// the bucket when missing. m must be non-nil.
//
// Remove is the deleting counterpart: it drops buckets as they empty, so
// len(m) and range m only ever see live keys.
func Add[K comparable, V any](m map[K][]V, k K, v V) {
	m[k] = append(m[k], v)
}

// Remove deletes the first occurrence of v from the bucket under k in m and
// reports whether it was found. When the bucket becomes empty its key is
// removed from m, so len(m) and range m only ever see live keys. It is a
// no-op returning false when k or v is missing.
func Remove[K comparable, V comparable](m map[K][]V, k K, v V) bool {
	bucket, ok := m[k]
	if !ok {
		return false
	}
	i := slices.Index(bucket, v)
	if i < 0 {
		return false
	}
	bucket = slices.Delete(bucket, i, i+1)
	if len(bucket) == 0 {
		delete(m, k)
	} else {
		m[k] = bucket
	}
	return true
}

// Has reports whether the bucket under k in m contains v. Missing keys,
// missing buckets, and nil maps report false.
func Has[K comparable, V comparable](m map[K][]V, k K, v V) bool {
	return slices.Contains(m[k], v)
}

// AddSet adds v to the set under k in m, a multimap of sets, creating the
// bucket when missing. m must be non-nil.
//
// RemoveSet is the deleting counterpart: it drops buckets as they empty, so
// len(m) and range m only ever see live keys.
func AddSet[K comparable, V comparable](m map[K]*set.Set[V], k K, v V) {
	s, ok := m[k]
	if !ok {
		s = set.New[V]()
		m[k] = s
	}
	s.Add(v)
}

// RemoveSet deletes v from the set under k in m and reports whether the
// bucket held it. When the set becomes empty its key is removed from m, so
// len(m) and range m only ever see live keys. It is a no-op returning false
// when k or v is missing.
func RemoveSet[K comparable, V comparable](m map[K]*set.Set[V], k K, v V) bool {
	s, ok := m[k]
	if !ok || !s.Has(v) {
		return false
	}
	s.Remove(v)
	if s.IsEmpty() {
		delete(m, k)
	}
	return true
}

// HasSet reports whether the set under k in m contains v. Missing keys,
// missing buckets, and nil maps report false.
func HasSet[K comparable, V comparable](m map[K]*set.Set[V], k K, v V) bool {
	s, ok := m[k]
	return ok && s.Has(v)
}
