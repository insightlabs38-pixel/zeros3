package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func buildCorpus75(t *testing.T, native bool) (string, []packEntry, map[[32]byte][]byte) {
	t.Helper()
	f, e := os.CreateTemp(t.TempDir(), "corpus-*.pack")
	if e != nil {
		t.Fatal(e)
	}
	b := &packBuilder{f: f, path: f.Name(), w: newPackWriter(f), off: packHeaderSize}
	var h [packHeaderSize]byte
	putPackHeader(h[:])
	b.w.Write(h[:])
	c := newPackCompressor()
	c.blockLog = 15
	seen := map[[32]byte][]byte{}
	for _, pat := range strings.Split(os.Getenv("LR75_INPUTS"), ":") {
		if pat == "" {
			continue
		}
		fs, e := filepath.Glob(pat)
		if e != nil || len(fs) == 0 {
			t.Fatal(pat, e)
		}
		for _, p := range fs {
			r, e := os.Open(p)
			if e != nil {
				t.Fatal(e)
			}
			fi, e := r.Stat()
			if e != nil {
				t.Fatal(e)
			}
			for i := range 8 {
				n := min(int64(98304+i%3*16384), fi.Size())
				if n <= 1<<15 {
					continue
				}
				o := int64(i) * (fi.Size() - n) / 7
				x := make([]byte, n)
				if _, e := r.ReadAt(x, o); e != nil && e != io.EOF {
					t.Fatal(e)
				}
				k := sha256.Sum256(x)
				if _, ok := seen[k]; ok {
					continue
				}
				var v []byte
				var ok bool
				code := packCodecBlocked
				if native {
					v, ok = c.encodeNative(x)
					code = packCodecNative
				} else {
					v, ok = c.encodeBlocked(x)
				}
				if !ok {
					continue
				}
				b.addEncoded(k, len(x), v, code)
				seen[k] = x
			}
			r.Close()
		}
	}
	path, rows, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	r, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	f0, e := r.Stat()
	if e != nil {
		t.Fatal(e)
	}
	h0, _, e := readPackLayout(r, f0.Size())
	if e != nil || len(h0) != len(rows) || len(rows) < 8 {
		t.Fatal("corpus pack shape", len(rows), e)
	}
	fmt.Printf("CORPUS75\t%t\t%d\t%d\n", native, len(rows), f0.Size())
	return path, h0, seen
}
func TestLR75CorpusDemand(t *testing.T) {
	if os.Getenv("LR75_INPUTS") == "" {
		t.Skip("set LR75_INPUTS")
	}
	for _, m := range []bool{false, true} {
		p, rows, src := buildCorpus75(t, m)
		st := &packState{packs: []packInfo{{path: p}}}
		for _, pat := range []string{"same-record", "adjacent", "stride", "reverse", "short-and-wide", "two-bursts"} {
			capture75(t, fmt.Sprintf("corpus-%t-%s", m, pat), func() {
				for group := range 12 {
					w := new(packWindows)
					for i := 0; i < 19; i++ {
						row, off, n := 0, 0, 0
						switch pat {
						case "same-record":
							row = group % len(rows)
							off = (i * 4096) % 65536
							n = 4096
						case "adjacent":
							row = (3*group + i) % len(rows)
							off = 117 + (i%5)*2048
							n = 16384
						case "stride":
							row = (group + 11*i) % len(rows)
							off = 32767
							n = 4096
						case "reverse":
							row = (len(rows) + group - (i % len(rows))) % len(rows)
							off = 8192 + i*1024
							n = 4096
						case "short-and-wide":
							row = (group + i) % len(rows)
							off = 7009
							n = []int{4096, 64000, 4096}[i%3]
						case "two-bursts":
							row = (group + i%5 + (i/10)*8) % len(rows)
							off = (i % 7) * 8192
							n = 12288
						}
						r := rows[row]
						n = min(n, int(r.logical)-off)
						if n <= 0 {
							t.Fatal("range geometry", pat, off, n, r.logical)
						}
						loc := packLoc{pack: 0, off: r.off, stored: r.stored, logical: r.logical, codec: r.codec}
						b, at, e := st.readPackedSpan(r.sha, loc, int64(off), int64(n), nil, w)
						want := src[r.sha]
						if e != nil || at > int64(off) || at+int64(len(b)) < int64(off+n) || !bytes.Equal(want[at:at+int64(len(b))], b) {
							t.Fatalf("verified corpus span %s %d %d: %v", pat, row, i, e)
						}
					}
				}
			})
		}
	}
}
