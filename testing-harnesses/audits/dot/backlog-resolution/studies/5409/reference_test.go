package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type offsetTrace5409 struct {
	Family, SourceSHA, PageSHA                      string
	Page, Raw, Block, OffsetBytes, Matches, Repeats int
	Explicit                                        []uint32
}
type manifestRow5409 struct {
	Family             string
	Page, Offset, Size int
	SHA256             string
}

func TestNativeStaticOffsetCensus5409(t *testing.T) {
	root := os.Getenv("ZS_ROOT5409")
	var rows []offsetTrace5409
	var enc scEncoder
	run := func(fam string, source [32]byte, i int, p []byte) {
		if len(p) < 256 {
			return
		}
		block := enc.block(nil, p)
		out := make([]byte, len(p))
		if !scDecode(out, block) || !bytes.Equal(out, p) {
			t.Fatal("exact source", fam, i)
		}
		a := offsetTrace5409{Family: fam, SourceSHA: fmt.Sprintf("%x", source), PageSHA: fmt.Sprintf("%x", sha256.Sum256(p)), Page: i, Raw: len(p), Block: len(block), Matches: len(enc.seqs), OffsetBytes: len(enc.arr(nil, enc.off)) + len(enc.x[0].b)}
		for _, s := range enc.seqs {
			if s.kind == 3 {
				a.Explicit = append(a.Explicit, s.d)
			} else {
				a.Repeats++
			}
		}
		if len(a.Explicit) != len(enc.off) || a.Repeats+len(a.Explicit) != a.Matches {
			t.Fatal("explicit distance census")
		}
		for j, d := range a.Explicit {
			c, _, _ := scDist(d)
			if c != enc.off[j] {
				t.Fatal("native distance class")
			}
		}
		rows = append(rows, a)
	}
	m, e := os.ReadFile(filepath.Join(root, "studies/5383/out/manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var man struct {
		PayloadSHA string            `json:"payload_sha"`
		Rows       []manifestRow5409 `json:"rows"`
	}
	if e = json.Unmarshal(m, &man); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile("/tmp/zs-frontier5383/pages.bin")
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.Sum256(b)
	if fmt.Sprintf("%x", h) != man.PayloadSHA {
		t.Fatal("numeric payload SHA")
	}
	for _, v := range man.Rows {
		if v.Page%3 != 0 && v.Family != "weather-time" {
			continue
		}
		p := b[v.Offset : v.Offset+v.Size]
		if fmt.Sprintf("%x", sha256.Sum256(p)) != v.SHA256 {
			t.Fatal("numeric page SHA")
		}
		run(v.Family, h, v.Page, p)
	}
	for _, x := range []struct {
		name, path string
		z          bool
	}{{"owner-go", filepath.Join(root, "owner259/zeros3.go"), false}, {"go-elf", "/tmp/zs-go1275/go/bin/go", false}, {"pypi-json", filepath.Join(root, "fixtures/pypi4979/events.jsonl.gz"), true}, {"tlc-parquet", "/tmp/zs-tlc5398/yellow_tripdata_2025-01.parquet", false}} {
		f, e := os.Open(x.path)
		if e != nil {
			t.Fatal(e)
		}
		var source []byte
		if x.z {
			g, e := gzip.NewReader(f)
			if e != nil {
				t.Fatal(e)
			}
			source, e = io.ReadAll(g)
			g.Close()
			if e != nil {
				t.Fatal(e)
			}
		} else {
			source, e = io.ReadAll(f)
			if e != nil {
				t.Fatal(e)
			}
		}
		f.Close()
		h := sha256.Sum256(source)
		const size = 65536
		n := (len(source) + size - 1) / size
		for i := 0; i < n; i += max(1, n/16) {
			run(x.name, h, i, source[i*size:min(len(source), (i+1)*size)])
		}
	}
	out, e := os.Create(filepath.Join(root, "studies/5409/out/offsets.json.gz"))
	if e != nil {
		t.Fatal(e)
	}
	g := gzip.NewWriter(out)
	if e = json.NewEncoder(g).Encode(rows); e != nil {
		t.Fatal(e)
	}
	if e = g.Close(); e != nil {
		t.Fatal(e)
	}
	if e = out.Close(); e != nil {
		t.Fatal(e)
	}
	counts := map[string][5]int{}
	for _, r := range rows {
		c := counts[r.Family]
		c[0]++
		c[1] += r.Raw
		c[2] += r.Block
		c[3] += r.OffsetBytes
		c[4] += len(r.Explicit)
		counts[r.Family] = c
	}
	for k, v := range counts {
		t.Logf("%s blocks/raw/encoded/offsetBytes/explicit=%v", k, v)
	}
}
