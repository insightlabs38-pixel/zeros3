package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"testing"
)

func ma430Fixture(t testing.TB) ([]byte, *repObject, [32]byte, map[[32]byte][]byte) {
	t.Helper()
	const n = 4096
	const sz = 1024
	objects := map[[32]byte][]byte{}
	r := &repObject{Kind: repKindBitPatch, Size: 6 * bitPatchFrameSize, Recipe: binary.AppendUvarint(nil, n)}
	emit := func(b []byte) {
		id := sha256.Sum256(b)
		objects[id] = b
		r.Members = append(r.Members, repMember{Role: repStored, Size: int64(len(b)), SHA: id})
	}
	base := make([]byte, n*sz)
	_, _ = rand.New(rand.NewSource(430)).Read(base)
	for i := 0; i < len(base); i += sz {
		emit(base[i : i+sz])
	}
	raw := make([]byte, 0, r.Size)
	for i := range 6 {
		program := []byte{1}
		var frame []byte
		count := 32
		if i%2 == 1 {
			count = 512
		}
		for j := range count {
			block := i*727 + j%2
			if i%2 == 1 {
				block = i*721 + j
			}
			length := bitPatchFrameSize / count
			off := (block % n) * sz
			program = binary.AppendUvarint(program, uint64(length*2+1))
			program = binary.AppendUvarint(program, uint64(off*8))
			frame = append(frame, base[off:off+length]...)
		}
		emit(program)
		sum := sha256.Sum256(frame)
		r.Recipe = append(r.Recipe, sum[:]...)
		raw = append(raw, frame...)
	}
	wire, e := r.marshal()
	if e != nil {
		t.Fatal(e)
	}
	id := sha256.Sum256(wire)
	objects[id] = wire
	return raw, r, id, objects
}
func TestMA430BitPatchReplay(t *testing.T) {
	raw, _, id, objects := ma430Fixture(t)
	var hits map[[32]byte]int
	fetch := func(h [32]byte) ([]byte, error) {
		hits[h]++
		p, ok := objects[h]
		if !ok {
			return nil, fmt.Errorf("unknown")
		}
		return p, nil
	}
	env := &repEnv{Src: ma429Source(fetch), Limits: repProdLimits, Cache: newRepReadCache(4 << 20)}
	hits = map[[32]byte]int{}
	r, e := env.loadRep(id)
	if e != nil {
		t.Fatal(e)
	}
	check := func(off, n int) {
		t.Helper()
		var orig map[[32]byte]int
		for i, fn := range []func(*repCall, int64, int64, io.Writer) error{ma430ReferenceRead, bitPatchRead} {
			hits = map[[32]byte]int{}
			var got bytes.Buffer
			c := repCall{Rep: r, ID: id, env: env}
			if e := fn(&c, int64(off), int64(n), &got); e != nil || !bytes.Equal(got.Bytes(), raw[off:off+n]) {
				t.Fatal(off, n, i, e)
			}
			if i == 0 {
				orig = hits
			} else {
				if len(orig) != len(hits) {
					t.Fatal("different number of I/O keys", off, n)
				}
				for h, v := range orig {
					if hits[h] != v {
						t.Fatal("source work changed", off, n, h)
					}
				}
			}
		}
	}
	check(0, len(raw))
	check(0, 0)
	check(len(raw), 0)
	for i := range 6 {
		check(i*bitPatchFrameSize, 4096)
		if i > 0 {
			check(i*bitPatchFrameSize-1025, 4096)
		}
	}
	for i := range 48 {
		off := i * 1229 % (len(raw) - 4096)
		check(off, 4096)
	}
	t.Log("MA430 exact verified whole, seams, tails and 4KiB ranges; identical source and program I/O calls")
}
func BenchmarkMA430BitPatchReplay(b *testing.B) {
	raw, r, id, objects := ma430Fixture(b)
	fetch := func(h [32]byte) ([]byte, error) { return objects[h], nil }
	env := &repEnv{Src: ma429Source(fetch), Limits: repProdLimits, Cache: newRepReadCache(4 << 20)}
	for _, lane := range []struct {
		name string
		read func(*repCall, int64, int64, io.Writer) error
	}{{"reference", ma430ReferenceRead}, {"candidate", bitPatchRead}} {
		for _, s := range []struct {
			name   string
			off, n int
		}{{"sparse4k", 0, 4096}, {"dense4k", 32768, 4096}, {"whole", 0, len(raw)}} {
			b.Run(s.name+"/"+lane.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					c := repCall{Rep: r, ID: id, env: env}
					if e := lane.read(&c, int64(s.off), int64(s.n), io.Discard); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
