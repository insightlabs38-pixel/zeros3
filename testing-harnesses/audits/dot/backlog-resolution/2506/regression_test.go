package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
)

type b2Reader2496 struct {
	r *bytes.Reader
	n int
}

func (r *b2Reader2496) Read(p []byte) (int, error) { return r.r.Read(p[:min(len(p), r.n)]) }
func b2Refs2496(t *testing.T, b []byte, n int, stock bool) []chunkRef {
	t.Helper()
	c := newCDCChunker(&b2Reader2496{bytes.NewReader(b), n})
	defer c.release()
	if stock {
		c.pq.state = pqDone
	}
	var refs []chunkRef
	pos := 0
	for {
		v, e := c.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(v, b[pos:pos+len(v)]) {
			t.Fatal("scanner content")
		}
		sum := sha256.Sum256(v)
		refs = append(refs, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(v))})
		pos += len(v)
	}
	if pos != len(b) {
		t.Fatal("scanner coverage")
	}
	return refs
}
func b2Missing2496(a, b []chunkRef) int64 {
	m := map[string]bool{}
	for _, x := range a {
		m[x.SHA256] = true
	}
	var n int64
	for _, x := range b {
		if !m[x.SHA256] {
			n += x.Length
		}
	}
	return n
}
func TestBacklogNativeCFrameCuts2506(t *testing.T) {
	type row struct{ Path, SHA, Name string }
	var rows []row
	read := func(path string) []byte {
		t.Helper()
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(json.Unmarshal(read("/tmp/zs-resume/studies/2495/fixtures.json"), &rows))
	var extra []struct{ File, SHA string }
	must(json.Unmarshal(read("/tmp/zs-resume/studies/2496/data/manifest.json"), &extra))
	for i, r := range extra {
		rows = append(rows, row{Path: "/tmp/zs-resume/studies/2496/data/" + r.File, SHA: r.SHA, Name: []string{"lz4-old", "lz4-new"}[i]})
	}
	var holdouts []struct{ Name, Old, New, OldSHA, NewSHA string }
	must(json.Unmarshal(read("/tmp/zs-resume/studies/2506/holdouts.json"), &holdouts))
	for _, r := range holdouts {
		rows = append(rows, row{Path: r.Old, SHA: r.OldSHA, Name: r.Name + "-old"}, row{Path: r.New, SHA: r.NewSHA, Name: r.Name + "-new"})
	}
	f := map[string][]byte{}
	for _, r := range rows {
		b := read(r.Path)
		sum := sha256.Sum256(b)
		if hex.EncodeToString(sum[:]) != r.SHA {
			t.Fatal("producer pin")
		}
		f[r.Name] = b
	}
	for _, name := range []string{"map", "point", "lz4", "fashion-bitshuffle", "fashion-edge", "sift-bitshuffle", "sift-edge"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			must(e)
			defer func() { must(s.Close()) }()
			must(s.CreateBucket("weather"))
			var baseline, candidate [2][]chunkRef
			for i, which := range []string{"old", "new"} {
				b := f[name+"-"+which]
				baseline[i] = b2Refs2496(t, b, 65536, true)
				candidate[i] = b2Refs2496(t, b, 65536, false)
				for _, n := range []int{17, 4096} {
					r := b2Refs2496(t, b, n, false)
					if !reflect.DeepEqual(r, candidate[i]) {
						t.Fatalf("delivery geometry n=%d actual=%d expected=%d", n, len(r), len(candidate[i]))
					}
				}
				key := fmt.Sprint(i)
				_, e = s.PutObject("weather", key, b, "application/octet-stream", nil)
				must(e)
				_, got, e := s.GetObject("weather", key)
				must(e)
				if !bytes.Equal(got, b) {
					t.Fatal("native original")
				}
				_, m, e := s.headServed("weather", key)
				must(e)
				if m.chunkCount() != len(candidate[i]) {
					t.Fatalf("native direct shape %d vs %d", m.chunkCount(), len(candidate[i]))
				}
				for j, v := range candidate[i] {
					if m.length(j) != v.Length || fmt.Sprintf("%x", m.sum(j)) != v.SHA256 {
						t.Fatal("native direct exact chunks", j)
					}
				}
			}
			old, new := b2Missing2496(baseline[0], baseline[1]), b2Missing2496(candidate[0], candidate[1])
			t.Logf("actual %s stock=%d/%d native=%d/%d unmatched=%d -> %d", name, len(baseline[0]), len(baseline[1]), len(candidate[0]), len(candidate[1]), old, new)
			if new >= old {
				t.Fatal("no actual reuse gain")
			}
			if name == "lz4" {
				b := f["lz4-new"]
				id, e := s.CreateMultipartUpload("weather", "multipart", "", nil)
				must(e)
				var parts []completedPart
				for i, v := range [][]byte{b[:5<<20], b[5<<20:]} {
					ing, e := s.ingestStream(bytes.NewReader(v), true, ingestOptions{size: int64(len(v)), part: i + 1})
					must(e)
					tag, e := s.commitPart("weather", "multipart", id, i+1, ing)
					must(e)
					parts = append(parts, completedPart{PartNumber: i + 1, ETag: tag})
				}
				must(s.Close())
				s, e = OpenStore(root)
				must(e)
				_, _, e = s.CompleteMultipartUpload("weather", "multipart", id, parts)
				must(e)
				_, got, e := s.GetObject("weather", "multipart")
				must(e)
				if !bytes.Equal(got, b) {
					t.Fatal("native multipart identity")
				}
				_, m, e := s.headServed("weather", "multipart")
				must(e)
				if m.chunkCount() != len(candidate[1]) {
					t.Fatal("multipart canonical count", m.chunkCount(), len(candidate[1]))
				}
				for j, v := range candidate[1] {
					if m.length(j) != v.Length || fmt.Sprintf("%x", m.sum(j)) != v.SHA256 {
						t.Fatal("multipart canonical cut", j)
					}
				}
				t.Logf("actual multipart reopened canonical=%d", m.chunkCount())
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
	// Real tiny special-value frame, genuine source and unrelated raw control retain stock CDC exactly.
	for _, b := range [][]byte{f["asarray-zeros"], f["full-repeated"], read("/tmp/zs-base235/zeros3.go")[:262144]} {
		a := b2Refs2496(t, b, 65536, true)
		v := b2Refs2496(t, b, 17, false)
		if !reflect.DeepEqual(a, v) {
			t.Fatal("unaffected input changed")
		}
	}
}
