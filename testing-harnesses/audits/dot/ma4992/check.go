package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sideMA4992(i int) remoteSidecar {
	id := fmt.Sprintf("%064x", i+1)
	return remoteSidecar{Version: remoteSidecarVersion, ID: id, Key: "packs/" + id + packFileSuffix, Offset: 0, Size: 2048, IndexOffset: 1024, ObjectSize: 2048, ObjectSHA256: strings.Repeat("a", 64)}
}
func writeMA4992(t *testing.T, p string, c remoteSidecar, pretty bool) {
	t.Helper()
	var raw []byte
	var e error
	if pretty {
		raw, e = json.MarshalIndent(c, "", " ")
	} else {
		raw, e = json.Marshal(c)
	}
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(p, raw, 0600); e != nil {
		t.Fatal(e)
	}
}
func TestMA4992Exact(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "member.remote")
	first := sideMA4992(17)
	writeMA4992(t, p, first, false)
	parsed, raw, e := decodeMA4992(p, memoMA4992{})
	if e != nil || parsed != first {
		t.Fatalf("first read: %+v %v", parsed, e)
	}
	memo := memoMA4992{raw, parsed}
	compare := func(name string) {
		t.Helper()
		a, ae := readRemoteSidecar(p)
		b, _, be := decodeMA4992(p, memo)
		if a != b || fmt.Sprint(ae) != fmt.Sprint(be) {
			t.Fatalf("%s: %v/%v %v/%v", name, a, ae, b, be)
		}
	}
	compare("identical")
	writeMA4992(t, p, first, true)
	compare("same fields different serialization")
	other := first
	other.Key = "packs/" + fmt.Sprintf("%064x", 4992) + packFileSuffix
	writeMA4992(t, p, other, false)
	compare("legitimate changed object")
	other.Size = 40
	writeMA4992(t, p, other, false)
	compare("damaged extent stays invalid")
	if e = os.WriteFile(p, []byte("{"), 0600); e != nil {
		t.Fatal(e)
	}
	compare("truncated")
	if e = os.Remove(p); e != nil {
		t.Fatal(e)
	}
	compare("missing")
	if e = os.Mkdir(p, 0700); e != nil {
		t.Fatal(e)
	}
	compare("directory in place of file")
	t.Log("MA4992 exact inventory observations=7")
}

var liveMA4992 int

func TestMA4992Paired(t *testing.T) {
	for _, n := range []int{48, 768, 4096} {
		dir := t.TempDir()
		paths := make([]string, n)
		for i := range n {
			paths[i] = filepath.Join(dir, fmt.Sprintf("%064x.remote", i))
			writeMA4992(t, paths[i], sideMA4992(i), false)
		}
		for round := range 4 {
			for j := range 2 {
				arm := (round + j) % 2
				b := testing.Benchmark(func(b *testing.B) {
					b.ReportAllocs()
					for range b.N {
						var m []memoMA4992
						if arm == 1 {
							m = make([]memoMA4992, min(2048, n))
						}
						charge := 0
						count := 0
						for i, p := range paths {
							if i < len(m) && charge < 1<<20 {
								c, data, e := decodeMA4992(p, memoMA4992{})
								if e != nil {
									b.Fatal(e)
								}
								if cap(data) <= (1<<20)-charge {
									m[i] = memoMA4992{data, c}
									charge += cap(data)
								}
							} else if _, e := readRemoteSidecar(p); e != nil {
								b.Fatal(e)
							}
						}
						for i, p := range paths {
							var c remoteSidecar
							var e error
							if i < len(m) {
								c, _, e = decodeMA4992(p, m[i])
							} else {
								c, e = readRemoteSidecar(p)
							}
							if e != nil {
								b.Fatal(e)
							}
							count += len(c.Key)
						}
						liveMA4992 = count
					}
				})
				if liveMA4992 != n*len(sideMA4992(0).Key) {
					t.Fatal("parsed key aggregate changed")
				}
				t.Logf("MA4992 n=%d round=%d arm=%d ns=%d allocBytes=%d allocs=%d", n, round, arm, b.NsPerOp(), b.AllocedBytesPerOp(), b.AllocsPerOp())
			}
		}
		if e := os.RemoveAll(dir); e != nil {
			t.Fatal(e)
		}
	}
}
