package iterr

import (
	"errors"
	"io"
	"maps"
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
		{}, // 1
		{ // 2
			[]byte{0, 1, 2},
			nil,
		},
		{ // 3
			[]byte{0, 1, 2, 3},
			nil,
		},
		{ // 4
			[]byte{0, 1, 2},
			io.EOF,
		},
		{ // 5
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

func TestPull(t *testing.T) {
	for n, test := range [...]testSeq{
		{}, // 1
		{ // 2
			[]byte{0, 1, 2},
			nil,
		},
		{ // 3
			[]byte{0, 1, 2, 3},
			nil,
		},
		{ // 4
			[]byte{0, 1, 2},
			io.EOF,
		},
		{ // 5
			[]byte{0, 1, 2, 3},
			io.EOF,
		},
	} {
		next, stop := Pull(test.iter)
		defer stop()

		for m, v := range test.Nums {
			i, err, ok := next()
			if !ok {
				t.Errorf("test %d.%d: expecting ok to be true", n+1, m+1)
			} else if err != nil {
				t.Errorf("test %d.%d: expecting err to be nil, got %v", n+1, m+1, err)
			} else if i != v {
				t.Errorf("test %d.%d: expecting num to be %d, got %d", n+1, m+1, v, i)
			}
		}

		if test.Error != nil {
			i, err, ok := next()
			if ok {
				t.Errorf("test %d.%d: expecting ok to be false", n+1, len(test.Nums)+1)
			} else if i != 0 {
				t.Errorf("test %d.%d: expecting num to be 0, got %d", n+1, len(test.Nums)+1, i)
			} else if !errors.Is(err, test.Error) {
				t.Errorf("test %d.%d: expecting err to be %v, got %v", n+1, len(test.Nums)+1, test.Error, err)
			}
		}

		i, err, ok := next()
		if ok {
			t.Errorf("test %d.%d: expecting ok to be false", n+1, len(test.Nums)+2)
		} else if !errors.Is(err, test.Error) {
			t.Errorf("test %d.%d: expecting err to be %v, got %v", n+1, len(test.Nums)+2, test.Error, err)
		} else if i != 0 {
			t.Errorf("test %d.%d: expecting num to be 0, got %d", n+1, len(test.Nums)+2, i)
		}
	}
}

type testSeq2 struct {
	Keys  []string
	Nums  []uint8
	Error error
}

func (t *testSeq2) iter(yield func(string, uint8) bool) error {
	for n, i := range t.Nums {
		if !yield(t.Keys[n], i) {
			return nil
		}
	}

	return t.Error
}

func (t *testSeq2) asMap(l int) map[string]uint8 {
	m := make(map[string]uint8)

	for n, i := range t.Nums {
		m[t.Keys[n]] = i

		if len(m) == l {
			break
		}
	}

	return m
}

type result2 map[string]uint8

func (r result2) collect(k string, i uint8) error {
	r[k] = i

	if len(r) == 3 {
		return io.ErrShortBuffer
	}

	return nil
}

func TestSeq2(t *testing.T) {
	for n, test := range [...]testSeq2{
		{}, // 1
		{ // 2
			[]string{"A", "B", "C"},
			[]byte{0, 1, 2},
			nil,
		},
		{ // 3
			[]string{"A", "B", "C", "D"},
			[]byte{0, 1, 2, 3},
			nil,
		},
		{ // 4
			[]string{"A", "B", "C"},
			[]byte{0, 1, 2},
			io.EOF,
		},
		{ // 5
			[]string{"A", "B", "C", "D"},
			[]byte{0, 1, 2, 3},
			io.EOF,
		},
	} {
		ii := NewIter2(test.iter)
		exp := test.asMap(10)

		if res := maps.Collect(ii.Iter); !maps.Equal(res, exp) {
			t.Errorf("test %d.1: expecting slice %v, got %v", n+1, test.Nums, res)
		} else if !errors.Is(ii.Error, test.Error) {
			t.Errorf("test %d.2: expecting error %v, got %v", n+1, test.Error, ii.Error)
		} else {
			res := make(result2)
			ii.Error = nil
			exp := test.asMap(3)
			ee := test.Error

			if len(test.Nums) >= 3 {
				ee = io.ErrShortBuffer
			}

			if err := ii.ForEach(res.collect); !errors.Is(err, ee) {
				t.Errorf("test %d.3: expecting error %v, got %v", n+1, ee, err)
			} else if !maps.Equal(res, exp) {
				t.Errorf("test %d.4: expecting slice %v, got %v", n+1, exp, res)
			}
		}
	}
}

func TestPull2(t *testing.T) {
	for n, test := range [...]testSeq2{
		{}, // 1
		{ // 2
			[]string{"A", "B", "C"},
			[]byte{0, 1, 2},
			nil,
		},
		{ // 3
			[]string{"A", "B", "C", "D"},
			[]byte{0, 1, 2, 3},
			nil,
		},
		{ // 4
			[]string{"A", "B", "C"},
			[]byte{0, 1, 2},
			io.EOF,
		},
		{ // 5
			[]string{"A", "B", "C", "D"},
			[]byte{0, 1, 2, 3},
			io.EOF,
		},
	} {
		next, stop := Pull2(test.iter)
		defer stop()

		for m, v := range test.Nums {
			k, i, err, ok := next()
			if !ok {
				t.Errorf("test %d.%d: expecting ok to be true", n+1, m+1)
			} else if err != nil {
				t.Errorf("test %d.%d: expecting err to be nil, got %v", n+1, m+1, err)
			} else if k != test.Keys[m] {
				t.Errorf("test %d.%d: expecting key to be %s, got %s", n+1, m+1, test.Keys[m], k)
			} else if i != v {
				t.Errorf("test %d.%d: expecting num to be %d, got %d", n+1, m+1, v, i)
			}
		}

		if test.Error != nil {
			k, i, err, ok := next()
			if ok {
				t.Errorf("test %d.%d: expecting ok to be false", n+1, len(test.Nums)+1)
			} else if k != "" {
				t.Errorf("test %d.%d: expecting key to be empty string, got %s", n+1, len(test.Nums)+1, k)
			} else if i != 0 {
				t.Errorf("test %d.%d: expecting num to be 0, got %d", n+1, len(test.Nums)+1, i)
			} else if !errors.Is(err, test.Error) {
				t.Errorf("test %d.%d: expecting err to be %v, got %v", n+1, len(test.Nums)+1, test.Error, err)
			}
		}

		k, i, err, ok := next()
		if ok {
			t.Errorf("test %d.%d: expecting ok to be false", n+1, len(test.Nums)+2)
		} else if !errors.Is(err, test.Error) {
			t.Errorf("test %d.%d: expecting err to be %v, got %v", n+1, len(test.Nums)+2, test.Error, err)
		} else if k != "" {
			t.Errorf("test %d.%d: expecting key to be empty string, got %s", n+1, len(test.Nums)+2, k)
		} else if i != 0 {
			t.Errorf("test %d.%d: expecting num to be 0, got %d", n+1, len(test.Nums)+2, i)
		}
	}
}
