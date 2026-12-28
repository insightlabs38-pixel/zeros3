package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestBacklogNativeCFrameCompose2554(t *testing.T) {
	type frame struct{ Name, Path, SHA string }
	b, e := os.ReadFile("/tmp/zs-resume/studies/2495/fixtures.json")
	if e != nil {
		t.Fatal(e)
	}
	var old []frame
	if e = json.Unmarshal(b, &old); e != nil {
		t.Fatal(e)
	}
	fixtures := map[string]frame{}
	for _, q := range old {
		fixtures[q.Name] = q
	}
	var sf struct {
		Rows []struct {
			Name, Mode, Path string
			Stage            int
			Files            map[string]struct{ SHA string }
		}
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/2539/fixtures.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &sf); e != nil {
		t.Fatal(e)
	}
	for _, r := range sf.Rows {
		if r.Mode == "contig" && r.Name != "virtual-zero" {
			name := fmt.Sprintf("%s-small-%d", r.Name, r.Stage)
			fixtures[name] = frame{name, r.Path, r.Files["frame"].SHA}
		}
	}
	for _, pair := range [][2]string{{"map-old", "map-new"}, {"point-old", "point-new"}, {"air-small-0", "air-small-1"}, {"sift-small-0", "sift-small-1"}} {
		for _, mapped := range []bool{true} {
			t.Run(pair[0]+fmt.Sprint(mapped), func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				must(s.CreateBucket("ephemeral-source"))
				root, e := s.FileTreeCreate()
				must(e)
				seen := map[[32]byte]int64{}
				for k, name := range pair {
					f := fixtures[name]
					raw, e := os.ReadFile(f.Path)
					must(e)
					if fmt.Sprintf("%x", sha256.Sum256(raw)) != f.SHA {
						t.Fatal("actual producer pin", name)
					}
					oldAlloc := s.allocatedBytes()
					var pieces []FileTreePiece
					var entry *objectEntry
					if mapped {
						entry, e = s.PutObject("ephemeral-source", "frame", raw, "", nil)
						must(e)
						man, e := s.readVerifiedManifest(entry.manifestUUID, entry.manifestSHA256)
						must(e)
						if man.ObjectSHA256 != f.SHA || man.TotalLength != int64(len(raw)) {
							t.Fatal("actual object manifest identity")
						}
						for i, r := range man.Chunks {
							pieces = append(pieces, FileTreePiece{SHA256: r.SHA256, Length: r.Length, Open: i == len(man.Chunks)-1})
						}
					}
					size := int64(len(raw))
					req := ComposeRequest{Version: 3, Sources: []ComposeSource{{Bucket: "ephemeral-source", Key: "frame", ETag: entry.etag}}, Size: &size, SHA256: f.SHA, Into: &ComposeInto{Tree: root.Tree, Path: "/array.b2nd", Expect: root.Gen}}
					res, e := s.Compose(context.Background(), req)
					must(e)
					if res.ComposeIntoResult == nil || res.Tree != root.Tree || res.Reused != size || res.Copied != 0 {
						t.Fatal("native existing compose reused extent receipt", res)
					}
					root, e = s.FileTreeRootAt(res.Tree, res.Generation)
					must(e)
					must(s.DeleteObject("ephemeral-source", "frame"))
					t.Logf("public native Compose reused=%d copied=%d generation=%d", res.Reused, res.Copied, res.Generation)
					s.sealSegments()
					inner := map[[32]byte]bool{}
					needs, e := s.ftNeedsOf(root, nil, inner)
					must(e)
					unique := map[[32]byte]bool{}
					var add, dat, meta int64
					for _, d := range needs {
						if unique[d.sha] {
							continue
						}
						unique[d.sha] = true
						n := int64(d.length)
						if old, ok := seen[d.sha]; ok {
							if old != n {
								t.Fatal("reference length")
							}
							continue
						}
						seen[d.sha] = n
						add += n
						if inner[d.sha] {
							meta += n
						} else {
							dat += n
						}
					}
					rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
					must(e)
					src, e := rd.Open("/array.b2nd")
					must(e)
					got := make([]byte, len(raw))
					n, e := src.ReadAt(got, 0)
					must(e)
					if n != len(raw) || !bytes.Equal(got, raw) {
						t.Fatal("mapped native tree exact bytes")
					}
					if mapped {
						ext, e := src.extents(0, src.Info.Size, func(e ftExt) ftExt { return e })
						must(e)
						if len(ext) != len(pieces) {
							t.Fatal("mapped native exact reference count", len(ext), len(pieces))
						}
						for i, x := range ext {
							p := pieces[i]
							if fmt.Sprintf("%x", x.sum) != p.SHA256 || x.n != p.Length {
								t.Fatal("mapped native reference identity")
							}
						}
					}
					must(rd.Check())
					must(rd.Close())
					t.Logf("stage=%d mapped=%v sourceBytes=%d mappedPieces=%d nativeAdded=%d data=%d map=%d allocatedDelta=%d", k, mapped, len(raw), len(pieces), add, dat, meta, s.allocatedBytes()-oldAlloc)
				}
				g, e := s.rootGenerations(fileTreeKind, root.Tree)
				must(e)
				for _, n := range g {
					rd, e := s.FileTreeOpenReader(root.Tree, n)
					must(e)
					must(rd.Check())
					must(rd.Close())
				}
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
			})
		}
	}
}
