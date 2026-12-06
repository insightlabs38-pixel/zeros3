package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

type mode154 struct {
	name string
	f    func(*packCompressor, []byte) ([]byte, byte)
}

var variants154 = []mode154{
	{"base", (*packCompressor).encode154base}, {"limits", (*packCompressor).encode154limits},
	{"single", (*packCompressor).encode154single}, {"proof", (*packCompressor).encode154proof},
	{"lazy", (*packCompressor).encode154lazy}, {"all", (*packCompressor).encode154all},
}

func new154() *packCompressor {
	c := newBlockCompressor(true, nativeBlockLog)
	c.native = true
	return c
}

func noise154(n int, seed int64, alpha int) []byte {
	data := make([]byte, n)
	r := rand.New(rand.NewSource(seed))
	for i := range data {
		data[i] = byte(r.Intn(alpha))
	}
	return data
}
func shapes154(includeMore bool) []struct {
	name string
	data []byte
} {
	type lane = struct {
		name string
		data []byte
	}
	q := []lane{
		{"tiny", noise154(61, 84353, 256)}, {"one-noise", noise154(64<<10, 94385, 256)},
		{"multi-noise", noise154(256<<10, 56789, 256)},
		{"near-uniform", noise154(128<<10, 34791, 235)}, {"good", b5Text(2371, 128<<10)},
	}
	if includeMore {
		periodic := make([]byte, 64<<10)
		for i := range periodic {
			periodic[i] = byte(i)
		}
		q = append(q, lane{"zero", nil}, lane{"periodic", periodic}, lane{"tail-accepted", append(noise154(64<<10, 990, 256), b5Text(730, 64<<10)...)})
		for _, n := range []int{1, 63, 71, 72, 73, 81, 511, 512, 513, 65535, 65537, 131073} {
			q = append(q, lane{fmt.Sprint(n), noise154(n, int64(n)*5189, 256)})
		}
	}
	return q
}

func TestMA154EncodedParity(t *testing.T) {
	src := shapes154(true)
	if dir := os.Getenv("MA154_REAL_INPUTS"); dir != "" {
		files, e := filepath.Glob(filepath.Join(dir, "*.bin"))
		if e != nil || len(files) < 20 {
			t.Fatal("real high-entropy input fixture missing", e, len(files))
		}
		for _, path := range files {
			data, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			src = append(src, struct {
				name string
				data []byte
			}{filepath.Base(path), data})
		}
	}
	a, b := newNativeDict(b5Text(92191, 7<<10), nil), newNativeDict(b5Text(81562, 12<<10), nil)
	if a == nil || b == nil {
		t.Fatal("dictionary control did not build")
	}
	dicts := []*packDict{nil, a, b, nil, b, a}
	lookup := func(k [32]byte) (packDictValue, error) {
		for _, d := range dicts {
			if d != nil && d.sha == k {
				return packDictValue{data: d.data, model: d.model, wins: newDictWins(d.data)}, nil
			}
		}
		return packDictValue{}, fmt.Errorf("fixture dictionary absent")
	}
	stock := new154()
	cs := make([]*packCompressor, len(variants154))
	for i := range cs {
		cs[i] = new154()
	}
	for j, row := range src {
		for dial := range dicts {
			d := dicts[(j+dial)%len(dicts)]
			stock.blk = d
			want, codec := stock.encode(row.data)
			sum := sha256.Sum256(row.data)
			for i, v := range variants154 {
				c := cs[i]
				c.blk = d
				got, k := v.f(c, row.data)
				if codec != k || !bytes.Equal(want, got) {
					t.Fatal("stored bytes differ", row.name, j, dial, v.name, codec, k, len(want), len(got))
				}
				if len(row.data) == 0 {
					continue
				}
				plain, e := decodePackPayloadD(k, got, uint32(len(row.data)), sum, nil, lookup, true)
				if e != nil || !bytes.Equal(row.data, plain) {
					t.Fatal("decode mismatch", row.name, dial, v.name, e)
				}
			}
		}
	}
	fmt.Printf("PARITY154\t%d\t%d\t%d\n", len(src), len(dicts), len(variants154))
}

var stored154 []byte

func BenchmarkMA154(b *testing.B) {
	for _, s := range shapes154(false) {
		for _, m := range variants154 {
			for _, heat := range []string{"warm", "new"} {
				b.Run(s.name+"/"+m.name+"/"+heat, func(b *testing.B) {
					b.ReportAllocs()
					c := new154()
					if heat == "warm" {
						// Reuse a compressor that already emitted a native record.
						_, _ = m.f(c, b5Text(7911, 128<<10))
					}
					for b.Loop() {
						if heat == "new" {
							c = new154()
						}
						stored154, _ = m.f(c, s.data)
					}
					stored154 = nil
				})
			}
		}
	}
}
func TestMA154RetainedAfterReject(t *testing.T) {
	for _, r := range []struct {
		name string
		data []byte
	}{
		{"tiny", noise154(61, 0, 256)}, {"one", noise154(64<<10, 1, 256)}, {"multi", noise154(256<<10, 2, 256)},
	} {
		for _, v := range variants154 {
			cs := make([]*packCompressor, 8)
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			matcher := 0
			for i := range cs {
				c := new154()
				_, _ = v.f(c, r.data)
				if c.lz != nil {
					matcher++
				}
				cs[i] = c
			}
			runtime.GC()
			runtime.ReadMemStats(&b)
			fmt.Printf("LIVE154\t%s\t%s\t%d\t%d\t%d\n", r.name, v.name, len(cs), matcher, int64(b.HeapAlloc)-int64(a.HeapAlloc))
			runtime.KeepAlive(cs)
		}
	}
}
