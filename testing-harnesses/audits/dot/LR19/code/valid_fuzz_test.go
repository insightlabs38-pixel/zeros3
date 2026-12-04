package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"testing"
)

func FuzzLR19ValidRootProjection(f *testing.F) {
	f.Add([]byte{0, 1, 255})
	f.Add([]byte{9, 128, 32, 7, 0, 99, 18, 22, 55, 1})
	f.Add(bytes.Repeat([]byte{17}, 80))
	f.Fuzz(func(t *testing.T, p []byte) {
		if len(p) == 0 {
			return
		}
		if len(p) > 160 {
			p = p[:160]
		}
		count := 120 + (int(p[0])+len(p))%27
		r := &repRoot{ManifestUUID: "proof-control", Rep: sha256.Sum256([]byte("recipe")), ObjSHA: sha256.Sum256(p), ObjSize: 1 << 29, Descs: make(map[[32]byte]*repDesc, count)}
		ids := make([][32]byte, 0, count)
		for i := 0; i < count; i++ {
			hint := p[i%len(p)]
			id := sha256.Sum256(binary.AppendUvarint([]byte{hint}, uint64(i)))
			ids = append(ids, id)
			d := &repDesc{Size: repDirectMax, Refs: []repChunkRef{{Len: repDirectMax, SHA: sha256.Sum256(id[:])}}}
			for j := 0; j < int(hint%9)+1; j++ {
				n := uint32(p[(i+j)%len(p)])*257 + 1
				d.Size += int64(n)
				d.Refs = append(d.Refs, repChunkRef{Len: n, SHA: sha256.Sum256(binary.AppendUvarint(id[:], uint64(j)))})
			}
			r.Descs[id] = d
		}
		wire, e := r.marshal()
		if e != nil {
			t.Fatal(e)
		}
		a, e := unmarshalRepRootView(bytes.Clone(wire), true)
		if e != nil {
			t.Fatal(e)
		}
		if (a.readOnlyDesc != nil) != (count >= 128) || a.ObjSHA != r.ObjSHA || a.Rep != r.Rep {
			t.Fatal("wrong selected representation or root metadata")
		}
		for i, id := range ids {
			if (i+int(p[0]))%11 != 0 {
				continue
			}
			want := r.Descs[id]
			if x := a.readOnlyDesc; x != nil {
				pos, ok := x.offset(id)
				if !ok {
					t.Fatal("lost identity")
				}
				d, _, e := parseRepDesc(x.body[pos:])
				if e != nil || !bytes.Equal(want.appendTo(nil), d.appendTo(nil)) {
					t.Fatal("changed descriptor", e)
				}
				if _, found := x.offset(sha256.Sum256(id[:])); found {
					t.Fatal("nonmember admitted")
				}
			} else if d := a.Descs[id]; d == nil || !bytes.Equal(want.appendTo(nil), d.appendTo(nil)) {
				t.Fatal("fallback differs")
			}
		}
	})
}
