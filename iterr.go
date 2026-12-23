// Package iterr implements iterator-like types that return errors.
package iterr

// The Seq[V] and Seq2[K, V] types mirror the stdlib iter.Seq[V] and
// iter.Seq2[K, V] types, but additionally return errors.
type (
	Seq[V any]     func(yield func(V) bool) error
	Seq2[K, V any] func(yield func(K, V) bool) error
)

// Type Iter[V] wraps a Seq[V], providing a standard iter.Seq[V] implementation
// as well as a ForEach method.
type Iter[V any] struct {
	iter  Seq[V]
	Error error
}

// NewIter wraps the given Seq[V] func into an *Iter[V].
func NewIter[V any](fn Seq[V]) *Iter[V] {
	return &Iter[V]{iter: fn}
}

// ForEach runs the given func on each member of the iterator, stopping at the
// first error from either the iterator or the given func.
func (i *Iter[V]) ForEach(fn func(V) error) error {
	if i == nil {
		return nil
	}

	for v := range i.Iter {
		if i.Error = fn(v); i.Error != nil {
			break
		}
	}

	return i.Error
}

// Iter is a standard iter.Seq[V] style method. Any error generated is stored in
// the Error field.
func (i *Iter[V]) Iter(yield func(V) bool) {
	if i == nil || i.iter == nil {
		return
	}

	if err := i.iter(yield); err != nil {
		i.Error = err
	}
}
