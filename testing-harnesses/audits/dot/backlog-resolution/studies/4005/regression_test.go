package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type orcRead3997 struct {
	r     io.ReaderAt
	spans [][2]int64
	n     int64
}

func (r *orcRead3997) ReadAt(b []byte, off int64) (int, error) {
	n, e := r.r.ReadAt(b, off)
	r.spans = append(r.spans, [2]int64{off, int64(n)})
	r.n += int64(n)
	return n, e
}

type orcFixture3997 struct {
	File                                        string
	Types                                       int
	StripeTarget                                int64
	Codec                                       string
	Bytes                                       int64
	Compression, CompressionBlock               uint64
	FooterBytes, MetadataBytes, PostscriptBytes int64
	Stripes                                     []struct {
		Offset, Index, Data, Footer int64
		Rows                        uint64
		Streams                     [][]json.RawMessage
	}
}

func TestBacklogNativeORCPhysicalDirectory4005(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3996/out/result.json")
	must(e)
	var receipt struct {
		Rows  uint64
		Files []orcFixture3997
	}
	must(json.Unmarshal(b, &receipt))
	if len(receipt.Files) != 6 {
		t.Fatal("producer count")
	}
	type sourceCase struct {
		fixture    orcFixture3997
		name, path string
		rows       uint64
		types      int
	}
	var cases []sourceCase
	for _, v := range receipt.Files {
		name := fmt.Sprintf("%d-%s.orc", v.StripeTarget, v.Codec)
		cases = append(cases, sourceCase{v, name, filepath.Join(os.Getenv("ZS3997_INPUT"), name), receipt.Rows, 9})
	}
	receipt.Files = nil // keep the prior captured stripe/stream slices immutable
	receipt.Rows = 0
	b, e = os.ReadFile("/tmp/zs-resume/studies/4000/out/result.json")
	must(e)
	must(json.Unmarshal(b, &receipt))
	if len(receipt.Files) != 4 {
		t.Fatal("mixed producer count")
	}
	for _, v := range receipt.Files {
		cases = append(cases, sourceCase{v, "mixed-" + v.File, filepath.Join(os.Getenv("ZS3997_MIXED"), v.File), receipt.Rows, v.Types})
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for _, c := range cases {
		v, name := c.fixture, c.name
		raw, e := os.ReadFile(c.path)
		must(e)
		if int64(len(raw)) != v.Bytes {
			t.Fatal("size")
		}
		op := FileTreeOp{Op: "put", Path: "/" + name, Data: raw}
		must(w.Apply(&op))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer rd.Close()
	for _, c := range cases {
		v, name := c.fixture, c.name
		rf, e := rd.Open("/" + name)
		must(e)
		if rf.Info.Size != v.Bytes {
			t.Fatal("stored size")
		}
		wrap := &orcRead3997{r: rf}
		got, e := ReadORCPhysicalDirectory(context.Background(), wrap, v.Bytes, 1<<20, 100000)
		must(e)
		if got.FileBytes != v.Bytes || got.Rows != c.rows || got.Types != c.types || got.Compression != v.Compression || got.FooterBytes != v.FooterBytes || got.MetadataOffset != v.Bytes-v.MetadataBytes-v.FooterBytes-v.PostscriptBytes || len(got.Stripes) != len(v.Stripes) || got.MetadataRead != wrap.n {
			t.Fatal("directory identity", name, got)
		}
		type span = [2]int64
		wantReads := []span{{0, 3}, {v.Bytes - 1, 1}, {got.PostscriptOffset, v.PostscriptBytes - 1}, {got.FooterOffset, v.FooterBytes}}
		var streams int
		for j, st := range v.Stripes {
			a := got.Stripes[j]
			if a.Offset != st.Offset || a.IndexBytes != st.Index || a.DataBytes != st.Data || a.FooterBytes != st.Footer || a.Rows != st.Rows || len(a.Streams) != len(st.Streams) {
				t.Fatalf("stripe mismatch %s stripe=%d actual=(%d,%d,%d,%d,%d,%d) expected=(%d,%d,%d,%d,%d,%d)", name, j, a.Offset, a.IndexBytes, a.DataBytes, a.FooterBytes, a.Rows, len(a.Streams), st.Offset, st.Index, st.Data, st.Footer, st.Rows, len(st.Streams))
			}
			wantReads = append(wantReads, span{st.Offset + st.Index + st.Data, st.Footer})
			for i, raw := range st.Streams {
				var values [4]uint64
				for k := range values {
					must(json.Unmarshal(raw[k], &values[k]))
				}
				z := a.Streams[i]
				if z.Kind != values[0] || z.Column != values[1] || uint64(z.Offset) != values[2] || uint64(z.Length) != values[3] {
					t.Fatal("stream mismatch", name, j, i)
				}
				streams++
			}
		}
		if len(wrap.spans) != len(wantReads) {
			t.Fatal("read count")
		}
		for i, a := range wantReads {
			if wrap.spans[i] != a {
				t.Fatal("data read or wrong directory span", i, a, wrap.spans[i])
			}
		}
		// Exact metadata byte cap on raw file and explicit entry budget refusals.
		capBytes := max(got.MetadataRead, got.MetadataDecoded)
		if got.Compression != 0 {
			capBytes = max(capBytes, got.CompressionBlock)
		}
		_, e = ReadORCPhysicalDirectory(context.Background(), rf, v.Bytes, capBytes, 100000)
		must(e)
		bad, e := ReadORCPhysicalDirectory(context.Background(), rf, v.Bytes, capBytes-1, 100000)
		if e == nil || bad.FileBytes != 0 {
			t.Fatal("budget refusal")
		}
		bad, e = ReadORCPhysicalDirectory(context.Background(), rf, v.Bytes, 1<<20, 1)
		if e == nil || bad.FileBytes != 0 {
			t.Fatal("entry refusal")
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		bad, e = ReadORCPhysicalDirectory(ctx, rf, v.Bytes, 1<<20, 100000)
		if e == nil || bad.FileBytes != 0 {
			t.Fatal("cancel")
		}
		raw, e := os.ReadFile(c.path)
		must(e)
		raw[0] = 'X'
		bad, e = ReadORCPhysicalDirectory(context.Background(), bytes.NewReader(raw), v.Bytes, 1<<20, 100000)
		if e == nil || bad.FileBytes != 0 {
			t.Fatal("magic")
		}
		// Independent same-length corruptions of actual uncompressed ORC stream
		// directories are rejected before exposing a partly parsed result.
		if v.Codec == "uncompressed" {
			raw, e := os.ReadFile(c.path)
			must(e)
			changed := false
			ps := raw[got.PostscriptOffset : len(raw)-1]
			at := 0
			must(pbEach(ps, func(f pbField) error {
				if f.num == 2 && f.typ == 0 && f.v == 0 && len(f.raw) == 2 {
					ps[at+1] = 9
					changed = true
				}
				at += len(f.raw)
				return nil
			}))
			if changed {
				bad, e = ReadORCPhysicalDirectory(context.Background(), bytes.NewReader(raw), v.Bytes, 1<<20, 100000)
				if e == nil || bad.FileBytes != 0 {
					t.Fatal("unsupported codec")
				}
			}
			raw, e = os.ReadFile(c.path)
			must(e)
			first := got.Stripes[0]
			offset := first.Offset + first.IndexBytes + first.DataBytes
			sf := raw[offset : offset+first.FooterBytes]
			at = 0
			changed = false
			must(pbEach(sf, func(f pbField) error {
				if f.num == 1 && f.typ == 2 && !changed {
					start := at + len(f.raw) - len(f.data)
					inner := 0
					must(pbEach(f.data, func(z pbField) error {
						if z.num == 1 && z.typ == 0 && len(z.raw) == 2 {
							sf[start+inner+1] = 127
							changed = true
						}
						inner += len(z.raw)
						return nil
					}))
				}
				at += len(f.raw)
				return nil
			}))
			if !changed {
				t.Fatal("actual stream kind control absent")
			}
			bad, e = ReadORCPhysicalDirectory(context.Background(), bytes.NewReader(raw), v.Bytes, 1<<20, 100000)
			if e == nil || bad.FileBytes != 0 {
				t.Fatal("unknown stream kind")
			}
		}
		t.Logf("actual %s stripes=%d streams=%d file=%d nativeMetadataRead=%d decoded=%d calls=%d", name, len(got.Stripes), streams, v.Bytes, got.MetadataRead, got.MetadataDecoded, len(wrap.spans))
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
