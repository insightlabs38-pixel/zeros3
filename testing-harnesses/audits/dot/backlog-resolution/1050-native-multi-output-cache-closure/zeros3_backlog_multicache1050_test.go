package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type mc1050Digest struct {
	Digest string `json:"digest"`
	Size   int    `json:"size"`
}
type mc1050Action struct {
	Action  string                  `json:"action"`
	Outputs map[string]mc1050Digest `json:"outputs"`
}
type mc1050Manifest struct {
	History [][]mc1050Action `json:"history"`
}

func TestBacklogMultiCache1050(t *testing.T) {
	p := os.Getenv("ZEROS3_BACKLOG_1050_CORPUS")
	raw, e := os.ReadFile(filepath.Join(p, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var manifest mc1050Manifest
	if e = json.Unmarshal(raw, &manifest); e != nil || len(manifest.History) != 4 {
		t.Fatalf("manifest %v", e)
	}
	body := func(d mc1050Digest) []byte {
		b, e := os.ReadFile(filepath.Join(p, "corpus", d.Digest))
		if e != nil || len(b) != d.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != d.Digest {
			t.Fatalf("body %v %v", d, e)
		}
		return b
	}
	for _, mode := range []string{"action-copy", "cas-closure"} {
		t.Run(mode, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			dst, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer dst.Close()
			root, e := s.FileTreeCreate()
			if e != nil {
				t.Fatal(e)
			}
			old := map[string][]byte{}
			var history []map[string][]byte
			var gens []uint64
			var transfer int64
			verify := func(store *Store, id string, gen uint64, want map[string][]byte) {
				t.Helper()
				r, e := store.FileTreeOpenReader(id, gen)
				if e != nil {
					t.Fatal(e)
				}
				defer r.Close()
				if e = r.Check(); e != nil {
					t.Fatal(e)
				}
				for name, expected := range want {
					f, e := r.Open(name)
					if e != nil {
						t.Fatal(e)
					}
					if f.Info.Size != int64(len(expected)) {
						t.Fatalf("size %s %d/%d", name, f.Info.Size, len(expected))
					}
					got := make([]byte, len(expected))
					if len(got) > 0 {
						n, e := f.ReadAt(got, 0)
						if n != len(got) || e != nil && e != io.EOF {
							t.Fatalf("read %s %d %v", name, n, e)
						}
					}
					if !bytes.Equal(got, expected) {
						t.Fatalf("read %s differs", name)
					}
				}
				all := 0
				e = r.Walk("", func(i FileTreeInfo) error {
					if i.Type.IsRegular() {
						all++
					}
					return nil
				})
				if e != nil {
					t.Fatal(e)
				}
				if all != len(want) {
					t.Fatalf("file count %d/%d", all, len(want))
				}
			}
			for epoch, actions := range manifest.History {
				want := map[string][]byte{}
				for _, a := range actions {
					row, e := json.Marshal(a)
					if e != nil {
						t.Fatal(e)
					}
					want["ac/"+a.Action] = row
					for name, d := range a.Outputs {
						b := body(d)
						dest := "cas/" + d.Digest
						if mode == "action-copy" {
							dest = "out/" + a.Action + "/" + name
						}
						want[dest] = b
					}
				}
				tr, e := s.FileTreeOpen(root.Tree, 0)
				if e != nil {
					t.Fatal(e)
				}
				if mode == "action-copy" {
					prevAct := map[string]bool{}
					for n := range old {
						if strings.HasPrefix(n, "ac/") {
							prevAct[strings.TrimPrefix(n, "ac/")] = true
						}
					}
					for _, a := range actions {
						delete(prevAct, a.Action)
					}
					for _, a := range slices.Sorted(maps.Keys(prevAct)) {
						if e = tr.RemoveAll("out/" + a); e != nil {
							t.Fatal(e)
						}
					}
				}
				for _, name := range slices.Sorted(maps.Keys(old)) {
					if _, ok := want[name]; !ok && !(mode == "action-copy" && strings.HasPrefix(name, "out/")) {
						if e = tr.Remove(name); e != nil {
							t.Fatal(e)
						}
					}
				}
				for _, name := range slices.Sorted(maps.Keys(want)) {
					b := want[name]
					if prev, ok := old[name]; ok && bytes.Equal(prev, b) {
						continue
					}
					if e = tr.MkdirAll(path.Dir(name), 0755); e != nil {
						t.Fatal(e)
					}
					f, e := tr.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
					if e != nil {
						t.Fatal(e)
					}
					if len(b) > 0 {
						n, e := f.WriteAt(b, 0)
						if n != len(b) || e != nil {
							t.Fatalf("write %s %d %v", name, n, e)
						}
					}
					if e = f.Close(); e != nil {
						t.Fatal(e)
					}
				}
				r, e := tr.Commit()
				if e != nil {
					t.Fatal(e)
				}
				if e = tr.Close(); e != nil {
					t.Fatal(e)
				}
				gens = append(gens, r.Gen)
				history = append(history, want)
				old = want
				verify(s, root.Tree, r.Gen, want)
				var full, delta bytes.Buffer
				fr, e := s.FileTreeBundleExport(root.Tree, r.Gen, 0, &full)
				if e != nil {
					t.Fatal(e)
				}
				base := uint64(0)
				if epoch > 0 {
					base = gens[epoch-1]
				}
				dr, e := s.FileTreeBundleExport(root.Tree, r.Gen, base, &delta)
				if e != nil {
					t.Fatal(e)
				}
				ir, e := dst.FileTreeBundleImport(bytes.NewReader(delta.Bytes()), false)
				if e != nil || ir.Root.Gen != r.Gen || ir.Root.commit != r.commit {
					t.Fatalf("import %v %v", ir, e)
				}
				verify(dst, root.Tree, r.Gen, want)
				for _, a := range actions {
					encoded := want["ac/"+a.Action]
					var a2 mc1050Action
					if e = json.Unmarshal(encoded, &a2); e != nil {
						t.Fatal(e)
					}
					for name, d := range a2.Outputs {
						key := "cas/" + d.Digest
						if mode == "action-copy" {
							key = "out/" + a.Action + "/" + name
						}
						b, ok := want[key]
						if !ok || len(b) != d.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != d.Digest {
							t.Fatal("closure")
						}
					}
				}
				logical := 0
				for _, b := range want {
					logical += len(b)
				}
				transfer += int64(delta.Len())
				t.Logf("multicache1050 mode=%s epoch=%d gen=%d actions=%d files=%d logical=%d full_bytes=%d full_chunks=%d delta_bytes=%d delta_chunks=%d transfer=%d", mode, epoch, r.Gen, len(actions), len(want), logical, full.Len(), fr.Chunks, delta.Len(), dr.Chunks, transfer)
			}
			for i, g := range gens {
				verify(s, root.Tree, g, history[i])
				verify(dst, root.Tree, g, history[i])
			}
			t.Logf("multicache1050 complete mode=%s generations=%d transfer=%d", mode, len(gens), transfer)
		})
	}
}
