package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"testing"
)

// df215Live are the data files of a table's snapshot (0: the current one), by SHA-256.
func df215Live(t *testing.T, s *Store, uri string, tag string) map[string]string {
	t.Helper()
	at := bergAt{cfg: s.viewClient()}
	x := must2(bergWalk(at, must2(bergFind(at.cfg, uri)), true))
	snap := x.md.current()
	if tag != "" {
		snap = x.md.snapshot(x.md.Refs[tag].Snapshot)
	}
	mustOK(t, x.keep(at, snap.ID))
	out := map[string]string{}
	for _, p := range x.names(roleData) {
		out[x.files[p].SHA256] = p
	}
	return out
}

// One collection of files that two programs wrote, through all of the group: versions of a plain directory become a table (DF214), the table goes to another server
// in two files under another name (DF215), is a native table there that changes (DF212), goes home as an ordinary one, and is read by a selection that must
// have every row group where DuckDB found a row in the first place (DF213).
func TestDF215GroupTables(t *testing.T) {
	files, expect := df213Fixtures(t)
	sum := func(p string) string { h := sha256.Sum256(files[p]); return hex.EncodeToString(h[:]) }
	const a, b, c, d = "part=old/a-nostats.parquet", "part=old/b-delta.parquet", "part=old/c-split.parquet", "part=new/d-duckdb.parquet"
	home, away := df163Open(t, t.TempDir()), df163Open(t, t.TempDir())
	for _, n := range []string{"lake", "tables"} {
		mustOK(t, home.CreateBucket(n))
	}
	mustOK(t, away.CreateBucket("eu"))
	same := func(what string, have map[string]string, want ...string) {
		t.Helper()
		if len(have) != len(want) {
			t.Fatalf("%s: %d files, want %d", what, len(have), len(want))
		}
		for _, p := range want {
			if have[sum(p)] == "" {
				t.Fatalf("%s lacks %s", what, p)
			}
		}
	}

	// Versions of a directory: files come, a column comes (zone, in d), a file goes.
	series, was := "", map[string][]byte{}
	version := func(names ...string) {
		now := map[string][]byte{}
		for _, n := range names {
			now[n] = files[n]
		}
		df214Set(t, home, "lake", "trips/", was, now)
		series, was = df214Take(t, home, series, "lake", "trips/").Series, now
	}
	ctx := context.Background()
	publish := func() *DatasetPublished {
		return must2(home.DatasetPublish(ctx, DatasetPublish{Version: 1, Series: series, To: "s3://tables/trips"}))
	}
	dir := t.TempDir()
	version(a, b)
	first := publish()
	df215Healthy(t, home, first.Metadata)
	must2(bergExport(home.viewClient(), first.Metadata, dir+"/1.tar", "", "gzip"))
	version(a, b, c)
	version(a, c, d)
	second := publish()
	x := must2(bergExport(home.viewClient(), second.Metadata, dir+"/2.tar", dir+"/1.tar", "gzip"))
	if x.Base == "" || x.Content > int64(len(files[c])+len(files[d])+100_000) {
		t.Fatalf("%+v", x)
	}

	// To the other server and another name.
	var r *IcebergResult
	for _, f := range []string{"/1.tar", "/2.tar"} {
		r = must2(bergImport(rootTransferConfig{Dest: away.viewClient(), Workers: 2}, dir+f, "s3://eu/moved/trips"))
	}
	df215Healthy(t, away, r.Metadata)
	same("capture 1", df215Live(t, away, r.Metadata, "capture-1"), a, b)
	same("capture 2", df215Live(t, away, r.Metadata, "capture-2"), a, b, c)
	same("now", df215Live(t, away, r.Metadata, ""), a, c, d)

	// A native table out of it, which needs nothing of where it came from.
	made := must2(away.TableChange(ctx, TableChange{Create: true, Import: &TableImport{Metadata: r.Metadata}}))
	for _, f := range must2(bergListed(away.viewClient(), "eu", "")) {
		mustOK(t, away.DeleteObject("eu", strings.TrimPrefix(f.Path, "s3://eu/")))
	}
	must2(away.PutObject("eu", "in/b.parquet", files[b], "", nil))
	next := must2(away.TableChange(ctx, TableChange{Table: made.Table, Evolve: []TableEvolve{{Op: "rename", Path: "trip_distance", To: "miles"}}}))
	next = must2(away.TableChange(ctx, TableChange{Table: made.Table, Remove: []string{strings.TrimPrefix(df215Live(t, away, next.Metadata, "")[sum(c)], "s3://"+treeBucketPrefix+made.Table+"/")}}))
	if k := must2(away.TableCheck(made.Table, 0, true)); len(k.Problems) > 0 {
		t.Fatalf("%+v", k)
	}
	mustOK(t, df205Maintain(away))
	df215Healthy(t, away, next.Metadata)
	same("the native table", df215Live(t, away, next.Metadata, ""), a, d)
	same("its first state", df215Live(t, away, next.Metadata, "capture-1"), a, b)

	// A selection of the table itself has the files of its current snapshot, though the tree has those of all. A renamed column is found by its field (DF218).
	pick := func(q TableSelect) (*ViewResult, error) {
		return away.ViewOpen(ViewRequest{Version: 1, View: newUUIDv7(), Members: []ViewMember{{Name: "t", Kind: "tree", ID: made.Table}}, Select: map[string]TableSelect{"t": q}}, nil)
	}
	v := must2(pick(TableSelect{Columns: []string{"VendorID", "PULocationID"}, Where: "PULocationID > 0"}))
	shown := df213Plan(t, away.viewClient(), v.View, "t")
	if len(shown) != 2 {
		t.Fatalf("%d files of a table with 2", len(shown))
	}
	for sha, at := range df215Live(t, away, next.Metadata, "") {
		if f, ok := shown[strings.TrimPrefix(at, "s3://"+treeBucketPrefix+made.Table+"/")]; !ok || f.RowsKept == 0 {
			t.Fatalf("%s is not shown: %+v", sha, f)
		}
	}
	mustOK(t, away.ViewEnd(v.View, nil))
	for _, q := range []TableSelect{{Where: "miles > 3"}, {Columns: []string{"miles"}}, {Where: "PULocationID = 74"}} {
		v, err := pick(q)
		mustOK(t, err)
		mustOK(t, away.ViewEnd(v.View, nil))
	}
	if _, err := pick(TableSelect{Columns: []string{"PULocationID"}, Where: "trip_distance > 3"}); err == nil || !strings.Contains(err.Error(), `has the column "trip_distance"`) {
		t.Fatalf("an old name: %v", err)
	}

	// As an ordinary table beside it, and home as a file.
	clone := must2(bergClone(away.viewClient(), next.Metadata, "s3://eu/out", ""))
	must2(bergExport(away.viewClient(), next.Metadata, dir+"/3.tar", "", "gzip"))
	mustOK(t, away.FileTreeDelete(made.Table))
	mustOK(t, df205Maintain(away))
	df215Healthy(t, away, clone.Metadata)
	back := must2(bergImport(rootTransferConfig{Dest: home.viewClient(), Workers: 2}, dir+"/3.tar", "s3://tables/back"))
	df215Healthy(t, home, back.Metadata)
	live := df215Live(t, home, back.Metadata, "")
	same("home again", live, a, d)
	df215Healthy(t, home, second.Metadata) // the first one is as it was

	// One state of it, and row groups by conditions on it.
	one := must2(bergClone(home.viewClient(), back.Metadata, "s3://tables/one", "main"))
	at := df215Live(t, home, one.Metadata, "")
	kept, with, of, asked := 0, 0, 0, 0
	for _, q := range expect.Conditions {
		if strings.Contains(q.Where, "part") && !strings.Contains(q.Where, "part_") {
			continue
		}
		v, err := home.ViewOpen(ViewRequest{Version: 1, View: newUUIDv7(), Members: []ViewMember{{Name: "t", Kind: "snapshot", Bucket: "tables", Prefix: "one/data"}}, Select: map[string]TableSelect{"t": {Where: q.Where}}}, nil)
		if err != nil && strings.Contains(err.Error(), "has the column") { // it is one of the other fixtures
			continue
		}
		mustOK(t, err)
		plan := df213Plan(t, home.viewClient(), v.View, "t")
		asked++
		for _, p := range []string{a, d} {
			f, ok := plan[strings.TrimPrefix(at[sum(p)], "s3://tables/one/data/")]
			if !ok {
				t.Fatalf("%s: %s is not in the plan", q.Where, p)
			}
			of, kept, with = of+f.Of, kept+len(f.Groups), with+len(q.Groups[p])
			for _, g := range q.Groups[p] {
				if f.State != "unread" && !slices.Contains(f.Groups, g) {
					t.Fatalf("%s: row group %d of %s has a row and is left out: %+v", q.Where, g, p, f)
				}
			}
		}
		mustOK(t, home.ViewEnd(v.View, nil))
	}
	if asked < 30 || kept > with+with/20 || kept == of {
		t.Fatalf("%d conditions, %d of %d row groups for %d with a row", asked, kept, of, with)
	}
	t.Logf("%d conditions kept %d of %d row groups, %d with a row", asked, kept, of, with)
}
