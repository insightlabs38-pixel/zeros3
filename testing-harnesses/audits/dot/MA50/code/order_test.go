package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"testing"
)

func ma50Depths(n int, shape string) ([][32]byte, map[[32]byte]byte, uint8) {
	files := make([][32]byte, n)
	depth := make(map[[32]byte]byte, n)
	var levels uint8
	for i := range files {
		files[i] = sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(i)))
		if shape == "empty" || shape == "missing" && i%7 == 2 {
			continue
		}
		d := byte(i % (authHardDepth + 1))
		if shape == "uniform" {
			d = 2
		}
		if shape == "skewed" && i%1024 != 0 {
			d = 0
		}
		depth[files[i]] = d
		levels |= 1 << d
	}
	slices.SortFunc(files, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	return files, depth, levels
}
func ma50Oracle(depth map[[32]byte]byte) [][32]byte {
	var v [][32]byte
	for k := range depth {
		v = append(v, k)
	}
	slices.SortFunc(v, func(a, b [32]byte) int { return cmp.Or(cmp.Compare(depth[b], depth[a]), bytes.Compare(a[:], b[:])) })
	return v
}

func TestMA50RetirementOrder(t *testing.T) {
	var cases, entries int
	h := sha256.New()
	for _, n := range []int{0, 1, 3, 33, 1024, 8193, 65536} {
		for _, s := range []string{"uniform", "mixed", "missing", "skewed", "empty"} {
			f, d, mask := ma50Depths(n, s)
			want := ma50Oracle(d)
			for _, stop := range []int{-1, 0, len(want) / 2, len(want) - 1, len(want)} {
				bad := errors.New("stop at retirement callback")
				var got [][32]byte
				e := ma50Visit(f, d, mask, func(id [32]byte) error {
					if len(got) == stop {
						return bad
					}
					got = append(got, id)
					return nil
				})
				if (stop >= 0 && stop < len(want)) != errors.Is(e, bad) {
					t.Fatalf("error cursor n=%d s=%s stop=%d err=%v", n, s, stop, e)
				}
				view := want
				if stop >= 0 && stop < len(want) {
					view = want[:stop]
				}
				if !slices.Equal(view, got) {
					t.Fatalf("order n=%d s=%s stop=%d got/want lengths %d/%d", n, s, stop, len(got), len(view))
				}
				cases++
				entries += len(got)
				fmt.Fprintf(h, "%d %s %d %d\n", n, s, stop, len(got))
				for _, id := range got {
					h.Write(id[:])
				}
			}
		}
	}
	t.Logf("MA50ORDER cases=%d entries=%d sha=%x", cases, entries, h.Sum(nil))
}

var ma50Sink uint64

func BenchmarkMA50Order(b *testing.B) {
	for _, n := range []int{64, 4096, 65536, 262144} {
		for _, s := range []string{"uniform", "mixed", "missing", "skewed"} {
			b.Run(fmt.Sprintf("N%d/%s", n, s), func(b *testing.B) {
				f, d, mask := ma50Depths(n, s)
				b.ReportAllocs()
				for b.Loop() {
					h := uint64(0)
					if e := ma50Visit(f, d, mask, func(id [32]byte) error {
						h = h*197 + binary.LittleEndian.Uint64(id[:8])
						return nil
					}); e != nil {
						b.Fatal(e)
					}
					ma50Sink = h
				}
			})
		}
	}
}
