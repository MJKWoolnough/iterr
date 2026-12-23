package iterr

import (
	"errors"
	"io"
	"slices"
	"testing"
)

type testSeq struct {
	Nums  []uint8
	Error error
}

func (t *testSeq) iter(yield func(uint8) bool) error {
	for _, n := range t.Nums {
		if !yield(n) {
			return nil
		}
	}

	return t.Error
}

type result []uint8

func (r *result) collect(i uint8) error {
	*r = append(*r, i)

	if len(*r) == 3 {
		return io.ErrShortBuffer
	}

	return nil
}

func TestSeq(t *testing.T) {
	for n, test := range [...]testSeq{
		{},
		{
			[]byte{0, 1, 2},
			nil,
		},
		{
			[]byte{0, 1, 2, 3},
			nil,
		},
		{
			[]byte{0, 1, 2},
			io.EOF,
		},
		{
			[]byte{0, 1, 2, 3},
			io.EOF,
		},
	} {
		ii := NewIter(test.iter)

		if res := slices.Collect(ii.Iter); !slices.Equal(res, test.Nums) {
			t.Errorf("test %d.1: expecting slice %v, got %v", n+1, test.Nums, res)
		} else if !errors.Is(ii.Error, test.Error) {
			t.Errorf("test %d.2: expecting error %v, got %v", n+1, test.Error, ii.Error)
		} else {
			var res result

			ii.Error = nil
			ee := test.Error

			if len(test.Nums) >= 3 {
				ee = io.ErrShortBuffer
			}

			if err := ii.ForEach(res.collect); !errors.Is(err, ee) {
				t.Errorf("test %d.3: expecting error %v, got %v", n+1, ee, err)
			} else if !slices.Equal(res, test.Nums[:min(3, len(test.Nums))]) {
				t.Errorf("test %d.4: expecting slice %v, got %v", n+1, test.Nums, res)
			}
		}
	}
}
