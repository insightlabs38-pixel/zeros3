// Test-only derived package declaration from buildbarn/go-cdc v0.0.10. Apache-2.0; see UPSTREAM-LICENSE and upstream-pins.tsv.
package main

import (
	"bufio"
)

// Peeker is used by implementations of ContentDefinedChunker to access
// data that needs to be chunked.
type Peeker interface {
	Discard(n int) (int, error)
	Peek(n int) ([]byte, error)
}

var _ Peeker = (*bufio.Reader)(nil)
