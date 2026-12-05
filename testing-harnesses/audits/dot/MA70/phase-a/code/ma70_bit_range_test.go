package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"slices"
	"testing"
)

type m70BitStore struct {
	p           map[[32]byte][]byte
	calls, body int64
}

func (s *m70BitStore) add(p []byte) repMember {
	id := sha256.Sum256(p)
	s.p[id] = p
	return repMember{Role: repStored, SHA: id, Size: int64(len(p))}
}
func (s *m70BitStore) Size(k [32]byte) (int64, error) {
	if x, ok := s.p[k]; ok {
		return int64(len(x)), nil
	}
	return 0, errRepMissing
}
func (s *m70BitStore) ReadAt(k [32]byte, p []byte, off int64) (int, error) {
	s.calls++
	x, ok := s.p[k]
	if !ok {
		return 0, errRepMissing
	}
	if off < 0 || off > int64(len(x)) {
		return 0, io.EOF
	}
	n := copy(p, x[off:])
	s.body += int64(n)
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func m70NativeBit(t testing.TB, size, memberSize, rawEvery int) (*m70BitStore, *repCall, []byte) {
	t.Helper()
	src := m70Random(size+1, 53)
	expected := m70Shift(src, 3)
	store := &m70BitStore{p: map[[32]byte][]byte{}}
	r := repObject{Kind: repKindBitPatch, Size: int64(size)}
	for i := 0; i < len(src); i += memberSize {
		r.Members = append(r.Members, store.add(src[i:min(len(src), i+memberSize)]))
	}
	r.Recipe = binary.AppendUvarint(nil, uint64(len(r.Members)))
	for i := 0; i < len(expected); i += bitPatchFrameSize {
		n := min(len(expected)-i, bitPatchFrameSize)
		p := []byte{1}
		if rawEvery != 0 && i/bitPatchFrameSize%rawEvery == 0 {
			p = append([]byte{0}, expected[i:i+n]...)
		} else {
			for a := 0; a < n; a += 128 {
				p = binary.AppendUvarint(p, uint64(min(n-a, 128)*2+1))
				p = binary.AppendUvarint(p, uint64((i+a)*8+3))
			}
		}
		r.Members = append(r.Members, store.add(p))
		h := sha256.Sum256(expected[i : i+n])
		r.Recipe = append(r.Recipe, h[:]...)
	}
	encoded, e := r.marshal()
	if e != nil {
		t.Fatal(e)
	}
	env := &repEnv{Src: store, Limits: repProdLimits}
	obj := store.add(encoded)
	call, e := env.open(obj.SHA)
	if e != nil {
		t.Fatal(e)
	}
	if n, sha, e := env.reconstruct(obj.SHA, io.Discard); e != nil || n != int64(size) || sha != sha256.Sum256(expected) {
		t.Fatalf("full proof size=%d sha=%x err=%v", n, sha, e)
	}
	return store, call, expected
}

type m70ShortWriter struct{}

func (m70ShortWriter) Write(p []byte) (int, error) { return max(0, len(p)-1), nil }

func TestMA70BitRange(t *testing.T) {
	for _, s := range []int{256, 512, 4096} {
		for _, rawEvery := range []int{0, 3} {
			t.Run(fmt.Sprintf("%d/%d", s, rawEvery), func(t *testing.T) {
				_, call, expected := m70NativeBit(t, 768<<10, s, rawEvery)
				points := []int{0, 127, 128, 511, 4095, 4096, (32 << 10) - 1, 32 << 10, (96 << 10) - 1, len(expected) - 17, len(expected)}
				for _, a := range points {
					for _, n := range []int{0, 1, 128, 4096, 64 << 10, len(expected)} {
						if a+n > len(expected) {
							continue
						}
						call.work = nil
						var w bytes.Buffer
						e := bitPatchRead(call, int64(a), int64(n), &w)
						if e != nil || !bytes.Equal(w.Bytes(), expected[a:a+n]) {
							t.Fatalf("%d %d: %v", a, n, e)
						}
					}
				}
				call.work = nil
				if e := bitPatchRead(call, 15, 31, m70ShortWriter{}); e != io.ErrShortWrite {
					t.Fatalf("short writer: %v", e)
				}
			})
		}
	}
}

func BenchmarkMA70BitRange(b *testing.B) {
	for _, size := range []int{256, 4096} {
		for _, count := range []int{128, 64 << 10, 768 << 10} {
			b.Run(fmt.Sprintf("member=%d/read=%d", size, count), func(b *testing.B) {
				store, c, expected := m70NativeBit(b, 768<<10, size, 0)
				a := min(48791, len(expected)-count)
				var w bytes.Buffer
				w.Grow(count)
				store.calls, store.body = 0, 0
				b.ReportAllocs()
				b.SetBytes(int64(count))
				for b.Loop() {
					c.work = nil
					w.Reset()
					if e := bitPatchRead(c, int64(a), int64(count), &w); e != nil || !bytes.Equal(w.Bytes(), expected[a:a+count]) {
						b.Fatalf("exact range: %v", e)
					}
				}
				b.ReportMetric(float64(store.body)/float64(b.N), "bodyB/op")
				b.ReportMetric(float64(store.calls)/float64(b.N), "srcCalls/op")
			})
		}
	}
}

func BenchmarkMA70IndexCorpus(b *testing.B) {
	for _, family := range []string{"zip-deflate", "gzip", "exe", "zip-stored", "zip-tail-repeat"} {
		b.Run(family, func(b *testing.B) {
			kind := family
			if kind == "zip-tail-repeat" {
				kind = "zip-stored"
			}
			x, _ := l43Object(b, kind)
			x = slices.Clone(x[:min(1<<20, len(x))])
			if family == "zip-tail-repeat" {
				for n := len(x) / 2; n < len(x); n++ {
					x[n] = byte(n % 29)
				}
			}
			cfg := gf2MatchConfig{alignments: 8, stride: 4, minimum: 8, extendBack: true, relative: true}
			b.SetBytes(int64(len(x)))
			b.ReportAllocs()
			var entries int
			for b.Loop() {
				index := gf2IndexSource(x, cfg)
				entries = len(index)
			}
			b.ReportMetric(float64(entries), "keys")
		})
	}
}
