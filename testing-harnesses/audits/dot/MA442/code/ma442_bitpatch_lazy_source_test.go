package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"testing"
)

func ma442Rawify(raw []byte, r *repObject, objects map[[32]byte][]byte) {
	for i, at := 0, 0; at < len(raw); i, at = i+1, at+bitPatchFrameSize {
		j := bitPatchMaxSourceRecords + i
		prog := append([]byte{0}, raw[at:min(len(raw), at+bitPatchFrameSize)]...)
		h := sha256.Sum256(prog)
		objects[h] = prog
		r.Members[j].SHA = h
		r.Members[j].Size = int64(len(prog))
	}
}
func TestMA442NoCopyBitPatchReads(t *testing.T) {
	raw, r, _, objects := ma430Fixture(t)
	source := map[[32]byte]bool{}
	for _, m := range r.Members[:bitPatchMaxSourceRecords] {
		source[m.SHA] = true
	}
	ma442Rawify(raw, r, objects)
	wire, e := r.marshal()
	if e != nil {
		t.Fatal(e)
	}
	id := sha256.Sum256(wire)
	objects[id] = wire
	count := 0
	src := ma429Source(func(h [32]byte) ([]byte, error) {
		if source[h] {
			count++
			t.Error("raw-only frame unexpectedly uses a source")
		}
		return objects[h], nil
	})
	env := &repEnv{Src: src, Limits: repProdLimits, Cache: newRepReadCache(4 << 20)}
	rep, e := env.loadRep(id)
	if e != nil {
		t.Fatal(e)
	}
	for _, lazy := range []bool{false, true} {
		for i := 0; i <= 40; i++ {
			off, n := 0, len(raw)
			if i > 0 {
				off = i * 33739 % (len(raw) - 4096)
				n = 4096
			}
			var got bytes.Buffer
			c := repCall{Rep: rep, ID: id, env: env}
			if e := bitPatchReadLazySources(&c, int64(off), int64(n), &got, lazy); e != nil || !bytes.Equal(got.Bytes(), raw[off:off+n]) {
				t.Fatal(e)
			}
		}
	}
	if count != 0 {
		t.Fatal(count)
	}
	t.Log("MA442 native raw-only range fixture exact and zero source reads, including seam and whole output")
}
func BenchmarkMA442NoCopyBitPatchReads(b *testing.B) {
	for _, rawOnly := range []bool{false, true} {
		raw, r, _, objects := ma430Fixture(b)
		label := "copies"
		if rawOnly {
			ma442Rawify(raw, r, objects)
			label = "raw"
		}
		wire, e := r.marshal()
		if e != nil {
			b.Fatal(e)
		}
		id := sha256.Sum256(wire)
		src := ma429Source(func(h [32]byte) ([]byte, error) { return objects[h], nil })
		env := &repEnv{Src: src, Limits: repProdLimits, Cache: newRepReadCache(4 << 20)}
		for _, l := range []struct {
			name string
			lazy bool
		}{{"layout-only", false}, {"lazy", true}} {
			b.Run(label+"/"+l.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					c := repCall{Rep: r, ID: id, env: env}
					if e := bitPatchReadLazySources(&c, 0, 4096, io.Discard, l.lazy); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
