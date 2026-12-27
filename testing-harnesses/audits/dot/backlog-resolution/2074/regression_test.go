package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

type deltaFile2074 struct {
	Path           string
	Size           int64
	DataChange     *bool
	DeletionVector json.RawMessage
}
type deltaAction2074 struct {
	Add, Remove *deltaFile2074
	Protocol    *struct {
		MinReaderVersion int
		ReaderFeatures   []string
	}
	MetaData *struct{ Configuration map[string]string }
}
type expectedDelta2074 struct {
	Version   int `json:"version"`
	LiveFiles map[string]struct {
		Bytes  int64  `json:"bytes"`
		SHA256 string `json:"sha256"`
	} `json:"live_files"`
	LogSHA256 string `json:"log_sha256"`
}

func deltaPath2074(raw string) (string, error) {
	u, e := url.Parse(raw)
	if e != nil {
		return "", e
	}
	if u.IsAbs() || u.Host != "" || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" {
		return "", fmt.Errorf("outside relative closure scope")
	}
	n := u.Path
	if n == "" || strings.Contains(n, "\\") || strings.HasPrefix(n, "/") || path.Clean(n) != n || n == ".." || strings.HasPrefix(n, "../") {
		return "", fmt.Errorf("invalid local relative path")
	}
	return n, nil
}
func TestBacklogActualDeltaNativeTrees2074(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2073"
	raw, e := os.ReadFile(filepath.Join(dir, "RESULTS.json"))
	must(e)
	var manifest struct {
		Latest  int
		History []expectedDelta2074
	}
	must(json.Unmarshal(raw, &manifest))
	if manifest.Latest != 4 || len(manifest.History) != 5 {
		t.Fatal("actual five producer versions")
	}
	root := filepath.Join(dir, "table")
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	tree, e := s.FileTreeCreate()
	must(e)
	id := tree.Tree
	active := map[string]int64{}
	prefix := map[string][]byte{}
	prior := map[string][]byte{}
	all := []map[string][]byte{}
	roots := []*FileTreeRoot{}
	proto, meta := false, false
	falseActions := 0
	readTree := func(store *Store, wantRoot *FileTreeRoot, want map[string][]byte) map[string][]byte {
		rd, e := store.FileTreeOpenReader(wantRoot.Tree, wantRoot.Gen)
		must(e)
		defer rd.Close()
		if rd.Root().Commitment() != wantRoot.Commitment() {
			t.Fatal("native commitment")
		}
		got := map[string][]byte{}
		must(rd.Walk("", func(x FileTreeInfo) error {
			if x.Type == fs.ModeDir {
				return nil
			}
			if x.Type != 0 {
				return fmt.Errorf("nonregular")
			}
			f, e := rd.Open(x.Path)
			if e != nil {
				return e
			}
			p := make([]byte, x.Size)
			if len(p) > 0 {
				n, e := f.ReadAt(p, 0)
				if n != len(p) || e != nil && e != io.EOF {
					return fmt.Errorf("native file read %s %d %v", x.Path, n, e)
				}
			}
			got[x.Path] = p
			return nil
		}))
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("actual closure mismatch got %d want %d", len(got), len(want))
		}
		return got
	}
	for _, h := range manifest.History {
		name := fmt.Sprintf("_delta_log/%020d.json", h.Version)
		b, e := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != h.LogSHA256 {
			t.Fatal("actual original log digest")
		}
		prefix[name] = b
		adds := map[string]int64{}
		removes := map[string]bool{}
		scan := bufio.NewScanner(bytes.NewReader(b))
		scan.Buffer(make([]byte, 64<<10), 16<<20)
		for scan.Scan() {
			var a deltaAction2074
			must(json.Unmarshal(scan.Bytes(), &a))
			if a.Protocol != nil {
				if a.Protocol.MinReaderVersion != 1 || len(a.Protocol.ReaderFeatures) != 0 {
					t.Fatal("unsupported reader protocol")
				}
				proto = true
			}
			if a.MetaData != nil {
				m := a.MetaData.Configuration["delta.columnMapping.mode"]
				if m != "" && m != "none" {
					t.Fatal("mapping outside scope")
				}
				meta = true
			}
			for i, f := range []*deltaFile2074{a.Add, a.Remove} {
				if f == nil {
					continue
				}
				n, e := deltaPath2074(f.Path)
				must(e)
				if f.DataChange == nil || len(f.DeletionVector) != 0 && string(f.DeletionVector) != "null" {
					t.Fatal("unsupported DV/action")
				}
				if !*f.DataChange {
					falseActions++
				}
				if i == 0 {
					if _, ok := adds[n]; ok || f.Size < 0 {
						t.Fatal("invalid add")
					}
					adds[n] = f.Size
				} else {
					if removes[n] {
						t.Fatal("duplicate remove")
					}
					removes[n] = true
				}
			}
		}
		must(scan.Err())
		if !proto || !meta {
			t.Fatal("missing protocol or metadata")
		}
		for n := range removes {
			if _, ok := adds[n]; ok {
				t.Fatal("same-key add/remove outside scope")
			}
			delete(active, n)
		}
		for n, size := range adds {
			active[n] = size
		}
		if len(active) != len(h.LiveFiles) {
			t.Fatal("actual producer closure count")
		}
		want := map[string][]byte{}
		for n, v := range prefix {
			want[n] = v
		}
		for n, size := range active {
			desc, ok := h.LiveFiles[n]
			if !ok || desc.Bytes != size {
				t.Fatal("native parsed active path/size")
			}
			p, e := os.ReadFile(filepath.Join(root, filepath.FromSlash(n)))
			must(e)
			if int64(len(p)) != size || fmt.Sprintf("%x", sha256.Sum256(p)) != desc.SHA256 {
				t.Fatal("exact producer file")
			}
			want[n] = p
		}
		w, e := s.FileTreeOpen(id, tree.Gen)
		must(e)
		for n := range prior {
			if _, ok := want[n]; !ok {
				must(w.Remove(n))
			}
		}
		keys := make([]string, 0, len(want))
		for k := range want {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, n := range keys {
			v := want[n]
			if p, ok := prior[n]; ok && bytes.Equal(p, v) {
				continue
			}
			if d := path.Dir(n); d != "." {
				must(w.MkdirAll(d, 0755))
			}
			f, e := w.OpenFile(n, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
			must(e)
			nwritten, e := f.WriteAt(v, 0)
			must(e)
			if nwritten != len(v) {
				t.Fatal("short native write")
			}
			must(f.Close())
		}
		tree, e = w.Commit()
		must(e)
		must(w.Close())
		roots = append(roots, tree)
		all = append(all, want)
		prior = want
		readTree(s, tree, want)
		t.Logf("actual Delta version=%d tree generation=%d files=%d live-parquet=%d root=%x", h.Version, tree.Gen, len(want), len(active), tree.Commitment())
	}
	if falseActions != 6 {
		t.Fatal("actual compaction actions", falseActions)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	target := roots[len(roots)-1]
	want := all[len(all)-1]
	var fullTarget bytes.Buffer
	full, e := s.FileTreeBundleExport(id, target.Gen, 0, &fullTarget)
	must(e)
	t.Logf("actual target full bundle=%d chunks=%d payload=%d", fullTarget.Len(), full.Chunks, full.ChunkBytes)
	out := "/tmp/zs-resume/studies/2074/restored"
	must(os.RemoveAll(out))
	must(os.MkdirAll(out, 0700))
	for i, base := range roots[:len(roots)-1] {
		var seed, delta bytes.Buffer
		a, e := s.FileTreeBundleExport(id, base.Gen, 0, &seed)
		must(e)
		b, e := s.FileTreeBundleExport(id, target.Gen, base.Gen, &delta)
		must(e)
		dst, e := OpenStore(t.TempDir())
		must(e)
		imported, e := dst.FileTreeBundleImport(bytes.NewReader(seed.Bytes()), false)
		must(e)
		if imported.Root.Commitment() != base.Commitment() {
			t.Fatal("base imported commitment")
		}
		readTree(dst, base, all[i])
		imported, e = dst.FileTreeBundleImport(bytes.NewReader(delta.Bytes()), false)
		must(e)
		if imported.Root.Commitment() != target.Commitment() {
			t.Fatal("target imported commitment")
		}
		got := readTree(dst, target, want)
		v, e := dst.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		must(dst.Close())
		for n, p := range got {
			q := filepath.Join(out, fmt.Sprintf("base-%d", i), filepath.FromSlash(n))
			must(os.MkdirAll(filepath.Dir(q), 0700))
			must(os.WriteFile(q, p, 0600))
		}
		t.Logf("actual native base=%d target=%d seed-bundle=%d seed-chunks=%d delta-bundle=%d delta-chunks=%d delta-payload=%d", i, manifest.Latest, seed.Len(), a.Chunks, delta.Len(), b.Chunks, b.ChunkBytes)
	}
}
