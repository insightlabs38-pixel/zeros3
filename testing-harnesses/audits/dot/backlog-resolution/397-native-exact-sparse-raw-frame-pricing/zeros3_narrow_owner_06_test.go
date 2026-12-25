package main

// Exact owner test helper declarations extracted from zeros3_df81_test.go.
import (
	"slices"
)

type df81Case struct {
	name   string
	bases  [][]byte
	target []byte
}

func df81Cases() []df81Case {
	older, base, target := df16History(81, 1<<20)
	rb, rt := df25Reloc(81, 400<<10)
	rnd := genRandomBytes(81, 300<<10)
	return []df81Case{
		{"json", [][]byte{base, older}, target},
		{"reloc", [][]byte{rb}, rt},
		{"random-insert", [][]byte{rnd}, slices.Concat(rnd[:100<<10], genRandomBytes(82, 3000), rnd[100<<10:])},
		{"unrelated", [][]byte{rnd}, genRandomBytes(83, 200<<10)},
	}
}

func df81Opts() map[string]xdEncOpts {
	def := (AuthPolicy{}).norm().xdOpts()
	all := def
	all.coding, all.dict, all.altSpan, all.altProgram = true, true, 32<<10, 0
	noDemote := def
	noDemote.demote = false
	small := def
	small.span, small.program = 16<<10, 4<<10
	dict := def
	dict.coding, dict.dict, dict.resid, dict.demote = true, true, false, false
	return map[string]xdEncOpts{"default": def, "all": all, "nodemote": noDemote, "small": small, "dict": dict}
}
