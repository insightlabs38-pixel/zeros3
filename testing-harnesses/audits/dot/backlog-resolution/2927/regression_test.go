package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestBacklogTileDBInventory2927(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var expected []struct {
		Array    string
		URIs     []string
		ToVacuum []string `json:"to_vacuum"`
		Physical []string
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2922/out/result.json")
	must(e)
	must(json.Unmarshal(b, &expected))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	base := "/workspace/scratch/59970b1bf780/zs-tiledb-lifecycle2920"
	var mixed struct {
		Entries []struct {
			Name  string
			Bytes int64
			SHA   string
		}
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/2924/out/result.json")
	must(e)
	must(json.Unmarshal(b, &mixed))
	var names []string
	var pred TileDBPredicateInfo
	for _, v := range mixed.Entries {
		n := filepath.Base(v.Name)
		if strings.HasSuffix(n, ".wrt") {
			names = append(names, strings.TrimSuffix(n, ".wrt"))
		} else {
			pred.Identity = n
			pred.Size = v.Bytes
			decoded, e := hex.DecodeString(v.SHA)
			must(e)
			copy(pred.SHA[:], decoded)
		}
	}
	expected = append(expected, struct {
		Array    string
		URIs     []string
		ToVacuum []string `json:"to_vacuum"`
		Physical []string
	}{"mixed", names, nil, append([]string(nil), names...)})
	for _, x := range expected {
		root, e := s.FileTreeCreate()
		must(e)
		w, e := s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		must(w.MkdirAll("/data/array", 0755))
		p := filepath.Join(base, x.Array)
		if x.Array == "mixed" {
			p = "/workspace/scratch/59970b1bf780/zs-tiledb-delete2924"
		}
		must(filepath.WalkDir(p, func(path string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			rel, e := filepath.Rel(p, path)
			if e != nil {
				return e
			}
			if rel == "." {
				return nil
			}
			n := "/data/array/" + filepath.ToSlash(rel)
			if d.IsDir() {
				return w.MkdirAll(n, 0755)
			}
			b, e := os.ReadFile(path)
			if e != nil {
				return e
			}
			f, e := w.OpenFile(n, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
			if e != nil {
				return e
			}
			if len(b) > 0 {
				_, e = f.WriteAt(b, 0)
				if e != nil {
					return e
				}
			}
			return f.Close()
		}))
		root, e = w.Commit()
		must(e)
		must(w.Close())
		r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		got, e := r.InspectTileDBFragments(context.Background(), "/data/array", 1<<20)
		must(e)
		if x.Array == "mixed" {
			if len(got.Predicates) != 1 || got.Predicates[0] != pred {
				t.Fatalf("predicate %+v want %+v", got.Predicates, pred)
			}
		} else if len(got.Predicates) != 0 {
			t.Fatal(got.Predicates)
		}
		if !got.CompleteCommitInventory || got.Generation != root.Gen || got.Root != root.Commitment() || got.Tree != root.Tree || got.Directory != "/data/array" {
			t.Fatal("inventory identity", got)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, e := r.InspectTileDBFragments(ctx, "/data/array", 1<<20); e == nil {
			t.Fatal("canceled read")
		}
		var active, vac, all []string
		for _, row := range got.Rows {
			all = append(all, row.Name)
			if row.VacuumEligible {
				vac = append(vac, row.Name)
			} else {
				active = append(active, row.Name)
			}
		}
		sort.Strings(x.URIs)
		sort.Strings(x.ToVacuum)
		sort.Strings(x.Physical)
		if strings.Join(active, ",") != strings.Join(x.URIs, ",") || strings.Join(vac, ",") != strings.Join(x.ToVacuum, ",") || !reflect.DeepEqual(all, x.Physical) || len(got.Opaque) != 0 || len(got.Uncommitted) != 0 {
			t.Fatalf("%s %+v expected %+v", x.Array, got, x)
		}
		if _, e = r.InspectTileDBFragments(context.Background(), "/data/array", 1); e == nil {
			t.Fatal("budget not enforced")
		}
		// A separate immutable successor carries an unfinished producer directory
		// and an unclassified metadata file, without changing the old report.
		stage, e := s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		const stageName = "__5000_5000_11111111111111111111111111111111_22"
		must(stage.MkdirAll("/data/array/__fragments/"+stageName, 0755))
		marker, e := stage.OpenFile("/data/array/__commits/"+stageName+".metadata", os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		must(marker.Close())
		next, e := stage.Commit()
		must(e)
		must(stage.Close())
		current, e := s.FileTreeOpenReader(root.Tree, next.Gen)
		must(e)
		now, e := current.InspectTileDBFragments(context.Background(), "/data/array", 1<<20)
		must(e)
		if now.CompleteCommitInventory || len(now.Opaque) != 1 || len(now.Uncommitted) != 1 || now.Uncommitted[0] != stageName || len(now.Rows) != len(got.Rows) {
			t.Fatal("unfinished snapshot", now)
		}
		old, e := r.InspectTileDBFragments(context.Background(), "/data/array", 1<<20)
		must(e)
		if !reflect.DeepEqual(old, got) {
			t.Fatal("old immutable inventory changed")
		}
		must(current.Close())
		must(r.Close())
		t.Logf("%s active=%d retained-vacuum-eligible=%d ignored=%d physical=%d", x.Array, len(active), len(vac), len(got.Ignored), len(all))
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
