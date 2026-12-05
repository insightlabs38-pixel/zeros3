// Compile only against the temporary instrumentation copy.
package main

import (
	"fmt"
	"testing"
)

func TestMA76QuantScoredRows(t *testing.T) {
	for _, miss := range []bool{false, true} {
		e := ma76Quant(t, ncNumcoreDQ4_0, 96, 5, 2, ncNumcoreDF32, miss)
		tt := &e.lay.T[0]
		_, _, _, n, cols, rows, _ := ncNumcore_qgeom(tt)
		vs := e.quantVariants(0, tt, n, cols)
		var used [2]int64
		for i, cut := range []bool{false, true} {
			ma76QRows = 0
			if _, _, err := e.quantCounts(tt, vs, rows, cut); err != nil {
				t.Fatal(err)
			}
			used[i] = ma76QRows
		}
		fmt.Printf("ma76-qrows miss=%v variants=%d rows=%d full_attempted_rows=%d bounded_attempted_rows=%d\n", miss, len(vs), rows, used[0], used[1])
		if (!miss && used[1] >= used[0]) || (miss && used[1] != used[0]) {
			t.Fatal("unexpected bound effect", used)
		}
	}
}
