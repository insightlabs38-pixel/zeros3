package main

import (
	"bytes"
	"fmt"
	"sort"
	"testing"
)

func pairs70(xs [][]byte) (pre, a, d int) {
	for i := 1; i < len(xs); i++ {
		x, y := xs[i-1], xs[i]
		c := bytes.Compare(x, y)
		if c <= 0 {
			a++
		}
		if c >= 0 {
			d++
		}
		pre += pref70(x, y)
	}
	return
}
func TestLR70Order(t *testing.T) {
	fmt.Println("ORDER\tfile\tfields\torig_prefix\torig_suffix\tprefix_ascending\tprefix_descending\tsuffix_ascending\tsuffix_descending\tsorted_prefix\tsorted_suffix\ttrailing_extra_NUL_B")
	for _, x := range corpus70(t) {
		all := bytes.Split(x.Raw, []byte{0})
		var xs, rs [][]byte
		for _, q := range all {
			if len(q) > 0 {
				xs = append(xs, q)
				rs = append(rs, rev70(q))
			}
		}
		p, a, d := pairs70(xs)
		s, ra, rd := pairs70(rs)
		sort.Slice(xs, func(i, j int) bool { return bytes.Compare(xs[i], xs[j]) < 0 })
		sort.Slice(rs, func(i, j int) bool { return bytes.Compare(rs[i], rs[j]) < 0 })
		ps, _, _ := pairs70(xs)
		ss, _, _ := pairs70(rs)
		trail := 0
		for i := len(x.Raw) - 1; i >= 0 && x.Raw[i] == 0; i-- {
			trail++
		}
		// Count final NUL run excluding the first terminator; do not infer
		// whether the additional literal zeros are semantically unused.
		fmt.Printf("ORDER\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", x.Name, len(xs), p, s, a, d, ra, rd, ps, ss, max(0, trail-1))
	}
}
