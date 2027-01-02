package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type row5451 struct {
	v           int64
	present     bool
	name        string
	textPresent bool
}

func putValue5451(h hash.Hash, t TypedType, v TypedValue) {
	if v.State != TypedPresent {
		h.Write([]byte{0})
		return
	}
	h.Write([]byte{1})
	if t.Kind == TypedInt64 {
		h.Write(binary.LittleEndian.AppendUint64(nil, uint64(v.Int())))
	} else {
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(v.B))))
		h.Write(v.B)
	}
}
func TestNativeContentRelationHeaderCache5464(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZS_PAGE5451_MANIFEST"))
	if e != nil {
		t.Fatal(e)
	}
	var profiles []file5451
	if e = json.Unmarshal(raw, &profiles); e != nil || len(profiles) != 4 {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	tree, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.FileTreeOpen(tree.Tree, tree.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.SyncDir(os.Getenv("ZS_PAGE5451_DIR"), "", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
		t.Fatal(e)
	}
	tree, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	original := tree
	ctx := context.Background()
	countDirs := func(root *FileTreeRoot) int {
		k := &s.vols.plans
		k.mu.Lock()
		defer k.mu.Unlock()
		if k.pageBuilding != 0 {
			t.Fatal("unreleased relation directory learning budget", k.pageBuilding)
		}
		keys := map[relHeaderKey]bool{}
		for _, m := range k.pageHeaders {
			for a := range m {
				if !a.content && a.root == root.commit {
					keys[a] = true
				}
			}
		}
		for _, m := range k.pageAliases {
			for a, target := range m {
				if a.root == root.commit && (k.pageHeaders[0][target] != nil || k.pageHeaders[1][target] != nil) {
					keys[a] = true
				}
			}
		}
		return len(keys)
	}
	check := func(root *FileTreeRoot, path string, p file5451, selective bool) {
		t.Helper()
		rel, e := s.RelationOpen(RelFrom{Kind: "tree", ID: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.commit), Path: path})
		if e != nil {
			t.Fatal(e)
		}
		defer rel.Close()
		names := []string{"v", "t", "project", "filename"}
		op, e := rel.Scan(RelScanOptions{Columns: names, Workers: 2})
		if e != nil {
			t.Fatal(e)
		}
		fields := op.Fields()
		hs := map[[2]int]hash.Hash{}
		var rows []row5451
		for {
			b, e := op.Next(ctx)
			if e != nil {
				t.Fatal(e)
			}
			if b == nil {
				break
			}
			for _, r := range b.Places() {
				g := int((b.base + int64(r)) / 8192)
				for i, f := range fields {
					k := [2]int{g, i}
					if hs[k] == nil {
						hs[k] = sha256.New()
					}
					putValue5451(hs[k], f.Type, b.Cols[i].Value(f.Type, r))
				}
				v, n := b.Cols[0].Value(fields[0].Type, r), b.Cols[3].Value(fields[3].Type, r)
				rows = append(rows, row5451{v.Int(), v.State == TypedPresent, string(n.B), n.State == TypedPresent})
			}
		}
		if e = op.Close(); e != nil {
			t.Fatal(e)
		}
		for _, q := range p.Tests {
			if q.Mode != "full" {
				continue
			}
			i := slices.Index(names, q.Field)
			h := hs[[2]int{q.Group, i}]
			if h == nil || fmt.Sprintf("%x", h.Sum(nil)) != q.SHA256 {
				t.Fatal("native tree relation producer identity", path, q.Field, q.Group)
			}
		}
		if len(rows) != 21559 {
			t.Fatal("rows", len(rows))
		}
		dirs := countDirs(root)
		if dirs == 0 {
			t.Fatal("no native relation directory")
		}
		if !selective {
			return
		}
		var values []int64
		for _, r := range rows {
			if r.present {
				values = append(values, r.v)
			}
		}
		slices.Sort(values)
		threshold := values[len(values)*99/100]
		var expected []row5451
		for _, r := range rows {
			if r.present && r.v >= threshold {
				expected = append(expected, r)
			}
		}
		for i := 0; i < 2; i++ {
			o, e := rel.Scan(RelScanOptions{Columns: []string{"v", "filename"}, Where: &RelExpr{Op: "ge", Args: []RelExpr{{Field: "v"}, {Value: json.RawMessage(fmt.Sprint(threshold))}}}, Workers: 2})
			if e != nil {
				t.Fatal(e)
			}
			var got []row5451
			for {
				b, e := o.Next(ctx)
				if e != nil {
					t.Fatal(e)
				}
				if b == nil {
					break
				}
				for _, r := range b.Places() {
					v, n := b.Cols[0].Value(o.Fields()[0].Type, r), b.Cols[1].Value(o.Fields()[1].Type, r)
					got = append(got, row5451{v.Int(), v.State == TypedPresent, string(n.B), n.State == TypedPresent})
				}
			}
			if e = o.Close(); e != nil || !slices.Equal(got, expected) {
				t.Fatal("selective native exact", path, i, len(got), len(expected), e)
			}
			if countDirs(root) < dirs {
				t.Fatal("unexpected cache eviction on small profile")
			}
		}
		t.Logf("root%d path%s nativeDirs%d rows%d selected%d", root.Gen, path, dirs, len(rows), len(expected))
	}
	for _, p := range profiles {
		check(original, p.File, p, true)
	}
	contentPointers := func() map[relHeaderKey]*relHeaderDir {
		k := &s.vols.plans
		k.mu.Lock()
		defer k.mu.Unlock()
		out := map[relHeaderKey]*relHeaderDir{}
		for _, m := range k.pageHeaders {
			for a, d := range m {
				if a.content {
					out[a] = d
				}
			}
		}
		return out
	}
	before := contentPointers()
	if len(before) == 0 {
		t.Fatal("no exact native content directories")
	}
	w, e = s.FileTreeOpen(original.Tree, original.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Mkdir("unrelated-directory", 0755); e != nil {
		t.Fatal(e)
	}
	if e = w.Rename(profiles[1].File, "renamed.parquet"); e != nil {
		t.Fatal(e)
	}
	sparse, e := w.OpenFile("sparse-control", os.O_WRONLY|os.O_CREATE, 0644)
	if e != nil {
		t.Fatal(e)
	}
	if n, e := sparse.WriteAt([]byte{1}, 4096); n != 1 || e != nil {
		t.Fatal(n, e)
	}
	if e = sparse.Close(); e != nil {
		t.Fatal(e)
	}
	moved, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	for i, p := range profiles {
		path := p.File
		if i == 1 {
			path = "renamed.parquet"
		}
		check(moved, path, p, true)
	}
	after := contentPointers()
	if len(after) != len(before) {
		t.Fatal("metadata-only directory relearn", len(after), len(before))
	}
	for k, p := range before {
		if after[k] != p {
			t.Fatal("directory replaced after rename")
		}
	}
	t.Logf("native content directories%d all exact retained across metadata/rename", len(after))
	rd, e := s.FileTreeOpenReader(moved.Tree, moved.Gen)
	if e != nil {
		t.Fatal(e)
	}
	fr, e := rd.Open("sparse-control")
	if e != nil {
		t.Fatal(e)
	}
	if _, ok := relHeaderContent(fr, relHeaderKey{root: moved.commit, ino: fr.Info.Ino, fileSize: fr.Info.Size, size: fr.Info.Size}, &selType{}); ok {
		t.Fatal("sparse hole identity must fall back")
	}
	rd.Close()
	w, e = s.FileTreeOpen(moved.Tree, moved.Gen)
	if e != nil {
		t.Fatal(e)
	}
	h, e := w.OpenFile(profiles[0].File, os.O_WRONLY|os.O_TRUNC, 0644)
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_PAGE5451_DIR"), profiles[2].File))
	if e != nil {
		t.Fatal(e)
	}
	if n, e := h.WriteAt(b, 0); e != nil || n != len(b) {
		t.Fatal(n, e)
	}
	if e = h.Close(); e != nil {
		t.Fatal(e)
	}
	next, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	if next.commit == original.commit {
		t.Fatal("unchanged root")
	}
	check(next, profiles[0].File, profiles[2], true)
	check(original, profiles[0].File, profiles[0], true)
	t.Log("new root replacement and historical cache exact; sparse fallback")
}
