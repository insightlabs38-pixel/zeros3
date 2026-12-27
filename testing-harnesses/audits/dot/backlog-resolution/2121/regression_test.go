package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeOrderedScientificFilters2121(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	dir := "/tmp/zs-resume/studies/2121"
	type arr struct {
		Original string `json:"original_sha256"`
		Updated  string `json:"updated_sha256"`
		Bytes    int64
		Update   string `json:"update_hex"`
	}
	var fixture struct {
		Arrays map[string]arr
		Files  []struct {
			Path   string
			Bytes  int64
			SHA256 string
		}
	}
	j, e := os.ReadFile(filepath.Join(dir, "fixture.json"))
	must(e)
	must(json.Unmarshal(j, &fixture))
	for _, f := range fixture.Files {
		b, e := os.ReadFile(filepath.Join(dir, f.Path))
		must(e)
		h := sha256.Sum256(b)
		if int64(len(b)) != f.Bytes || hex.EncodeToString(h[:]) != f.SHA256 {
			t.Fatal("actual source identity", f.Path)
		}
	}
	for _, format := range []string{"v2", "v3"} {
		t.Run(format, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			r, e := s.ArrayImportDir(ctx, filepath.Join(dir, format), "", "")
			must(e)
			check := func(gen uint64, updated bool) {
				v, e := s.ArrayCheck(r.Tree, gen, "", true)
				must(e)
				if v.Damaged != 0 {
					t.Fatal("native array check", v)
				}
				for key, a := range fixture.Arrays {
					if !strings.HasPrefix(key, format+"/") {
						continue
					}
					name := strings.TrimPrefix(key, format+"/")
					b, _, e := s.ArrayRead(r.Tree, gen, name, "", false)
					must(e)
					h := sha256.Sum256(b)
					want := a.Original
					if updated {
						want = a.Updated
					}
					if int64(len(b)) != a.Bytes || hex.EncodeToString(h[:]) != want {
						t.Fatalf("actual filtered logical %s updated=%t got%x want%s", key, updated, h, want)
					}
					ok := false
					for _, x := range v.Arrays {
						if x.Path == name {
							ok = x.Digest == want && x.Opaque == "" && len(x.Problems) == 0
						}
					}
					if !ok {
						t.Fatal("native full structural check", key)
					}
				}
			}
			check(r.Generation, false)
			gen := r.Generation
			for key, a := range fixture.Arrays {
				if !strings.HasPrefix(key, format+"/") {
					continue
				}
				name := strings.TrimPrefix(key, format+"/")
				b, e := hex.DecodeString(a.Update)
				must(e)
				x, e := s.ArrayChange(ctx, ArrayChange{Tree: r.Tree, Path: name, Write: &ArrayWrite{Region: "1:3,2:4,3:6", Data: b}})
				must(e)
				gen = x.Generation
			}
			check(gen, true)
			check(r.Generation, false)
			dif, e := s.ArrayDiffs(r.Tree, r.Generation, r.Tree, gen, "")
			must(e)
			for _, q := range dif.Arrays {
				a := fixture.Arrays[format+"/"+q.Path]
				if a.Original != a.Updated && (q.Elements == 0 || q.Metadata) {
					t.Fatal("native diff", q)
				}
			}
			rd, e := s.FileTreeOpenReader(r.Tree, gen)
			must(e)
			for _, f := range fixture.Files {
				if !strings.HasPrefix(f.Path, format+"/") {
					continue
				}
				name := strings.TrimPrefix(f.Path, format+"/")
				if !strings.HasPrefix(filepath.Base(name), ".") && filepath.Base(name) != "zarr.json" {
					continue
				}
				h, e := rd.Open(name)
				must(e)
				b := make([]byte, f.Bytes)
				n, e := h.ReadAt(b, 0)
				must(e)
				sha := sha256.Sum256(b)
				if n != len(b) || hex.EncodeToString(sha[:]) != f.SHA256 {
					t.Fatal("metadata rewrite", f.Path)
				}
			}
			out, e := os.MkdirTemp(dir, "native-"+format+"-")
			must(e)
			must(os.Remove(out))
			_, e = rd.Export("", out, false)
			must(e)
			rd.Close()
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual ordered native %s source+modified arrays exact and original metadata, export=%s", format, out)
		})
	}
	for _, unit := range []int{1, 2, 4, 8, 16, 32} {
		b := make([]byte, unit*19)
		for i := range b {
			b[i] = byte(i * 17)
		}
		enc, e := arrayShuffleBytes(b, unit, false)
		must(e)
		dec, e := arrayShuffleBytes(enc, unit, true)
		must(e)
		if !bytes.Equal(b, dec) {
			t.Fatal("shuffle exact")
		}
	}
	if _, e := arrayShuffleBytes([]byte{1, 2, 3}, 2, false); e == nil {
		t.Fatal("nonintegral filter accepted")
	}
}
