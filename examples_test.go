package iterr_test

import (
	"fmt"
	"io"

	"vimagination.zapto.org/iterr"
)

func Example() {
	ii := iterr.NewIter(func(yield func(int) bool) error {
		for n := range 3 {
			if !yield(n) {
				return nil
			}
		}

		return io.EOF
	})

	for v := range ii.Iter {
		fmt.Println(v, ii.Error)
	}

	fmt.Println(ii.Error)

	ii = iterr.NewIter(func(yield func(int) bool) error {
		for n := range 5 {
			if !yield(n * n) {
				return nil
			}
		}

		return io.EOF
	})

	fmt.Println(ii.ForEach(func(v int) error {
		fmt.Println(v)

		if v > 4 {
			return io.ErrUnexpectedEOF
		}

		return nil
	}))

	// Output:
	// 0 <nil>
	// 1 <nil>
	// 2 <nil>
	// EOF
	// 0
	// 1
	// 4
	// 9
	// unexpected EOF
}
