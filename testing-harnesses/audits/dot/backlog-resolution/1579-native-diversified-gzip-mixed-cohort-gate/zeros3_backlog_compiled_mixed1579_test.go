package main

import (
	"fmt"
	"testing"
)

func TestBacklogNativeMixed1579(t *testing.T) {
	a, b := controlled1555(t), genuine1555(t)
	var rows []kcase1555
	for i := 0; i < 8; i++ {
		p := a[i].logical[:128<<10]
		rows = append(rows, kcase1555{name: fmt.Sprintf("raw-source-%02d", i), family: a[i].family, raw: p, logical: p})
		rows = append(rows, b[i])
	}
	nativePanel1555(t, "mixed-interleaved-16", rows)
}
