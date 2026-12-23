package iterr

type (
	Seq[V any]     func(yield func(V) bool) error
	Seq2[K, V any] func(yield func(K, V) bool) error
)

type Iter[V any] struct {
	iter  Seq[V]
	Error error
}

func NewIter[V any](fn Seq[V]) *Iter[V] {
	return &Iter[V]{iter: fn}
}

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

func (i *Iter[V]) Iter(yield func(V) bool) {
	if i == nil || i.iter == nil {
		return
	}

	if err := i.iter(yield); err != nil {
		i.Error = err
	}
}
