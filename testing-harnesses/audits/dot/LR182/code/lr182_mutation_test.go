package main

import (
	"bytes"
	"testing"
)

func FuzzLR182SmallMutations(f *testing.F) {
	canonical := lr182Object(256, false)
	prefix := canonical[:len(canonical)-1]
	pad := bytes.Repeat([]byte{' '}, 16384)
	f.Add(uint8(0), []byte("{\"chunks\":[]}"))
	f.Add(uint8(1), []byte(",\"chunks\":null}"))
	f.Add(uint8(2), []byte("{\"metadata\":{\"k\":\"value\"}}"))
	f.Add(uint8(3), []byte(",\"chunks\":[{\"length\":1.2}]}"))
	f.Fuzz(func(t *testing.T, mode uint8, mutation []byte) {
		if len(mutation) > 1024 {
			return
		}
		switch mode % 4 {
		case 0:
			lr182Exact(t, mutation)
		case 1:
			lr182Exact(t, append(bytes.Clone(prefix), mutation...))
		case 2:
			lr182Exact(t, append(bytes.Clone(pad), mutation...))
		default:
			raw := bytes.Clone(canonical)
			i := int(mode) * 17 % len(raw)
			if len(mutation) > len(raw)-i {
				mutation = mutation[:len(raw)-i]
			}
			copy(raw[i:], mutation)
			lr182Exact(t, raw)
		}
	})
}
