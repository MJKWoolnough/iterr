# iterr

[![CI](https://github.com/MJKWoolnough/iterr/actions/workflows/go-checks.yml/badge.svg)](https://github.com/MJKWoolnough/byteio/actions)
[![Go Reference](https://pkg.go.dev/badge/vimagination.zapto.org/iterr.svg)](https://pkg.go.dev/vimagination.zapto.org/byteio)

--
    import "vimagination.zapto.org/iterr"

Package iterr implements iterator-like types that return errors.

## Highlights

 - Simple wrappers around stdlib iter package.
 - Iter types can be used with native for loops or via ForEach method.
 - Provides Go style error returns for robust iterators.

## Usage

```go
package main

import (
	"fmt"
	"io"

	"vimagination.zapto.org/iterr"
)

func main() {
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
```

## Documentation

Full API docs can be found at:

https://pkg.go.dev/vimagination.zapto.org/iterr
