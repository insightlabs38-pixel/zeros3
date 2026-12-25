package prefixproof

import (
	"bytes"
	"crypto/sha256"
	"encoding"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu516() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type receipt516 struct {
	digests                  [][32]byte
	hashed, compared, states int64
}

func stock516(all [][]byte) receipt516 {
	r := receipt516{digests: make([][32]byte, len(all))}
	for i, b := range all {
		r.digests[i] = sha256.Sum256(b)
		r.hashed += int64(len(b))
	}
	return r
}
func prefix516(t *testing.T, all [][]byte, stride int) receipt516 {
	t.Helper()
	ref := all[0]
	r := receipt516{digests: make([][32]byte, len(all))}
	h := sha256.New()
	m := h.(encoding.BinaryMarshaler)
	var snapshots [][]byte
	state, e := m.MarshalBinary()
	if e != nil {
		t.Fatal(e)
	}
	snapshots = append(snapshots, state)
	r.states += int64(len(state))
	for off := 0; off < len(ref); {
		n := min(stride, len(ref)-off)
		h.Write(ref[off : off+n])
		r.hashed += int64(n)
		off += n
		if n == stride {
			state, e = m.MarshalBinary()
			if e != nil {
				t.Fatal(e)
			}
			snapshots = append(snapshots, state)
			r.states += int64(len(state))
		}
	}
	copy(r.digests[0][:], h.Sum(nil))
	for i, b := range all[1:] {
		pos := 0
		limit := min(len(b), len(ref))
		for pos+stride <= limit {
			r.compared += int64(stride)
			if !bytes.Equal(b[pos:pos+stride], ref[pos:pos+stride]) {
				break
			}
			pos += stride
		}
		state := snapshots[pos/stride]
		z := sha256.New()
		if e = z.(encoding.BinaryUnmarshaler).UnmarshalBinary(state); e != nil {
			t.Fatal(e)
		}
		z.Write(b[pos:])
		r.hashed += int64(len(b) - pos)
		copy(r.digests[i+1][:], z.Sum(nil))
	}
	return r
}
func TestPrefixProof516(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	read := func(p string) []byte {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		return b[:min(len(b), 4<<20)]
	}
	corpora := []struct {
		n string
		p []string
	}{
		{"ELF", []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"}},
		{"DEX", []string{"dex111-corpus/loop-20300.dex", "dex111-corpus/loop-20301.dex", "dex111-corpus/loop-20302.dex"}},
		{"Go", []string{"wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", "wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"}},
		{"numeric", []string{"arrays108/fixtures/ersst-sst-dev-4-180.bin", "arrays108/fixtures/ersst-sst-hold-4-180.bin", "arrays108/fixtures/rasm-tair-hold-8-275.bin"}},
	}
	panels := map[string][][]byte{}
	for _, c := range corpora {
		for _, p := range c.p {
			panels[c.n] = append(panels[c.n], read(p))
		}
	}
	// Declared controlled append history built from actual source bytes; no claim of natural version history.
	orig := read("ingest84/corpus/real-cldr-crd-concat")
	for i := 0; i < 8; i++ {
		tail := read(corpora[i%len(corpora)].p[i%3])
		panel := make([]byte, 0, len(orig)+65536*(i+1))
		panel = append(panel, orig...)
		panel = append(panel, tail[:65536*(i+1)]...)
		panels["append-control"] = append(panels["append-control"], panel)
	}
	for _, name := range []string{"ELF", "DEX", "Go", "numeric", "append-control"} {
		all := panels[name]
		expected := stock516(all)
		for _, stride := range []int{64 << 10, 1 << 20, 4 << 20} {
			for rep := 0; rep < 7; rep++ {
				for _, fast := range []bool{rep%2 == 1, rep%2 == 0} {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					ac, aw := cpu516(), time.Now()
					var got receipt516
					if fast {
						got = prefix516(t, all, stride)
					} else {
						got = stock516(all)
					}
					cpu, wall := cpu516()-ac, time.Since(aw)
					runtime.ReadMemStats(&b)
					if len(got.digests) != len(expected.digests) {
						t.Fatal("receipt length")
					}
					for j, d := range got.digests {
						if d != expected.digests[j] {
							t.Fatal("independent full digest", name, j)
						}
					}
					// Digest list is the verified result, not part of the timing.
					t.Logf("family=%s stride=%d rep=%d fast=%t versions=%d hash_bytes=%d compare_bytes=%d snapshot_bytes=%d wall=%s cpu=%s alloc=%d", name, stride, rep, fast, len(all), got.hashed, got.compared, got.states, wall, cpu, b.TotalAlloc-a.TotalAlloc)
				}
			}
		}
	}
	// Empty/short boundary controls, including a first differing byte.
	for _, stride := range []int{1, 16, 64, 65536} {
		t.Run(fmt.Sprint(stride), func(t *testing.T) {
			base := bytes.Repeat([]byte("ordinary prefix "), 100)
			all := [][]byte{base, {}, base[:1], bytes.Clone(base), append(bytes.Clone(base), 1)}
			all[3][0] ^= 1
			want := stock516(all)
			got := prefix516(t, all, stride)
			for i, d := range got.digests {
				if d != want.digests[i] {
					t.Fatal("exact short-control digest")
				}
			}
		})
	}
}
