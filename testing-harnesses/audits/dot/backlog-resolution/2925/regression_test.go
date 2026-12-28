package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

type tileInventoryRow2923 struct {
	Name           string
	Start, End     uint64
	VacuumEligible bool
}
type tileInventory2923 struct {
	Rows        []tileInventoryRow2923
	Uncommitted []string
	Ignored     []string
	Opaque      []string
}

var tileName2923 = regexp.MustCompile(`^__([0-9]+)_([0-9]+)_([0-9a-f]{32})_([0-9]+)$`)

func tileIdentity2923(name string) (uint64, uint64, error) {
	m := tileName2923.FindStringSubmatch(name)
	if m == nil {
		return 0, 0, fmt.Errorf("unsupported TileDB fragment identity %q", name)
	}
	a, e := strconv.ParseUint(m[1], 10, 64)
	if e != nil {
		return 0, 0, e
	}
	b, e := strconv.ParseUint(m[2], 10, 64)
	if e != nil || a > b {
		return 0, 0, fmt.Errorf("invalid TileDB timestamp range")
	}
	version, e := strconv.ParseUint(m[4], 10, 64)
	if e != nil || version < 12 {
		return 0, 0, fmt.Errorf("unsupported fragment version")
	}
	return a, b, nil
}

func tileCatalog2923(ctx context.Context, r *FileTreeReader, maxMarkerBytes int64) (tileInventory2923, error) {
	var out tileInventory2923
	commits, e := r.ReadDir("/__commits")
	if e != nil {
		return out, e
	}
	fragments, e := r.ReadDir("/__fragments")
	if e != nil {
		return out, e
	}
	present := map[string]bool{}
	direct := map[string]bool{}
	con := map[string]bool{}
	ign := map[string]bool{}
	vac := map[string]bool{}
	for _, f := range fragments {
		n := filepath.Base(f.Path)
		if !f.Type.IsDir() {
			out.Opaque = append(out.Opaque, "__fragments/"+n)
			continue
		}
		if _, _, e = tileIdentity2923(n); e != nil {
			out.Opaque = append(out.Opaque, "__fragments/"+n)
			continue
		}
		present[n] = true
	}
	for _, f := range commits {
		if e := ctx.Err(); e != nil {
			return out, e
		}
		n := filepath.Base(f.Path)
		ext := filepath.Ext(n)
		id := strings.TrimSuffix(n, ext)
		if f.Type.IsDir() {
			out.Opaque = append(out.Opaque, "__commits/"+n)
			continue
		}
		if _, _, e = tileIdentity2923(id); e != nil {
			out.Opaque = append(out.Opaque, "__commits/"+n)
			continue
		}
		if ext == ".wrt" {
			if f.Size != 0 {
				return out, fmt.Errorf("nonempty write marker")
			}
			direct[id] = true
			continue
		}
		if ext != ".con" && ext != ".ign" && ext != ".vac" {
			out.Opaque = append(out.Opaque, "__commits/"+n)
			continue
		}
		if f.Size < 0 || f.Size > maxMarkerBytes || f.Size > int64(int(^uint(0)>>1)) {
			return out, fmt.Errorf("marker budget exceeded")
		}
		maxMarkerBytes -= f.Size
		rd, e := r.Open("/__commits/"+n)
		if e != nil {
			return out, e
		}
		b := make([]byte, int(f.Size))
		count, e := rd.ReadAt(b, 0)
		if count != len(b) || e != nil && e != io.EOF {
			return out, fmt.Errorf("marker read: %v", e)
		}
		// All-or-nothing support for the actual producer's plain write-only lists.
		// Unknown/mixed binary commit payloads remain opaque, not partially parsed.
		if len(b) == 0 {
			continue
		}
		if b[len(b)-1] != '\n' {
			out.Opaque = append(out.Opaque, "__commits/"+n)
			continue
		}
		var names []string
		ok := true
		for _, line := range strings.Split(string(b[:len(b)-1]), "\n") {
			var s string
			if ext == ".vac" && strings.HasPrefix(line, "/__fragments/") {
				s = strings.TrimPrefix(line, "/__fragments/")
			} else if ext != ".vac" && strings.HasPrefix(line, "__commits/") && strings.HasSuffix(line, ".wrt") {
				s = strings.TrimSuffix(strings.TrimPrefix(line, "__commits/"), ".wrt")
			} else {
				ok = false
				break
			}
			if _, _, e := tileIdentity2923(s); e != nil {
				ok = false
				break
			}
			names = append(names, s)
		}
		if !ok {
			out.Opaque = append(out.Opaque, "__commits/"+n)
			continue
		}
		m := con
		if ext == ".ign" {
			m = ign
		}
		if ext == ".vac" {
			m = vac
		}
		for _, s := range names {
			m[s] = true
		}
	}
	for n := range con {
		if !ign[n] {
			direct[n] = true
		}
	}
	for n := range ign {
		out.Ignored = append(out.Ignored, n)
	}
	for n := range direct {
		if !present[n] {
			return out, fmt.Errorf("committed fragment %s missing", n)
		}
		a, b, e := tileIdentity2923(n)
		if e != nil {
			return out, e
		}
		out.Rows = append(out.Rows, tileInventoryRow2923{n, a, b, vac[n]})
	}
	for n := range present {
		if !direct[n] {
			out.Uncommitted = append(out.Uncommitted, n)
		}
	}
	sort.Slice(out.Rows, func(i, j int) bool { return out.Rows[i].Name < out.Rows[j].Name })
	sort.Strings(out.Uncommitted)
	sort.Strings(out.Ignored)
	sort.Strings(out.Opaque)
	return out, nil
}

func TestBacklogTileDBCatalog2923(t *testing.T) {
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
	for _, x := range expected {
		root, e := s.FileTreeCreate()
		must(e)
		w, e := s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		p := filepath.Join(base, x.Array)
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
			n := "/" + filepath.ToSlash(rel)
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
		got, e := tileCatalog2923(context.Background(), r, 1<<20)
		must(e)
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
		if _, e = tileCatalog2923(context.Background(), r, 1); e == nil {
			t.Fatal("budget not enforced")
		}
		must(r.Close())
		t.Logf("%s active=%d retained-vacuum-eligible=%d ignored=%d physical=%d", x.Array, len(active), len(vac), len(got.Ignored), len(all))
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
