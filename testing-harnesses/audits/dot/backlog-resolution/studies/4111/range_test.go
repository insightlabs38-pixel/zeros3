package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestExactWidePackedCase4111(t *testing.T) {
	var m struct {
		Sources []struct{ Raw, Map struct{ Path, SHA string } }
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4094/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &m); e != nil {
		t.Fatal(e)
	}
	root := os.Getenv("ZS4111_INPUT")
	read := func(p string) []byte {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	for _, q := range m.Sources {
		if !strings.Contains(q.Raw.Path, "softmasked") {
			continue
		}
		body := read(q.Raw.Path)
		if fmt.Sprintf("%x", sha256.Sum256(body)) != q.Raw.SHA {
			t.Fatal("source")
		}
		raw := bytes.ReplaceAll(body[bytes.IndexByte(body, '\n')+1:], []byte{'\n'}, nil)
		raw = bytes.ReplaceAll(raw, []byte{'\r'}, nil)
		var mapv struct{ Core, Case string }
		if e = json.Unmarshal(read(q.Map.Path), &mapv); e != nil {
			t.Fatal(e)
		}
		packed := read("core/" + mapv.Core + ".fas")
		casebits := read("side/" + mapv.Case + ".case")
		if string(packed[:5]) != "FAS1\x01" {
			t.Fatal("frame")
		}
		n, k := binary.Uvarint(packed[5:])
		if k <= 0 || int(n) != len(raw) {
			t.Fatal("length")
		}
		start := 5 + k
		end := start + (int(n)+3)/4
		exb := packed[end:]
		count, k := binary.Uvarint(exb)
		ex := []ex4111{}
		p, at := k, 0
		for i := uint64(0); i < count; i++ {
			d, k := binary.Uvarint(exb[p:])
			p += k
			at += int(d)
			ex = append(ex, ex4111{at, exb[p]})
			p++
		}
		if p != len(exb) {
			t.Fatal("exceptions")
		}
		packed = packed[start:end]
		rng := rand.New(rand.NewSource(4111))
		for _, size := range []int{1, 7, 4096, 65536} {
			a, b := make([]byte, size), make([]byte, size)
			starts := make([]int, 256)
			for i := range starts {
				starts[i] = rng.Intn(len(raw) - size + 1)
				if i < 8 {
					starts[i] = i
				}
				if i == 8 {
					starts[i] = len(raw) - size
				}
			}
			for _, lo := range starts {
				scalar4111(a, packed, casebits, ex, lo)
				wide4111(b, packed, casebits, ex, lo)
				if !bytes.Equal(a, raw[lo:lo+size]) || !bytes.Equal(a, b) {
					t.Fatal("exact range", q.Raw.Path, size, lo)
				}
			}
			var old, wide [6]int64
			for i := range old {
				for _, mode := range []int{i % 2, 1 - i%2} {
					start := time.Now()
					for _, lo := range starts {
						if mode == 0 {
							scalar4111(a, packed, casebits, ex, lo)
						} else {
							wide4111(b, packed, casebits, ex, lo)
						}
					}
					ns := time.Since(start).Nanoseconds()
					if mode == 0 {
						old[i] = ns
					} else {
						wide[i] = ns
					}
				}
			}
			sort.Slice(old[:], func(i, j int) bool { return old[i] < old[j] })
			sort.Slice(wide[:], func(i, j int) bool { return wide[i] < wide[j] })
			t.Logf("actual source=%s size=%d samples=%d scalarNS=%d wideNS=%d", q.Raw.Path, size, len(starts), (old[2]+old[3])/2, (wide[2]+wide[3])/2)
		}
	}
}
