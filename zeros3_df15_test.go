package main

import "encoding/binary"

// df15Prog serializes ops exactly as one xd frame program.
func df15Prog(ops []xdOp) []byte {
	var prog []byte
	for _, o := range ops {
		if o.base < 0 {
			prog = binary.AppendUvarint(append(prog, 0), uint64(len(o.lit)))
			prog = append(prog, o.lit...)
			continue
		}
		prog = binary.AppendUvarint(append(prog, 1, 0), uint64(o.off))
		prog = binary.AppendUvarint(prog, uint64(o.n))
	}
	return prog
}
