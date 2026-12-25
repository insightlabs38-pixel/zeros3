package main

import (
	"fmt"
	"sort"
)

type route768Item struct {
	key string
	run int
}
type route768 struct {
	m      map[string]int
	sorted []route768Item
}

func route768Build(runs []*run766, j int, sorted bool) route768 {
	m := map[string]int{}
	for k := 1; k < len(runs); k++ {
		for _, b := range runs[k].meta.Keys[j] {
			m[string(b)] = k
		}
	}
	if !sorted {
		return route768{m: m}
	}
	a := make([]route768Item, 0, len(m))
	for k, v := range m {
		a = append(a, route768Item{k, v})
	}
	sort.Slice(a, func(i, j int) bool { return a[i].key < a[j].key })
	return route768{sorted: a}
}
func (r route768) lookup(runs []*run766, j int, key string) ([]byte, bool, error) {
	k := 0
	if r.m != nil {
		k = r.m[key]
	} else {
		i := sort.Search(len(r.sorted), func(i int) bool { return r.sorted[i].key >= key })
		if i < len(r.sorted) && r.sorted[i].key == key {
			k = r.sorted[i].run
		}
	}
	p, ok, e := runs[k].tab(j).get(key)
	if e != nil {
		return nil, false, e
	}
	if !ok {
		if k != 0 {
			return nil, false, fmt.Errorf("verified route missing row")
		}
		return nil, false, nil
	}
	if len(p) == 0 {
		return nil, false, fmt.Errorf("run envelope")
	}
	if p[0] == 0 {
		return nil, false, nil
	}
	return p[1:], true, nil
}
