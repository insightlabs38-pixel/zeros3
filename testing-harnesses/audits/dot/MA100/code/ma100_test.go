package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

func ma100IDs(n, shared int) []repIXIdentity {
	a := make([]repIXIdentity, n)
	for i := range a {
		a[i] = sha256.Sum256([]byte(fmt.Sprint(i)))
		clear(a[i][:shared])
	}
	return a
}
func ma100Err(a, b error) bool { return fmt.Sprint(a) == fmt.Sprint(b) }
func TestMA100Prefix(t *testing.T) {
	count := 0
	for _, n := range []int{0, 1, 2, 31, 255, 511, 512, 513, 4096} {
		for _, shared := range []int{0, 1, 5, 24, 30, 31} {
			ids := ma100IDs(n, shared)
			if n > 3 {
				ids[n-1] = ids[3]
			}
			for k := 1; k <= 4; k++ {
				x, y := repIXNewPrefixIndex(ids, k), ma100NewPrefix(ids, k)
				if x.Collisions() != y.Collisions() || !slices.Equal(x.widths, y.widths) || !slices.Equal(x.order, y.order) {
					t.Fatal(n, k, shared, "geometry")
				}
				check := func(b []byte) {
					a, ar, ae := x.Get(b)
					w, wr, we := y.Get(b)
					if a != w || !bytes.Equal(ar, wr) || (ar == nil) != (wr == nil) || !ma100Err(ae, we) {
						t.Fatalf("n=%d k=%d shared=%d input %x got %d/%x/%v want %d/%x/%v", n, k, shared, b, a, ar, ae, w, wr, we)
					}
					count++
				}
				check(nil)
				for i := range ids {
					a, ae := x.Put(nil, uint32(i))
					w, we := y.Put(nil, uint32(i))
					if !bytes.Equal(a, w) || !ma100Err(ae, we) {
						t.Fatal("put", i)
					}
					check(a)
					if len(a) > 0 {
						check(a[:len(a)-1])
						check(append(bytes.Clone(a), 0xff, 0x03, 0xcc))
						check(append(bytes.Clone(a), 0, 0, 0))
					}
				}
				rng := rand.New(rand.NewSource(int64(n + shared + k)))
				for m := 0; m < 48; m++ {
					b := make([]byte, m%39)
					rng.Read(b)
					check(b)
				}
			}
		}
	}
	t.Logf("exact prefix input comparisons: %d", count)
}

func TestMA100Components(t *testing.T) {
	rng := rand.New(rand.NewSource(3100))
	count := 0
	for _, n := range []int{0, 1, 6, 8, 16, 32, 33, 64} {
		for trial := 0; trial < 160; trial++ {
			pp := make([]byte, trial)
			rng.Read(pp)
			ss := make([][]byte, n)
			for j := range ss {
				ss[j] = make([]byte, (trial+j*11)%141)
				rng.Read(ss[j])
			}
			a, w := repIXPackComp(pp, ss), ma100repIXPackComp(pp, ss)
			if !bytes.Equal(a, w) {
				t.Fatalf("packed layout changed n=%d", n)
			}
			b := bytes.Clone(w)
			if len(b) > 0 {
				b[(trial*29)%len(b)] ^= byte(1 + trial)
			}
			for _, data := range [][]byte{a, b, w[:len(w)/2], w[:0], append(bytes.Clone(w), 0)} {
				ap, as, ae := repIXSplitComp(data, n)
				wp, ws, we := ma100repIXSplitComp(data, n)
				if !ma100Err(ae, we) || !bytes.Equal(ap, wp) || len(as) != len(ws) || (as == nil) != (ws == nil) {
					t.Fatal("split geometry", n, ae, we)
				}
				for i := range as {
					if !bytes.Equal(as[i], ws[i]) {
						t.Fatal("split bytes", i)
					}
				}
				if n == repDXnumStream {
					p, streams, e := repDXSplitComp(data)
					if ae == nil {
						if e != nil || !bytes.Equal(p, wp) {
							t.Fatal("DEX payload", e)
						}
						for i := range streams {
							if !bytes.Equal(streams[i], ws[i]) {
								t.Fatal("DEX stream", i)
							}
						}
					} else if e == nil {
						t.Fatal("DEX lost malformed result")
					}
				}
				count++
			}
		}
	}
	t.Logf("component framing comparisons: %d", count)
}

func TestMA100Reserve(t *testing.T) {
	for _, l := range []int64{-1, 0, 1, 64 << 20, 1 << 62, 1<<63 - 1} {
		for _, used := range []int64{-1, 0, 1, 64 << 20, 1 << 62, 1<<63 - 1} {
			for _, n := range []int64{-1, 0, 1, 7, 1 << 62, 1<<63 - 1} {
				got := used
				want := n >= 0 && used >= 0 && l >= 0 && uint64(used)+uint64(n) <= uint64(l)
				if repStructuredReserve(&got, n, l) != want || (want && got != used+n) || (!want && got != used) {
					t.Fatal(l, used, n)
				}
				got = used
				e := repStructuredZstdInspect(&got, n, l)
				if want && e != nil || !want && !errors.Is(e, errRepLimit) {
					t.Fatal(e, l, used, n)
				}
			}
		}
	}
}

var ma100Out []byte
var ma100Sink int
var ma100Index *repIXPrefixIndex

func BenchmarkMA100Prefix(b *testing.B) {
	for _, n := range []int{64, 511, 4096, 65536} {
		for _, coll := range []int{0, 1, 5, 30} {
			ids := ma100IDs(n, coll)
			b.Run(fmt.Sprintf("build/%d/%d", n, coll), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					ma100Index = repIXNewPrefixIndex(ids, 2)
				}
			})
			ix := repIXNewPrefixIndex(ids, 2)
			b.Run(fmt.Sprintf("get/%d/%d", n, coll), func(b *testing.B) {
				any := make([][]byte, 8192)
				rng := rand.New(rand.NewSource(100))
				for i := range any {
					a, _ := ix.Put(nil, uint32(rng.Intn(n)))
					any[i] = append(a, byte(i>>6), byte(i))
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					v, _, e := ix.Get(any[i%len(any)])
					if e != nil && coll != 30 {
						b.Fatal(e)
					}
					ma100Sink = int(v)
				}
			})
		}
	}
}
func BenchmarkMA100Components(b *testing.B) {
	for _, p := range []int{256, 8192, 65536, 262144} {
		fields := make([][]byte, repDXnumStream)
		for i := range fields {
			fields[i] = make([]byte, p/(12+i))
		}
		payload := make([]byte, p)
		b.Run(fmt.Sprintf("pack/%d", p), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				ma100Out = repIXPackComp(payload, fields)
			}
		})
		c := repIXPackComp(payload, fields)
		b.Run(fmt.Sprintf("split/%d", p), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				x, s, e := repDXSplitComp(c)
				if e != nil {
					b.Fatal(e)
				}
				ma100Sink = len(x) + len(s[1])
			}
		})
	}
}
