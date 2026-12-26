package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

// TestDF207GroupLifecycle: an application of objects, a tree and a volume goes through a release by all parts of DF204-DF207, over a server:
// its state is captured and read through a view; the next one is prepared in a stage and decided at once; it goes back, is refused where a
// budget or a client in use stands against it, and goes forward again. Whoever reads finds one state. Copies that need the server no more are exact.
func TestDF207GroupLifecycle(t *testing.T) {
	dir := t.TempDir()
	s := df163Open(t, dir)
	a := newDF207App(t, s)
	cfg := df145Serve(t, s)
	call := func(method string, q url.Values, req, out any) {
		t.Helper()
		mustOK(t, captureCall(cfg, method, q, req, out))
	}
	stage := func(q StageRequest) *StageReport {
		t.Helper()
		return must2(stageCall(cfg, q))
	}
	open := func(q ViewRequest) *ViewResult {
		t.Helper()
		q.Version, q.View, q.TTL = viewVersion, newUUIDv7(), 600
		r := &ViewResult{}
		mustOK(t, viewCall(cfg, http.MethodPost, nil, q, r))
		return r
	}
	var live []ViewMember
	for _, m := range a.members() {
		live = append(live, ViewMember{Name: m.Name, Kind: m.Kind, Bucket: m.Bucket, Prefix: m.Prefix, ID: m.ID})
	}
	shows := func(v *ViewResult, n int) { // one request over all parts
		t.Helper()
		var got []string
		mustOK(t, viewReads(cfg, v.View, []ViewRead{{Path: "docs/n", Length: 3}, {Path: "conf/n", Length: 3}, {Path: "disk.img", Offset: 5000, Length: 3}},
			func(_ int, _ ViewReadResult, b []byte) error { got = append(got, string(b)); return nil }))
		if want := fmt.Sprintf("%03d", n); len(got) != 3 || got[0] != want || got[1] != want || got[2] != want {
			t.Fatalf("the view shows %q, want %s", got, want)
		}
	}
	old := open(ViewRequest{Capture: a.series})
	shows(old, 1)

	// The next state, prepared beside the live one.
	id := newStageID()
	stage(StageRequest{Op: "create", Stage: id, Scopes: []string{"s3://shop/docs"}})
	st := StageRoot{Kind: "tree", Target: a.tree}
	r := stage(StageRequest{Op: "root", Stage: id, Root: &st})
	fork := r.Roots[0].Staged
	st = StageRoot{Kind: "volume", Target: a.vol}
	disk := stage(StageRequest{Op: "root", Stage: id, Root: &st}).Roots[1].Staged
	w := must2(s.FileTreeOpen(fork, 0))
	df150Put(t, w, "n", []byte("002"))
	df150Put(t, w, "only-2", nil)
	mustOK(t, w.Remove("only-1"))
	df150Commit(t, w)
	mustOK(t, w.Close())
	vw := must2(s.VolumeOpenWriter(disk, 0))
	must2(vw.WriteAt([]byte("002"), 5000))
	must2(vw.Commit())
	mustOK(t, vw.Close())
	for k, v := range map[string]string{"n": "002", "only-2": "x", "big": strings.Repeat("002", 100_000)} {
		_, err := s.PutObject(stagePrefix+id, "shop/docs/"+k, []byte(v), "", nil)
		mustOK(t, err)
	}
	stage(StageRequest{Op: "edit", Stage: id, Delete: []string{"s3://shop/docs/only-1"}})
	checked := stage(StageRequest{Op: "check", Stage: id})
	if !checked.Ready {
		t.Fatalf("%+v", checked)
	}
	a.is(1)
	var installed *ViewResult
	withTestHook(t, func(p string) { // decided, in place, its directories not synced: readers have it already
		if p == hookRootTxnInstalled && installed == nil {
			installed = open(ViewRequest{Members: live})
		}
	})
	done := stage(StageRequest{Op: "commit", Stage: id, Prepared: checked.Prepared})
	testHook = nil
	a.is(2)
	if len(done.Commit.Roots) != 2 || done.Commit.Written != 3 || installed == nil {
		t.Fatalf("%+v, a view: %v", done.Commit, installed != nil)
	}
	shows(installed, 2)
	shows(old, 1)
	if ids := must2(s.FileTrees()); len(ids) != 2 { // the application's and the series
		t.Fatalf("trees: %v", ids)
	}
	c2 := &CaptureResult{}
	call(http.MethodPost, url.Values{}, CaptureRequest{Version: 1, Series: a.series, Operation: newUUIDv7()}, c2)
	if v := open(ViewRequest{Capture: a.series}); v.Cut != installed.Cut && len(v.Members) != 3 {
		t.Fatalf("%+v", v)
	}

	// A budget that the older state does not fit refuses all of it, the tree and the volume too.
	back := func(v CaptureRevert) (*CaptureReverted, error) {
		out := &CaptureReverted{}
		return out, captureCall(cfg, http.MethodPost, url.Values{}, CaptureRequest{Version: 1, Series: a.series, Operation: newUUIDv7(), Revert: &v}, out)
	}
	mustOK(t, s.DeleteObject("shop", "docs/big"))
	budget := func(n BudgetSize) {
		t.Helper()
		mustOK(t, s.attachBudgets(BudgetPolicy{Version: 1, Scopes: []BudgetScope{{Name: "shop", Members: []string{"shop"}, MaxBytes: &n}}}))
	}
	budget(100_000)
	trees, vols := must2(s.FileTreeGenerations(a.tree)), must2(s.VolumeGenerations(a.vol))
	if _, err := back(CaptureRevert{Generation: 1}); err == nil || !strings.Contains(err.Error(), "QuotaExceeded") {
		t.Fatalf("over the budget: %v", err)
	}
	if len(must2(s.FileTreeGenerations(a.tree))) != len(trees) || len(must2(s.VolumeGenerations(a.vol))) != len(vols) {
		t.Fatal("a refused transaction published a generation")
	}
	budget(1_000_000)
	went, err := back(CaptureRevert{Generation: 1})
	mustOK(t, err)
	a.is(1)
	shows(open(ViewRequest{Members: live}), 1)
	d := &CaptureDiff{}
	_, before, _ := captureArg(went.Before) // the state with a missing object, which nobody had captured
	call(http.MethodGet, url.Values{"series": {a.series}, "generation": {fmt.Sprint(before)}, "with": {"now"}, "limit": {"9"}}, nil, d)
	if d.Equal || d.Members[0].Added != 2 || d.Members[0].Removed != 1 || d.Members[0].Changed != 1 {
		t.Fatalf("%+v", d.Members[0])
	}

	// Kept under a name of its own, what was given up can be gone to when all else is pruned and collected.
	kept := &CaptureResult{}
	call(http.MethodPost, url.Values{}, CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "release-2", Of: fmt.Sprint(a.series, "@", c2.Generation)}, kept)
	mustOK(t, s.ViewEnd(old.View, nil))
	call(http.MethodPost, url.Values{"series": {a.series}, "prune": {"1"}}, nil, &CapturePruned{})
	for range 2 {
		must2(s.FileTreeRetain(a.tree, 1))
		must2(s.VolumeRetain(a.vol, 1))
		must2(s.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20}))
	}
	shows(installed, 2)
	a.is(1)

	// Another server gets both, and archives of them need none. The first store goes.
	other := df163Open(t, t.TempDir())
	far := df145Serve(t, other)
	for _, x := range []string{kept.Series, a.series} {
		must2(sendCapture(rootTransferConfig{Source: cfg, Dest: far, ID: x, Workers: 2}))
	}
	file := t.TempDir() + "/both.tar"
	var roots []archiveRoot
	for _, x := range []string{kept.Series, a.series} {
		c := must2(other.CaptureAt(x, 0, true))
		for i := range c.Members {
			roots = append(roots, c.Members[i].root())
		}
		roots = append(roots, archiveRoot{Kind: "tree", ID: x, Generation: c.Generation})
	}
	mustOK(t, s.Close())
	mustOK(t, os.RemoveAll(dir))
	q := url.Values{"compression": {"gzip"}}
	for _, r := range roots {
		q.Add(r.Kind, r.ID+map[bool]string{true: fmt.Sprintf("@%d", r.Generation)}[r.Generation > 0])
	}
	must2(fetchArchive(far, q, file))
	from := must2(openBundles([]string{file}, false))
	defer closeBundles(from)
	for x, n := range map[string]string{kept.Series: "002", a.series: "001"} {
		out := t.TempDir() + "/out"
		must2(from.CaptureRestore(x, 0, out, nil, false))
		img := must2(os.ReadFile(out + "/disk.img"))
		if got := string(must2(os.ReadFile(out+"/docs/n"))) + string(must2(os.ReadFile(out+"/conf/n"))) + string(img[5000:5003]); got != n+n+n {
			t.Fatalf("restored: %s, want %s", got, n)
		}
	}
	// The copy goes on by itself.
	a.s = other
	if _, err := other.CaptureRevert(context.Background(), CaptureRequest{Version: 1, Series: a.series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: 1}}, 0); err == nil {
		t.Fatal("a pruned capture was gone back to")
	} else if !errors.Is(err, errNoSuchFileTree) {
		t.Fatal(err)
	}
	if rep := must2(other.Verify(true)); !rep.OK() {
		t.Fatal(rep)
	}
}
