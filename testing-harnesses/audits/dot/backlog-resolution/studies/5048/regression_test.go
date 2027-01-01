package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestParquetSnappyFragments5048(t *testing.T) {
	root := os.Getenv("ZS_SNAPPY5048")
	f, e := os.Open(os.Getenv("ZS_SNAPPY5048_ORACLE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	type ref struct {
		File, Profile, Sha string
		Rows               int
		LogicalSHA         string `json:"logical_sha"`
	}
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		var x ref
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		src, e := os.ReadFile(filepath.Join(root, x.File))
		if e != nil {
			t.Fatal(e)
		}
		sum := sha256.Sum256(src)
		if hex.EncodeToString(sum[:]) != x.Sha {
			t.Fatal("source pin")
		}
		r := bytes.NewReader(src)
		orig, e := repPQOpen(r, int64(len(src)), repStructuredParquetLimits())
		if e != nil {
			t.Fatal(e)
		}
		big := 0
		for _, g := range orig.RowGroups {
			e = orig.Pages(r, &g.Chunks[0], func(p *repPQPage, _ []byte) error {
				if p.Uncomp > repSNFragmentSize {
					big++
				}
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
		}
		if x.Profile == "large" && big == 0 {
			t.Fatal("missing larger real page")
		}
		if x.Profile == "small" && big != 0 {
			t.Fatal("small page control")
		}
		before, e := tableReadPositions(r, int64(len(src)), nil)
		if e != nil {
			t.Fatal(e)
		}
		if len(before) != x.Rows {
			t.Fatal(len(before), x.Rows)
		}
		h := sha256.New()
		for _, p := range before {
			b := []byte(p.path)
			h.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(b))))
			h.Write(b)
			h.Write(binary.LittleEndian.AppendUint64(nil, uint64(p.pos)))
		}
		if hex.EncodeToString(h.Sum(nil)) != x.LogicalSHA {
			t.Fatal("actual external source identity")
		}
		for _, k := range []int{0, min(4096, len(src)), min(repSNFragmentSize, len(src))} {
			block := src[:k]
			enc, e := pqPack(1, block)
			if e != nil || !bytes.Equal(enc, repSNEncodeRef(block)) {
				t.Fatal("small block changed", k, e)
			}
		}
		var last string
		dst, e := pqMapText(src, "file_path", func(p string) (string, error) { return "replica/" + p, nil }, func(p string) error {
			if p < last {
				return errPQDamaged
			}
			last = p
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
		after, e := tableReadPositions(bytes.NewReader(dst), int64(len(dst)), nil)
		if e != nil {
			t.Fatal(e)
		}
		if len(after) != len(before) {
			t.Fatal("rows")
		}
		for i, p := range before {
			if after[i].path != "replica/"+p.path || after[i].pos != p.pos {
				t.Fatal("mapped path/position mismatch", i)
			}
		}
		// Direct test of the real Parquet path-page plaintext, not an invented input.
		for _, g := range orig.RowGroups {
			e = orig.Pages(r, &g.Chunks[0], func(p *repPQPage, _ []byte) error {
				if p.Uncomp <= repSNFragmentSize {
					return nil
				}
				raw, e := repPQReadPayload(r, p)
				if e != nil {
					return e
				}
				plain, e := pqUnpack(1, raw, int64(p.Uncomp))
				if e != nil {
					return e
				}
				enc, e := pqPack(1, plain)
				if e != nil {
					return e
				}
				dec, e := pqUnpack(1, enc, int64(len(plain)))
				if e != nil {
					return e
				}
				if !bytes.Equal(plain, dec) {
					t.Fatal("page roundtrip")
				}
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
		}
		if e = os.WriteFile(filepath.Join(root, "native-"+x.File), dst, 0600); e != nil {
			t.Fatal(e)
		}
		t.Logf("profile=%s rows=%d large_pages=%d source_bytes=%d mapped_bytes=%d exact=true", x.Profile, x.Rows, big, len(src), len(dst))
		n++
	}
	if sc.Err() != nil || n != 2 {
		t.Fatal(sc.Err(), n)
	}
}
