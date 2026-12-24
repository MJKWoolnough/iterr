// Package iterr implements iterator-like types that return errors.
package iterr

import "iter"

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

// Pull calls Pull on the internally stored Seq[V].
func (i *Iter[V]) Pull() (func() (V, error, bool), func()) {
	return Pull(i.iter)
}

// Pull wraps the normal iter.Pull[V]() function, providing the addition error
// return from the next function.
func Pull[V any](fn Seq[V]) (func() (V, error, bool), func()) {
	var err error

	next, stop := iter.Pull(func(yield func(V) bool) {
		err = fn(yield)
	})

	return func() (V, error, bool) {
		v, ok := next()

		return v, err, ok
	}, stop
}

// Type Iter2[V] wraps a Seq2[V], providing a standard iter.Seq2[V]
// implementation as well as a ForEach method.
type Iter2[K, V any] struct {
	iter  Seq2[K, V]
	Error error
}

// NewIter2 wraps the given Seq2[V] func into an *Iter2[V].
func NewIter2[K, V any](fn Seq2[K, V]) *Iter2[K, V] {
	return &Iter2[K, V]{iter: fn}
}

// ForEach runs the given func on each member of the iterator, stopping at the
// first error from either the iterator or the given func.
func (i *Iter2[K, V]) ForEach(fn func(K, V) error) error {
	if i == nil {
		return nil
	}

	for k, v := range i.Iter {
		if i.Error = fn(k, v); i.Error != nil {
			break
		}
	}

	return i.Error
}

// Iter is a standard iter.Seq2[V] style method. Any error generated is stored
// in the Error field.
func (i *Iter2[K, V]) Iter(yield func(K, V) bool) {
	if i == nil || i.iter == nil {
		return
	}

	if err := i.iter(yield); err != nil {
		i.Error = err
	}
}

// Pull calls Pull2 on the internally stored Seq2[V].
func (i *Iter2[K, V]) Pull() (func() (K, V, error, bool), func()) {
	return Pull2(i.iter)
}

// Pull2 wraps the normal iter.Pull2[V]() function, providing the addition error
// return from the next function.
func Pull2[K, V any](fn Seq2[K, V]) (func() (K, V, error, bool), func()) {
	var err error

	next, stop := iter.Pull2(func(yield func(K, V) bool) {
		err = fn(yield)
	})

	return func() (K, V, error, bool) {
		k, v, ok := next()

		return k, v, err, ok
	}, stop
}
