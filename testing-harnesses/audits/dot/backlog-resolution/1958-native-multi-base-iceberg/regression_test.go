package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeMultiBaseIceberg1958(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(filepath.Join(dir, "source"))
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("data"))
	cfg := s.viewClient()
	files, e := filepath.Glob("/tmp/zs-resume/studies/1933/data/*.parquet")
	ok(e)
	if len(files) != 6 {
		t.Fatal("actual producer roster")
	}
	id := newUUIDv7()
	uri := tableLocation(id)
	exports := map[int]string{}
	receipts := map[int]*IcebergExported{}
	for i, p := range files {
		b, e := os.ReadFile(p)
		ok(e)
		k := filepath.Base(p)
		_, e = s.PutObject("data", k, b, "application/vnd.apache.parquet", nil)
		ok(e)
		changed, e := s.TableChange(t.Context(), TableChange{Table: id, Create: i == 0, MergeSchema: true, Add: []TableAdd{{From: ComposeSource{Bucket: "data", Key: k}}}})
		ok(e)
		if changed.Status != "committed" {
			t.Fatal("native table commit")
		}
		if i < 1 || i > 3 {
			continue
		}
		out := filepath.Join(dir, fmt.Sprintf("base-%d.zs", i+1))
		r, e := bergExport(cfg, uri, out, "", "off")
		ok(e)
		exports[i+1], receipts[i+1] = out, r
		if r.Base != "" || len(r.Bases) != 0 {
			t.Fatal("full v1 export")
		}
	}
	target, e := bergFind(cfg, uri)
	ok(e)
	state, e := bergWalk(bergAt{cfg: cfg}, target, true)
	ok(e)
	a, b := exports[3], exports[4]
	universal := filepath.Join(dir, "multi.zs")
	m, e := bergExportBases(cfg, uri, universal, []string{b, a}, "off")
	ok(e)
	if m.State != state.digest() || m.Base != "" || len(m.Bases) != 2 || !slices.IsSorted(m.Bases) {
		t.Fatal("multi receipt", m)
	}
	single := filepath.Join(dir, "single.zs")
	one, e := bergExport(cfg, uri, single, a, "off")
	ok(e)
	full := filepath.Join(dir, "full.zs")
	f, e := bergExport(cfg, uri, full, "", "off")
	ok(e)
	if one.Base != receipts[3].State || len(one.Bases) != 0 || m.Content < one.Content || m.Content >= f.Content {
		t.Fatal("union/intersection prices", m, one, f)
	}
	read := func(p string) *IcebergExport {
		x, v, done, e := readBergExport(p)
		ok(e)
		if v != nil {
			ok(v.Close())
		}
		ok(done())
		return x
	}
	x := read(universal)
	xa, xb := read(a), read(b)
	if x.Version != 2 || len(x.Bases) != 2 || !slices.Contains(x.Bases, xa.State) || !slices.Contains(x.Bases, xb.State) {
		t.Fatal("version2 index")
	}
	ma, mb := map[string]IcebergFile{}, map[string]IcebergFile{}
	for _, v := range xa.Files {
		ma[v.Path] = v
	}
	for _, v := range xb.Files {
		mb[v.Path] = v
	}
	omitted := 0
	for _, v := range x.Files {
		av, ao := ma[v.Path]
		bv, bo := mb[v.Path]
		want := ao && bo && av.Size == v.Size && bv.Size == v.Size && av.SHA256 == v.SHA256 && bv.SHA256 == v.SHA256 && v.Role != roleHint && v.Path != x.Metadata
		if v.Base != want {
			t.Fatal("wrong common-content omission", v.Path)
		}
		if v.Base {
			omitted++
		}
	}
	if omitted == 0 {
		t.Fatal("no common omitted content")
	}
	for _, v := range []struct {
		name        string
		base, patch string
		want        bool
	}{{"receiver-a", a, universal, true}, {"receiver-b", b, universal, true}, {"receiver-v1", a, single, true}, {"receiver-wrong", exports[2], universal, false}, {"receiver-empty", "", universal, false}} {
		t.Run(v.name, func(t *testing.T) {
			dst, e := OpenStore(filepath.Join(dir, v.name))
			ok(e)
			defer dst.Close()
			ok(dst.CreateBucket("dest"))
			to := "s3://dest/table"
			dc := dst.viewClient()
			tr := rootTransferConfig{Dest: dc, Workers: 2}
			if v.base != "" {
				r, e := bergImport(tr, v.base, to)
				ok(e)
				if r.State != read(v.base).State {
					t.Fatal("base import state")
				}
			}
			r, e := bergImport(tr, v.patch, to)
			if !v.want {
				if !errors.Is(e, errBergBase) {
					t.Fatal("wrong/empty state not rejected", r, e)
				}
				return
			}
			ok(e)
			if r.State != x.State || r.UUID != x.UUID || r.Snapshots != len(x.Snapshots) {
				t.Fatal("target import state", r)
			}
			chk, e := bergVerify(dc, to, true)
			ok(e)
			if len(chk.Problems) > 0 || chk.Snapshots != len(x.Snapshots) {
				t.Fatal("deep receiver", chk)
			}
			repeated, e := bergImport(tr, v.patch, to)
			ok(e)
			if !repeated.Present {
				t.Fatal("idempotent replay")
			}
			t.Logf("receiver=%s exact_state=%s snapshots=%d bytes_sent=%d deep=true", v.name, r.State, r.Snapshots, r.Sent)
		})
	}
	// Bad v2 manifests and repeated base are refused before publication.
	bad := *x
	bad.Bases = []string{x.Bases[0], x.Bases[0]}
	body, e := json.Marshal(bad)
	ok(e)
	p := filepath.Join(dir, "bad.json")
	ok(os.WriteFile(p, body, 0600))
	if _, _, done, e := readBergExport(p); e == nil {
		done()
		t.Fatal("invalid duplicate v2 base accepted")
	}
	if _, e = bergExportBases(cfg, uri, filepath.Join(dir, "duplicate.zs"), []string{a, a}, "off"); !errors.Is(e, errBergBase) {
		t.Fatal("duplicate base arguments", e)
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual full=%d universal=%d single=%d common omitted=%d archive_bytes=%d/%d/%d", f.Content, m.Content, one.Content, omitted, f.Size, m.Size, one.Size)
}
