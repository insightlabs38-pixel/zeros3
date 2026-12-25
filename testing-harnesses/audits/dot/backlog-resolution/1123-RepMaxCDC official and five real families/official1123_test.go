package main

import (
	"bufio"
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogRepMax1123Official(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1123_ROOT")
	q := filepath.Join(root, "repmax1123-study")
	b, e := os.ReadFile(filepath.Join(q, "vectors", "SekienAkashita.jpg"))
	if e != nil {
		t.Fatal(e)
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != "d9e749d9367fc908876749d6502eb212fee88c9a94892fb07da5ef3ba8bc39ed" {
		t.Fatal("fixture SHA")
	}
	f, e := os.Open(filepath.Join(q, "repmaxcdc_test_vectors.txt"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	type panel struct {
		min, hor int
		chunks   []repmax1123Chunk
		end      int
	}
	var panels []panel
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		s := sc.Text()
		if strings.HasPrefix(s, "# MinSize=") {
			var p panel
			if _, e = fmt.Sscanf(s, "# MinSize=%d HorizonSize=%d", &p.min, &p.hor); e != nil {
				t.Fatal(e)
			}
			panels = append(panels, p)
			continue
		}
		if strings.HasPrefix(s, "#") || strings.TrimSpace(s) == "" {
			continue
		}
		if len(panels) == 0 {
			t.Fatal("data before parameters")
		}
		p := &panels[len(panels)-1]
		var off, n int
		var h string
		if _, e = fmt.Sscanf(s, "%d %d %s", &off, &n, &h); e != nil {
			t.Fatal(e)
		}
		raw, e := hex.DecodeString(h)
		if e != nil || len(raw) != 32 || p.end != off || n <= 0 {
			t.Fatal("vector metadata")
		}
		var sum [32]byte
		copy(sum[:], raw)
		p.chunks = append(p.chunks, repmax1123Chunk{sum, n})
		p.end += n
	}
	if e = sc.Err(); e != nil {
		t.Fatal(e)
	}
	if len(panels) != 3 {
		t.Fatalf("panel count %d", len(panels))
	}
	md := &GearTable{}
	for i := range md.values {
		x := md5.Sum([]byte{byte(i)})
		md.values[i] = binary.BigEndian.Uint64(x[:8])
	}
	// Cross-check all 256 public constants against the repeated-byte derivation.
	for i, v := range FastContentDefinedChunkerGearTable.values {
		h := md5.Sum(bytes.Repeat([]byte{byte(i)}, 64))
		if v != binary.BigEndian.Uint64(h[:8]) {
			t.Fatalf("upstream gear derivation at %d", i)
		}
	}
	t.Log("All 256 upstream table values equal high64(MD5(byte repeated 64 times)), not high64(MD5(one byte)).")
	complete := 0
	for _, g := range []struct {
		name string
		gear *GearTable
	}{{"REAPI-described-md5-byte", md}, {"upstream-fastcdc-table", &FastContentDefinedChunkerGearTable}} {
		wins := 0
		for _, p := range panels {
			if p.end != len(b) {
				t.Fatal("reference vector coverage")
			}
			v, e := repmax1123Cut(b, NewRepMaxContentDefinedChunker(g.gear, p.min, p.hor))
			if e != nil {
				t.Fatal(e)
			}
			match := len(v) == len(p.chunks)
			if match {
				for i := range v {
					if v[i] != p.chunks[i] {
						match = false
						break
					}
				}
			}
			if match {
				wins++
			}
			t.Logf("repmax1123_official gear=%s min=%d horizon=%d got=%d expected=%d all_boundaries_and_sha_match=%t", g.name, p.min, p.hor, len(v), len(p.chunks), match)
		}
		if wins == len(panels) {
			complete++
		}
	}
	if complete == 0 {
		t.Fatal("neither candidate rolling table matches official vectors; investigate rather than claim compatibility")
	}
}
