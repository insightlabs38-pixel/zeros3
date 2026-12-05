package main

import "sync"

var ma61Measure struct {
	sync.Mutex
	active bool
	result [5]int
}

func ma61Cycles(n, k, levels int) {
	ma61Measure.Lock()
	defer ma61Measure.Unlock()
	if !ma61Measure.active {
		return
	}
	a := &ma61Measure.result
	a[0]++
	if levels > 0 {
		a[1]++
	}
	a[2] = max(a[2], n)
	a[3] = max(a[3], k)
	a[4] = max(a[4], levels)
}
func ma61CycleCounter() func() [5]int {
	ma61Measure.Lock()
	ma61Measure.active, ma61Measure.result = true, [5]int{}
	ma61Measure.Unlock()
	return func() [5]int {
		ma61Measure.Lock()
		defer ma61Measure.Unlock()
		ma61Measure.active = false
		return ma61Measure.result
	}
}
