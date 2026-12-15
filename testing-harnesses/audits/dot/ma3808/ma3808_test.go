package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

var ma3806Mode int

func TestMA3808CarPublicHoldout(t *testing.T) {
	defer func() { ma3806Mode = 0 }()
	for _, name := range []string{"sample-v1.car", "sample-wrapped-v2.car", "sample-v2-indexless.car", "sample-rw-bs-v2.car"} {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(os.Getenv("MA3808_ASSETS"), name))
			mustOK(t, e)
			portable, e := buildCAR(bytes.NewReader(raw), int64(len(raw)))
			mustOK(t, e)
			head, tab, tail := portable.marshalParts()
			mem := newRepMem()
			for _, r := range portable.refs {
				if mem.put(raw[r.srcOff:r.srcOff+r.length]) != r.sum {
					t.Fatal("fixture component identity differs")
				}
			}
			recipe := append(binary.AppendUvarint(nil, uint64(len(head))), head...)
			recipe = append(recipe, tail...)
			id := mem.putRep(&repObject{Kind: repKindCAR, Size: int64(len(raw)), Recipe: recipe, Members: []repMember{{Role: repStored, SHA: mem.put(tab), Size: int64(len(tab))}}})
			size := int64(len(raw))
			windows := [][2]int64{{0, 4}, {51, 67}, {size - 512, 256}, {size - 17, 17}}
			if portable.v2 {
				end := int64(binary.LittleEndian.Uint64(raw[27:35]) + binary.LittleEndian.Uint64(raw[35:43]))
				if end > 0 && end+12 < size {
					windows = append(windows, [2]int64{end - 12, 24})
				}
			}
			for j := range 64 {
				a := (int64(j)*8191 + 13) % (size - 256)
				windows = append(windows, [2]int64{a, 256})
			}
			for _, warm := range []bool{false, true} {
				for mode := range 4 {
					ma3806Mode = mode
					env := &repEnv{Src: mem, Limits: repProdLimits}
					if warm {
						env.Cache = newRepReadCache(64 << 20)
					}
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					start := time.Now()
					for _, w := range windows {
						call, e := env.open(id)
						mustOK(t, e)
						f, e := repRangeReader(call, w[0], w[1])
						mustOK(t, e)
						if f == nil {
							t.Fatal("no native range for fixture")
						}
						var out bytes.Buffer
						mustOK(t, f(&out))
						if !bytes.Equal(out.Bytes(), raw[w[0]:w[0]+w[1]]) {
							t.Fatalf("range %v differs", w)
						}
					}
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&y)
					var out bytes.Buffer
					n, sum, e := env.reconstruct(id, &out)
					if e != nil || n != size || sum != sha256Sum(raw) || !bytes.Equal(out.Bytes(), raw) {
						t.Fatalf("complete replay differs: %v", e)
					}
					t.Logf("MA3808 holdout name=%s ns=%d alloc=%d warm=%t mode=%d refs=%d indexmode=%d windows=%d", name, ns, y.TotalAlloc-x.TotalAlloc, warm, mode, len(portable.refs), portable.indexMode, len(windows))
				}
			}
			t.Log(fmt.Sprintf("MA3808 exact: %s public archive ranges and complete replay", name))
		})
	}
}
