package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeCRAMBlockView2902(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type source struct {
		Source                    string
		Bytes, Containers, Blocks int
		SHA256                    string
		Terminal                  bool
		Version                   []int
	}
	var ext []source
	b, e := os.ReadFile("/tmp/zs-resume/studies/2894/out/result.json")
	must(e)
	must(json.Unmarshal(b, &ext))
	if len(ext) != 5 {
		t.Fatal("actual CRAM fixtures")
	}
	dir := "/workspace/scratch/59970b1bf780/zs-cram2894"
	type oracle struct {
		n   int64
		sha string
	}
	expected := map[string]oracle{}
	in, e := os.Open("/tmp/zs-resume/studies/2902/reference/standard.tsv")
	must(e)
	sc := bufio.NewScanner(in)
	for sc.Scan() {
		f := strings.Split(sc.Text(), "\t")
		if len(f) != 5 {
			t.Fatal(f)
		}
		n, e := strconv.ParseInt(f[3], 10, 64)
		must(e)
		expected[f[0]+"/"+f[2]] = oracle{n, f[4]}
	}
	must(sc.Err())
	must(in.Close())
	var rans struct {
		Rows []struct {
			Source                  string
			Method, Offset, Decoded int
			PlainSHA                string `json:"plain_sha"`
		}
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/2897/out/result.json")
	must(e)
	must(json.Unmarshal(b, &rans))
	for _, x := range rans.Rows {
		if x.Method == 4 || x.Method == 5 {
			expected[fmt.Sprintf("%s/%d", x.Source, x.Offset)] = oracle{int64(x.Decoded), x.PlainSHA}
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	put := func(w *FileTree, name string, data []byte) {
		f, e := w.OpenFile("/"+name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
		must(e)
		n, e := f.WriteAt(data, 0)
		must(e)
		if n != len(data) {
			t.Fatal(n)
		}
		must(f.Close())
	}
	data := map[string][]byte{}
	for _, x := range ext {
		r, e := os.ReadFile(filepath.Join(dir, x.Source))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(r)) != x.SHA256 {
			t.Fatal("actual producer pin")
		}
		data[x.Source] = r
		put(w, x.Source, r)
	}
	truncated := data["quickcheck30-truncated.cram"]
	complete := data["quickcheck30.cram"]
	if len(truncated) >= len(complete) || !bytes.Equal(truncated, complete[:len(truncated)]) {
		t.Fatal("actual producer prefix identity")
	}
	bad := bytes.Clone(data["quickcheck30.cram"])
	bad[len(bad)-1] ^= 1
	put(w, "bad.cram", bad)
	mid := bytes.Clone(data["quickcheck30-truncated.cram"])
	put(w, "mid.cram", mid[:len(mid)-1])
	root, e = w.Commit()
	must(e)
	must(w.Close())
	var pinned *CRAMBlockView
	for _, x := range ext {
		if !x.Terminal {
			if v, e := s.FileTreeOpenCRAM(context.Background(), root.Tree, root.Gen, "/"+x.Source, false, 0); e == nil {
				v.Close()
				t.Fatal("missing required terminal accepted as complete")
			}
		}
		v, e := s.FileTreeOpenCRAM(context.Background(), root.Tree, root.Gen, "/"+x.Source, !x.Terminal, 0)
		must(e)
		info := v.Info()
		if info.Tree != root.Tree || info.Generation != root.Gen || info.RootSHA256 != root.commit || info.Size != int64(x.Bytes) || fmt.Sprintf("%x", info.SHA256) != x.SHA256 || info.ContainerCount != x.Containers || info.BlockCount != x.Blocks || info.TerminalEOF != x.Terminal || int(info.Minor) != x.Version[1] {
			t.Fatal("actual source indexed geometry", x.Source, info)
		}
		for i := 0; i < info.ContainerCount; i++ {
			c, e := v.Container(i)
			must(e)
			if c.FirstBlock < 0 || c.FirstBlock+c.BlockCount > info.BlockCount {
				t.Fatal("container index")
			}
			if len(c.Landmarks) > 0 {
				saved := c.Landmarks[0]
				c.Landmarks[0] = -1
				c2, e := v.Container(i)
				must(e)
				if c2.Landmarks[0] != saved {
					t.Fatal("immutable landmark metadata")
				}
			}
		}
		decoded, opaque := 0, 0
		for i := 0; i < info.BlockCount; i++ {
			q, e := v.Block(i)
			must(e)
			want := data[x.Source][q.Offset : q.Offset+q.CompressedSize]
			if sha256.Sum256(want) != q.SHA256 {
				t.Fatal("exact block source")
			}
			p := make([]byte, len(want))
			n, e := v.ReadRawAt(i, p, 0)
			must(e)
			if n != len(p) || !bytes.Equal(p, want) {
				t.Fatal("exact opaque raw block")
			}
			if len(want) > 1 {
				off := int64(len(want) / 2)
				p = make([]byte, 7)
				n, e = v.ReadRawAt(i, p, off)
				nn := min(len(want)-int(off), len(p))
				if n != nn || !bytes.Equal(p[:n], want[off:off+int64(n)]) || nn < len(p) && !errors.Is(e, io.EOF) || nn == len(p) && e != nil {
					t.Fatal("selected block", x.Source, i, n, e)
				}
			}
			key := fmt.Sprintf("%s/%d", x.Source, q.Offset)
			o, known := expected[key]
			if !known && x.Source == "quickcheck30-truncated.cram" {
				// Actual producer fixture is exact complete-source prefix, so
				// independently verified compressed offsets and rANS oracle remain identical.
				o, known = expected[fmt.Sprintf("quickcheck30.cram/%d", q.Offset)]
			}
			if known && q.Method != 3 {
				p, e = v.DecodeBlock(i, max(q.DecodedSize, q.CompressedSize))
				must(e)
				if int64(len(p)) != o.n || fmt.Sprintf("%x", sha256.Sum256(p)) != o.sha {
					t.Fatal("independent decoded primitive", x.Source, i, q.Method)
				}
				decoded++
			} else if !known {
				if _, e = v.DecodeBlock(i, max(q.DecodedSize, q.CompressedSize)); !errors.Is(e, errRepUnsupported) {
					t.Fatal("opaque codec should not be claimed supported", x.Source, i, q.Method, e)
				}
				opaque++
			}
			if max(q.DecodedSize, q.CompressedSize) > 0 {
				if _, e = v.DecodeBlock(i, max(q.DecodedSize, q.CompressedSize)-1); e == nil {
					t.Fatal("explicit decode allocation budget")
				}
			}
		}
		t.Logf("actual native immutable CRAM=%s containers=%d blocks=%d decoded independently verified=%d opaque=%d terminal=%v", x.Source, info.ContainerCount, info.BlockCount, decoded, opaque, info.TerminalEOF)
		if x.Source == "quickcheck30.cram" {
			pinned = v
		} else {
			must(v.Close())
		}
	}
	if pinned == nil {
		t.Fatal("old root not pinned")
	}
	for _, name := range []string{"bad.cram", "mid.cram"} {
		if v, e := s.FileTreeOpenCRAM(context.Background(), root.Tree, root.Gen, "/"+name, true, 0); e == nil {
			v.Close()
			t.Fatal("invalid framing", name)
		}
	}
	if v, e := s.FileTreeOpenCRAM(context.Background(), root.Tree, root.Gen, "/quickcheck30.cram", false, 128); e == nil {
		v.Close()
		t.Fatal("index charge")
	}
	c, cancel := context.WithCancel(context.Background())
	cancel()
	if v, e := s.FileTreeOpenCRAM(c, root.Tree, root.Gen, "/quickcheck30.cram", false, 0); !errors.Is(e, context.Canceled) {
		if v != nil {
			v.Close()
		}
		t.Fatal("canceled", e)
	}
	old := root.Gen
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	put(w, "quickcheck30.cram", data["range.cram"])
	root, e = w.Commit()
	must(e)
	must(w.Close())
	if e = s.FileTreeDeleteGeneration(root.Tree, old); e == nil {
		t.Fatal("old reader pin lost")
	}
	if pinned.Info().Generation != old || pinned.Info().SHA256 != sha256.Sum256(data["quickcheck30.cram"]) {
		t.Fatal("old source identity")
	}
	fresh, e := s.FileTreeOpenCRAM(context.Background(), root.Tree, 0, "/quickcheck30.cram", false, 0)
	must(e)
	if fresh.Info().SHA256 != sha256.Sum256(data["range.cram"]) {
		t.Fatal("new source")
	}
	must(pinned.Close())
	must(s.FileTreeDeleteGeneration(root.Tree, old))
	if _, e = pinned.Block(0); !errors.Is(e, fs.ErrClosed) {
		t.Fatal("closed view")
	}
	must(fresh.Close())
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

func TestBacklogNativeNx16Decode2913(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Source                              string
		Method, Offset, Compressed, Decoded int
		OriginalSHA                         string `json:"original_sha"`
		PlainSHA                            string `json:"plain_sha"`
		WireSHA                             string `json:"wire_sha"`
		ObservedFlags                       int    `json:"observed_flags"`
	}
	var actual struct{ Rows []row }
	b, e := os.ReadFile("/tmp/zs-resume/studies/2897/out/result.json")
	must(e)
	must(json.Unmarshal(b, &actual))
	var generated []row
	b, e = os.ReadFile("/tmp/zs-resume/studies/2912/out/manifest.json")
	must(e)
	must(json.Unmarshal(b, &generated))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("cramNx16"))
	files := map[string][]byte{}
	flags := map[byte]int{}
	count, decoded, compressed := 0, 0, 0
	at := time.Now()
	check := func(raw []byte, x row, expectedSHA string) {
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != expectedSHA {
			t.Fatal("actual source pin")
		}
		node, e := s.PutObject("cramNx16", fmt.Sprintf("block-%d", count), raw, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(node.manifestUUID, node.manifestSHA256)
		must(e)
		rd := s.newManifestReaderAt(m)
		p := make([]byte, len(raw))
		n, e := rd.ReadAt(p, 0)
		rd.close()
		if n != len(p) || e != nil && e != io.EOF || !bytes.Equal(p, raw) {
			t.Fatal("native source")
		}
		result, e := cramNxDecode(p, x.Decoded, 2<<20, 0)
		if e != nil {
			t.Fatalf("actual Nx16 source=%s offset=%d flags=%02x size=%d decoded=%d: %v", x.Source, x.Offset, raw[0], len(raw), x.Decoded, e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(result)) != x.PlainSHA {
			t.Fatal("independent official decoder identity", x.Source, x.Offset, raw[0])
		}
		count++
		flags[raw[0]]++
		decoded += len(result)
		compressed += len(raw)
	}
	for _, x := range actual.Rows {
		if x.Method != 5 {
			continue
		}
		if files[x.Source] == nil {
			f, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-cram2894", x.Source))
			must(e)
			files[x.Source] = f
		}
		check(files[x.Source][x.Offset:x.Offset+x.Compressed], x, x.OriginalSHA)
	}
	if count != 98 || compressed != 34876 {
		t.Fatal("actual original producer scope", count, compressed)
	}
	seen := map[string]bool{}
	for _, x := range generated {
		if seen[x.WireSHA] {
			continue
		}
		seen[x.WireSHA] = true
		raw, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-rans2912", x.WireSHA+".rans"))
		must(e)
		check(raw, x, x.WireSHA)
		if _, e = cramNxDecode(raw[:len(raw)-1], x.Decoded, 2<<20, 0); e == nil {
			t.Fatal("truncated producer primitive accepted")
		}
		if _, e = cramNxDecode(append(bytes.Clone(raw), 0), x.Decoded, 2<<20, 0); e == nil {
			t.Fatal("trailing producer bytes accepted")
		}
		bad := bytes.Clone(raw)
		bad[0] |= 2
		if _, e = cramNxDecode(bad, x.Decoded, 2<<20, 0); e == nil {
			t.Fatal("reserved flag accepted")
		}
		if _, e = cramNxDecode(raw, x.Decoded, int64(max(len(raw), x.Decoded)-1), 0); e == nil {
			t.Fatal("explicit budget exceeded")
		}
	}
	if len(seen) != 48 {
		t.Fatal("actual distinct producer profiles", len(seen))
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual native source Nx16 original=98 generated=%d unique-by-wire count=%d decoded=%d compressed=%d flags=%v wall=%s", len(seen), count, decoded, compressed, flags, time.Since(at))
}
