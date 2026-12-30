package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type orcJavaRead4013 struct {
	r     io.ReaderAt
	spans [][2]int64
	n     int64
}

func (r *orcJavaRead4013) ReadAt(b []byte, off int64) (int, error) {
	n, e := r.r.ReadAt(b, off)
	r.n += int64(n)
	r.spans = append(r.spans, [2]int64{off, int64(n)})
	return n, e
}
func TestBacklogNativeORCDirectoryCLI4017(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var receipt struct {
		Files []struct {
			File, SHA                                          string
			Bytes, FooterBytes, MetadataBytes, PostscriptBytes int64
			Rows, Compression                                  uint64
			Types                                              int
			Stripes                                            []struct {
				Offset, Index, Data, Footer int64
				Rows                        uint64
				Streams                     [][]json.RawMessage
			}
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4007/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &receipt))
	if len(receipt.Files) != 8 {
		t.Fatal("Java fixture count")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	for _, v := range receipt.Files {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4013_INPUT"), v.File))
		must(e)
		if int64(len(b)) != v.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != v.SHA {
			t.Fatal("fixture SHA")
		}
		op := FileTreeOp{Op: "put", Path: "/" + v.File, Data: b}
		must(w.Apply(&op))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	var expected []ORCPhysicalDirectory
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer rd.Close()
	for _, v := range receipt.Files {
		f, e := rd.Open("/" + v.File)
		must(e)
		wrap := &orcJavaRead4013{r: f}
		got, e := ReadORCPhysicalDirectory(context.Background(), wrap, v.Bytes, 4<<20, 100000)
		must(e)
		if got.Rows != v.Rows || got.Compression != v.Compression || got.Types != v.Types || got.FooterBytes != v.FooterBytes || got.MetadataOffset != v.Bytes-v.FooterBytes-v.MetadataBytes-v.PostscriptBytes || len(got.Stripes) != len(v.Stripes) || got.MetadataRead != wrap.n {
			t.Fatal("Java directory", v.File)
		}
		want := [][2]int64{{0, 3}, {v.Bytes - 1, 1}, {got.PostscriptOffset, v.PostscriptBytes - 1}, {got.FooterOffset, v.FooterBytes}}
		var streams int
		for i, z := range v.Stripes {
			a := got.Stripes[i]
			if a.Offset != z.Offset || a.IndexBytes != z.Index || a.DataBytes != z.Data || a.FooterBytes != z.Footer || a.Rows != z.Rows || len(a.Streams) != len(z.Streams) {
				t.Fatal("stripe", v.File, i)
			}
			want = append(want, [2]int64{z.Offset + z.Index + z.Data, z.Footer})
			for j, x := range z.Streams {
				var b [4]uint64
				for k := range b {
					must(json.Unmarshal(x[k], &b[k]))
				}
				g := a.Streams[j]
				if g.Kind != b[0] || g.Column != b[1] || uint64(g.Offset) != b[2] || uint64(g.Length) != b[3] {
					t.Fatal("stream", v.File, i, j)
				}
				streams++
			}
		}
		if len(want) != len(wrap.spans) {
			t.Fatal("read count")
		}
		for i, x := range want {
			if x != wrap.spans[i] {
				t.Fatal("unexpected payload read")
			}
		}
		expected = append(expected, got)
		t.Logf("actual Java %s codec=%d rows=%d stripes=%d streams=%d file=%d physicalMetadataRead=%d", v.File, v.Compression, v.Rows, len(got.Stripes), streams, v.Bytes, got.MetadataRead)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}

	must(rd.Close())
	must(s.Close())
	commitment := fmt.Sprintf("%x", root.Commitment())
	invoke := func(args ...string) ([]byte, error) {
		c := exec.Command(os.Args[0], append([]string{"-test.run=^TestBacklogNativeORCDirectoryCLIHelper4017$", "--", "orc-directory", "-store", dir}, args...)...)
		c.Env = append(os.Environ(), "ZS_ORC4017=1")
		return c.Output()
	}
	for i, v := range receipt.Files {
		want := expected[i]
		args := []string{"-gen", strconv.FormatUint(root.Gen, 10), "-root", commitment, "-max-metadata-bytes", "4M", "-max-entries", "100000", "-max-output-bytes", "1M", root.Tree, "/" + v.File}
		b, e := invoke(args...)
		must(e)
		var got treeORCDirectoryReceipt
		must(json.Unmarshal(b, &got))
		if got.Tree != root.Tree || got.Generation != root.Gen || got.Root != commitment || got.Path != "/"+v.File || got.Rows != want.Rows || got.FileBytes != want.FileBytes || got.Compression != want.Compression || got.MetadataRead != want.MetadataRead || got.MetadataDecoded != want.MetadataDecoded || got.Types != want.Types || len(got.Stripes) != len(want.Stripes) {
			t.Fatal("CLI metadata", v.File)
		}
		for j, x := range want.Stripes {
			y := got.Stripes[j]
			if x.Offset != y.Offset || x.Rows != y.Rows || x.IndexBytes != y.IndexBytes || x.DataBytes != y.DataBytes || x.FooterBytes != y.FooterBytes || len(x.Streams) != len(y.Streams) {
				t.Fatal("CLI stripe")
			}
			for k, a := range x.Streams {
				b := y.Streams[k]
				if a.Kind != b.Kind || a.Column != b.Column || a.Offset != b.Offset || a.Length != b.Length {
					t.Fatal("CLI stream")
				}
			}
		}
		exact := append([]string(nil), args...)
		exact[9] = strconv.Itoa(len(b))
		again, e := invoke(exact...)
		must(e)
		if string(again) != string(b) {
			t.Fatal("CLI exact cap")
		}
		reject := func(a []string) {
			b, e := invoke(a...)
			if e == nil || len(b) != 0 {
				t.Fatal("partial CLI refusal")
			}
		}
		exact[9] = strconv.Itoa(len(b) - 1)
		reject(exact)
		bad := append([]string(nil), args...)
		bad[3] = strings.Repeat("0", 64)
		reject(bad)
		bad = append([]string(nil), args...)
		bad[5] = "1"
		reject(bad)
		bad = append([]string(nil), args...)
		bad[7] = "1"
		reject(bad)
		if i == 0 {
			bad = append([]string(nil), args...)
			bad[11] = "/missing.orc"
			reject(bad)
		}
		t.Logf("actual ORC CLI %s directoryBytes=%d output=%d stripes=%d", v.File, got.MetadataRead, len(b), len(got.Stripes))
	}
}
func TestBacklogNativeORCDirectoryCLIHelper4017(t *testing.T) {
	if os.Getenv("ZS_ORC4017") != "1" {
		return
	}
	for i, x := range os.Args {
		if x == "--" {
			runTree(os.Args[i+1:])
			os.Exit(0)
		}
	}
	os.Exit(2)
}
