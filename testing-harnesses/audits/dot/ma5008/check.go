package main

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func rootMA5008(t testing.TB, n int, kind string, seq int) []byte {
	t.Helper()
	m := remoteRootManifest{Repository: strings.Repeat("a", 32), Backup: fmt.Sprintf("20261217-140000-%016x", seq), StoreID: "s", Created: time.Unix(int64(seq), 0), InventoryBytes: 72}
	for j := 1; j < 3; j++ {
		count := n
		if kind == "append" {
			count += seq
		}
		if kind == "shorter" {
			count -= seq
		}
		for i := range count {
			e := remoteRootEntry{Kind: byte(j), Size: int64(32 + i%72)}
			global := i
			if kind == "disjoint" {
				global += n * seq
			}
			if kind == "near-tail" && i == count-1 {
				e.Size += int64(seq)
			}
			binary.BigEndian.PutUint64(e.ID[:8], uint64(global))
			e.SHA256 = e.ID
			m.Entries = append(m.Entries, e)
		}
	}
	raw, err := m.encode()
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
func TestMA5008Exact(t *testing.T) {
	for _, shape := range []string{"repeat", "append", "shorter", "disjoint", "near-tail"} {
		var prev [3][]remoteProtID
		for k := range 20 {
			raw := rootMA5008(t, 160, shape, k)
			a, x, e := decodeRowsMA5008(raw, prev, false)
			b, y, f := decodeRowsMA5008(raw, prev, true)
			if e != nil || f != nil || !reflect.DeepEqual(a, b) || !slices.Equal(x[1], y[1]) || !slices.Equal(x[2], y[2]) {
				t.Fatalf("shape=%s seq=%d: %v %v", shape, k, e, f)
			}
			prev = y
		}
		// An earlier accepted row array never replaces the actual checksum
		// of this independently read manifest.
		bad := rootMA5008(t, 160, shape, 7)
		bad[len(bad)-37] ^= 1
		for _, input := range [][]byte{bad, bad[:len(bad)-8]} {
			a, x, e := decodeRowsMA5008(input, prev, false)
			b, y, f := decodeRowsMA5008(input, prev, true)
			if a != nil || b != nil || x[1] != nil || y[1] != nil || e == nil || f == nil || e.Error() != f.Error() {
				t.Fatalf("damaged %s produced a row set or changed refusal", shape)
			}
		}
	}
	t.Log("MA5008 exact 100 full parsed manifests and 10 damaged controls")
}

var rowsMA5008 [3][]remoteProtID

func TestMA5008Paired(t *testing.T) {
	for _, shape := range []string{"repeat", "append", "shorter", "disjoint", "near-tail"} {
		var work [][]byte
		for i := range 12 {
			work = append(work, rootMA5008(t, 1024, shape, i))
		}
		for round := range 4 {
			for j := range 2 {
				arm := (round + j) % 2
				b := testing.Benchmark(func(b *testing.B) {
					b.ReportAllocs()
					for range b.N {
						var prior [3][]remoteProtID
						for _, raw := range work {
							_, rows, e := decodeRowsMA5008(raw, prior, arm == 1)
							if e != nil {
								b.Fatal(e)
							}
							prior = rows
						}
						rowsMA5008 = prior
					}
				})
				t.Logf("MA5008 shape=%s n=%d r=%d arm=%d ns=%d bytes=%d allocs=%d", shape, len(work), round, arm, b.NsPerOp(), b.AllocedBytesPerOp(), b.AllocsPerOp())
			}
		}
	}
}
