package main

import (
	"bytes"
	"compress/flate"
	"fmt"
	"os"
	"testing"
)

func TestMA59PlanWriterExact(t *testing.T) {
	c := &rgPlanCache{dir: t.TempDir(), budget: 64 << 20, used: map[string]bool{}}
	for trial := 0; trial < 3; trial++ {
		for _, n := range []int{0, 1, 73, 4152, 65536, 256 << 10} {
			for _, shape := range []string{"varint", "text", "entropy"} {
				var raw []byte
				switch shape {
				case "varint":
					raw = make([]byte, n)
					for i := range raw {
						raw[i] = byte((i + trial) % (29 + trial))
					}
				case "text":
					raw = bytes.Repeat([]byte("digest position size\n"), n/21+1)[:n]
				case "entropy":
					raw = genRandomBytes(int64(n+trial), n)
				}
				var z bytes.Buffer
				w, e := flate.NewWriter(&z, flate.BestSpeed)
				mustOK(t, e)
				_, e = w.Write(raw)
				mustOK(t, e)
				mustOK(t, w.Close())
				k := c.key('P', []byte(fmt.Sprint(trial, "-", n, shape)))
				c.put('P', k, raw)
				f, e := os.ReadFile(c.path(k))
				mustOK(t, e)
				got, ok := rgPlanCacheOpen(f, 'P', k)
				if !ok || !bytes.Equal(got, z.Bytes()) || !bytes.Equal(c.get('P', k), raw) {
					t.Fatalf("mismatch in raw bytes or validated payload: %d %d %s", trial, n, shape)
				}
			}
		}
	}
}
func BenchmarkMA59PlanWriter(b *testing.B) {
	for _, n := range []int{800, 8000, 80000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			c := &rgPlanCache{dir: b.TempDir(), budget: 64 << 20, used: map[string]bool{}}
			raw := bytes.Repeat([]byte("position/digest/size"), n/20+1)[:n]
			k := c.key('P', []byte("writing a cache pair"))
			b.ReportAllocs()
			for b.Loop() {
				c.put('P', k, raw)
			}
			if raw := c.get('P', k); len(raw) != n {
				b.Fatal("missing output")
			}
		})
	}
}
