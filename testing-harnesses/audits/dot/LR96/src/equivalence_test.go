package main

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"
)

func TestLR96DirectModel(t *testing.T) {
	methods := []func([]byte, []byte, []byte, *lzrcModel) error{
		lzrcVirtual158, lzrcVirtualFastCopy196, lzrcVirtualFastPrev196, lzrcVirtualFastBoth196, lzrcVirtualPeriodic16, lzrcVirtualPeriodic40,
	}
	input := shapes158(t)
	var cells, errorCells int
	for _, x := range input {
		for _, n := range []int{len(x.stream), len(x.stream) - 1, len(x.stream) / 2, 0} {
			b := bytes.Clone(x.dict)
			b = append(b, make([]byte, len(x.input))...)
			model := x.model
			expect := lzrcDecode(b, len(x.dict), x.stream[:n], &model)
			if expect != nil {
				errorCells++
			}
			for i, f := range methods {
				dst := make([]byte, len(x.input))
				m := x.model
				e := f(dst, x.dict, x.stream[:n], &m)
				if (e == nil) != (expect == nil) {
					t.Fatalf("%s %d %d differs on clean/truncated stream: %v vs %v", x.name, n, i, e, expect)
				}
				if expect == nil && (!bytes.Equal(dst, b[len(x.dict):]) || !reflect.DeepEqual(m, model)) {
					t.Fatalf("%s %d model or output differs", x.name, i)
				}
				cells++
			}
		}
	}
	fmt.Printf("LR96EQUIV streams=%d comparisons=%d truncated_refusals=%d\n", len(input), cells, errorCells)
}
