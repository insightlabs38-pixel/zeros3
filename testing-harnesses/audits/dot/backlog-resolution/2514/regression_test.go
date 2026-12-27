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
	var fresh []struct{ Name, Old, New, OldSHA, NewSHA string }
	must(json.Unmarshal(read("/tmp/zs-resume/studies/2506/fresh-holdouts.json"), &fresh))
	holdouts = append(holdouts, fresh...)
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
	for _, name := range []string{"map", "point", "lz4", "fashion-bitshuffle", "fashion-edge", "sift-bitshuffle", "sift-edge", "fashion-blosclz-multiedit", "sift-zlib-multiedit"} {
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

func TestBacklogNativeVariableCFrame2514(t *testing.T) {
	type image struct {
		Path, SHA string
		FrameSHA  string
	}
	type oldres struct {
		Name              string
		Original, Updated image
	}
	var base struct{ Results []oldres }
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2509/results.json")
	must(e)
	must(json.Unmarshal(b, &base))
	type pair struct {
		Name     string
		Old, New image
	}
	var pairs []pair
	const d = "/workspace/scratch/59970b1bf780/zs-b2b2509/"
	for _, v := range base.Results {
		pairs = append(pairs, pair{v.Name, image{Path: d + v.Name + ".b2", SHA: v.Original.FrameSHA}, image{Path: d + v.Name + "-changed.b2", SHA: v.Updated.FrameSHA}})
	}
	var fresh []pair
	b, e = os.ReadFile("/tmp/zs-resume/studies/2514/fresh.json")
	must(e)
	must(json.Unmarshal(b, &fresh))
	pairs = append(pairs, fresh...)
	for _, p := range pairs {
		t.Run(p.Name, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			must(e)
			defer func() { must(s.Close()) }()
			must(s.CreateBucket("actual"))
			var a, z [2][]chunkRef
			var latest []byte
			for i, v := range []image{p.Old, p.New} {
				b, e := os.ReadFile(v.Path)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(b)) != v.SHA {
					t.Fatal("external producer pin")
				}
				a[i] = b2Refs2496(t, b, 65536, true)
				z[i] = b2Refs2496(t, b, 65536, false)
				for _, n := range []int{17, 4096} {
					if q := b2Refs2496(t, b, n, false); !reflect.DeepEqual(q, z[i]) {
						t.Fatal("delivery stable", n)
					}
				}
				if p.Name == "object" && !reflect.DeepEqual(a[i], z[i]) {
					t.Fatal("ObjectArray control changed")
				}
				if p.Name != "object" && len(z[i]) <= len(a[i]) {
					t.Fatal("VL physical cuts not admitted", p.Name)
				}
				key := fmt.Sprintf("%d", i)
				_, e = s.PutObject("actual", key, b, "", nil)
				must(e)
				_, got, e := s.GetObject("actual", key)
				must(e)
				if !bytes.Equal(got, b) {
					t.Fatal("native exact")
				}
				_, m, e := s.headServed("actual", key)
				must(e)
				if m.chunkCount() != len(z[i]) {
					t.Fatal("native shape", m.chunkCount(), len(z[i]))
				}
				for j, x := range z[i] {
					if m.length(j) != x.Length || fmt.Sprintf("%x", m.sum(j)) != x.SHA256 {
						t.Fatal("native exact geometry")
					}
				}
				if i == 1 {
					latest = b
				}
			}
			old, new := b2Missing2496(a[0], a[1]), b2Missing2496(z[0], z[1])
			t.Logf("actual variable=%s stock=%d/%d actual=%d/%d unmatched=%d→%d", p.Name, len(a[0]), len(a[1]), len(z[0]), len(z[1]), old, new)
			if p.Name != "object" && new >= old {
				t.Fatal("no native gain")
			}
			if p.Name == "labels-lz4" {
				id, e := s.CreateMultipartUpload("actual", "multipart", "", nil)
				must(e)
				var tags []completedPart
				for i, b := range [][]byte{latest[:5<<20], latest[5<<20:]} {
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), part: i + 1})
					must(e)
					tag, e := s.commitPart("actual", "multipart", id, i+1, ing)
					must(e)
					tags = append(tags, completedPart{PartNumber: i + 1, ETag: tag})
				}
				must(s.Close())
				s, e = OpenStore(root)
				must(e)
				_, _, e = s.CompleteMultipartUpload("actual", "multipart", id, tags)
				must(e)
				_, got, e := s.GetObject("actual", "multipart")
				must(e)
				if !bytes.Equal(got, latest) {
					t.Fatal("multipart exact native")
				}
				_, m, e := s.headServed("actual", "multipart")
				must(e)
				if m.chunkCount() != len(z[1]) {
					t.Fatal("multipart shape")
				}
				for j, x := range z[1] {
					if m.length(j) != x.Length || fmt.Sprintf("%x", m.sum(j)) != x.SHA256 {
						t.Fatal("multipart exact geometry")
					}
				}
				// A truncated actual producer frame and an unrecognized variable header remain byte-exact raw objects.
				for i, q := range [][]byte{latest[:len(latest)/2], slicesClone2514(latest)} {
					if i == 1 {
						q[25] = 0xdb
					}
					r := b2Refs2496(t, q, 17, false)
					if len(r) == 0 {
						t.Fatal("raw coverage")
					}
					key := fmt.Sprintf("opaque-%d", i)
					_, e = s.PutObject("actual", key, q, "", nil)
					must(e)
					_, got, e = s.GetObject("actual", key)
					must(e)
					if !bytes.Equal(got, q) {
						t.Fatal("opaque exact")
					}
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
func slicesClone2514(b []byte) []byte { return append([]byte(nil), b...) }
