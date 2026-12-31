//go:build df239lab

package main

// DF239 lab: two copies of one workspace that both went on, brought together. Data: three revisions of this repository
// (git archive; every file's time set to one instant, so that only contents differ), a tree of all files and the objects of docs/.
// go test -tags df239lab -run '^TestDF239Lab$' -v -timeout 1h .   DF239_LAB_DATA=dir with base/, ours/, theirs/ (code/lab.sh),
// DF239_LAB_OUT=file appends one JSON line.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

// df239Files reads a directory as path -> content.
func df239Files(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	mustOK(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		b, err := os.ReadFile(p)
		rel, _ := filepath.Rel(dir, p)
		out[rel] = string(b)
		return err
	}))
	return out
}

func TestDF239Lab(t *testing.T) {
	data := os.Getenv("DF239_LAB_DATA")
	if data == "" {
		t.Skip("DF239_LAB_DATA")
	}
	rev := map[string]map[string]string{}
	for _, k := range []string{"base", "ours", "theirs"} {
		rev[k] = df239Files(t, filepath.Join(data, k))
	}
	res := map[string]any{"files": len(rev["base"])}
	dir := t.TempDir()
	home, away := df163Open(t, dir+"/home"), df163Open(t, dir+"/away")
	mustOK(t, home.CreateBucket("app"))
	syncTo := func(s *Store, series, k string) {
		t.Helper()
		ms := df211Members(t, s, series)
		w := must2(s.FileTreeOpen(ms["src"].ID, 0))
		must2(w.SyncDir(filepath.Join(data, k), "", FileTreeSyncOptions{}))
		must2(w.Commit())
		mustOK(t, w.Close())
		m := ms["docs"]
		for p, v := range rev[k] {
			if was, ok := rev["base"][p]; strings.HasPrefix(p, "docs/") && (k == "base" || !ok || was != v) { // as a sync would: changed files only
				must2(s.PutObject(m.Bucket, m.listPrefix()+strings.TrimPrefix(p, "docs/"), []byte(v), "", nil))
			}
		}
		for p := range rev["base"] {
			if _, ok := rev[k][p]; !ok && strings.HasPrefix(p, "docs/") {
				mustOK(t, s.DeleteObject(m.Bucket, m.listPrefix()+strings.TrimPrefix(p, "docs/")))
			}
		}
	}
	w := must2(home.FileTreeCreate())
	app := df179Take(t, home, "", CaptureMember{Name: "src", Kind: "tree", ID: w.Tree}, CaptureMember{Name: "docs", Kind: "snapshot", Bucket: "app", Prefix: "docs"})
	syncTo(home, app.Series, "base")
	app = df179Take(t, home, app.Series)
	df211Send(t, home, away, app.Series, app.Generation)
	ws := df211Fork(t, home, app.Series)
	df179Take(t, home, ws.Series) // W@2, which both copies have
	first, st := df211Export(t, home, ws.Series, 2, 0, false)
	must2(df211Import(away, first))
	res["first_file_bytes"] = st.FileBytes

	syncTo(home, ws.Series, "ours")
	df179Take(t, home, ws.Series)
	syncTo(away, ws.Series, "theirs")
	df179Take(t, away, ws.Series)
	ours := df211State(t, home, ws.Series, 0)

	// The other copy's work as a file, against the capture that both have; and what fork-twice would send instead.
	t0 := time.Now()
	var bb bytes.Buffer // the same codec as below, not df211Export's choice by generation
	bst := must2(away.ExportChanges(ws.Series, 0, 2, false, archLZMA, 2, &bb, nil))
	back := filepath.Join(dir, "changes.tar")
	mustOK(t, os.WriteFile(back, bb.Bytes(), 0o600))
	res["changes_file_bytes"], res["export_s"] = bst.FileBytes, time.Since(t0).Seconds()
	var full bytes.Buffer
	fst := must2(away.ExportChanges(ws.Series, 0, 0, false, archLZMA, 2, &full, nil))
	res["against_application_bytes"] = fst.FileBytes

	_, perr := df211Import(home, back)
	res["plain_import"] = strings.SplitN(perr.Error(), ":", 2)[0]
	t0 = time.Now()
	got := must2(importBeside(rootTransferConfig{Dest: home.viewClient(), Workers: 2, WireMbit: 100}, back))
	res["beside_s"], res["beside_bytes_sent"] = time.Since(t0).Seconds(), got.Bytes
	t0 = time.Now()
	plan := must2(df211Apply(home, ws.Series, got.Beside.Series))
	res["plan_s"] = time.Since(t0).Seconds()

	// The oracle reads only the three directories: a path is a conflict if both changed it differently.
	var conflicts []string
	want := map[string]string{}
	paths := map[string]bool{}
	for _, k := range []string{"base", "ours", "theirs"} {
		for p := range rev[k] {
			paths[p] = true
		}
	}
	for p := range paths {
		b, bo := rev["base"][p]
		o, oo := rev["ours"][p]
		h, ho := rev["theirs"][p]
		switch {
		case o == h && oo == ho, h == b && ho == bo:
			if oo {
				want[p] = o
			}
		case o == b && oo == bo:
			if ho {
				want[p] = h
			}
		default:
			conflicts = append(conflicts, p)
			if oo {
				want[p] = o
			}
		}
	}
	sort.Strings(conflicts)
	var listed []string
	for _, m := range plan.Members {
		for _, c := range m.Conflicts {
			t.Logf("member %s: conflict %+v", m.Name, c)
			if m.Name == "docs" {
				listed = append(listed, "docs/"+c.Path)
			} else {
				listed = append(listed, c.Path)
			}
		}
	}
	sort.Strings(listed)
	// docs/ is both a tree's directory and a member of objects: each conflict there is listed twice
	listed = slices.Compact(listed)
	res["conflicts_oracle"], res["conflicts_listed"] = len(conflicts), len(listed)
	if !slices.Equal(listed, conflicts) {
		t.Errorf("conflicts: listed %v, the oracle %v", listed, conflicts)
	}
	t0 = time.Now()
	done := must2(df211Apply(home, ws.Series, got.Beside.Series, "src", "ours", "docs", "ours"))
	res["apply_s"], res["apply_written"] = time.Since(t0).Seconds(), done.Written
	if done.Capture == nil {
		t.Fatalf("%+v", done)
	}

	// Read back as files by the engine's restore, compared with the oracle by plain reads.
	out := filepath.Join(dir, "out")
	t0 = time.Now()
	must2(home.CaptureRestore(ws.Series, 0, out, nil, false))
	res["restore_s"] = time.Since(t0).Seconds()
	gotFiles := df239Files(t, filepath.Join(out, "src"))
	same := len(gotFiles) == len(want)
	for p, v := range want {
		same = same && gotFiles[p] == v
	}
	res["result_equals_oracle"] = same
	if !same {
		t.Errorf("result: %d files, the oracle %d", len(gotFiles), len(want))
	}
	_ = ours

	// The ordinary way with directories: the base and both copies restored as files, to be compared by paths by a program.
	mustOK(t, os.MkdirAll(filepath.Join(dir, "dirs"), 0o755))
	t0 = time.Now()
	for i, x := range []struct {
		series string
		gen    uint64
	}{{ws.Series, 2}, {ws.Series, 3}, {got.Beside.Series, 0}} {
		must2(home.CaptureRestore(x.series, x.gen, filepath.Join(dir, "dirs", fmt.Sprint(i)), nil, false))
	}
	res["directories_restore_s"] = time.Since(t0).Seconds()
	enc, _ := json.Marshal(res)
	t.Log(string(enc))
	if f := os.Getenv("DF239_LAB_OUT"); f != "" {
		o := must2(os.OpenFile(f, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644))
		o.Write(append(enc, '\n'))
		o.Close()
	}
	_ = context.Background
}
