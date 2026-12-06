package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func writeNative(ss []sample, where string) {
	for _, s := range ss {
		if s.kind != "s2" && s.kind != "s2_holdout" && s.kind != "physical_s2" && s.kind != "libsnappy" && s.kind != "control" {
			continue
		}
		dir := filepath.Join(where, s.kind, s.name)
		if e := os.MkdirAll(dir, 0755); e != nil {
			panic(e)
		}
		for j, m := range modes {
			v := enc(s.cs, m)
			if m != "row" {
				c, e := dec(v, m, len(s.cs))
				if e != nil || len(c) != len(s.cs) {
					panic("native pricing check")
				}
				var p []byte
				for _, a := range c {
					p = canon(p, a)
				}
				if string(p) != string(s.recipe) {
					panic("native price canonical bytes")
				}
				h := uv([]byte{byte(j)}, uint64(len(c)))
				v = append(h, v...)
			}
			if e := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s.bin", m)), v, 0644); e != nil {
				panic(e)
			}
		}
	}
}
