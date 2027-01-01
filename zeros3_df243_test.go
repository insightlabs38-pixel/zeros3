package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// df243Scan is every record of a generation, key and value.
func df243Scan(t *testing.T, s *Store, id string, gen uint64) map[string]string {
	t.Helper()
	rd := must2(s.RecordsOpen(id, gen))
	defer rd.Close()
	out := map[string]string{}
	must2(rd.Scan(RecordsScan{Values: true, Limit: recScanMax}, func(r Record) error { out[r.Key] = string(r.Value); return nil }))
	return out
}

// df243Spectrum is one instrument file: a header and lines of numbers, like the CSV exports of a spectrometer.
func df243Spectrum(rng *rand.Rand, sample string, lines int) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "# sample %s\n# wavelength_nm,intensity\n", sample)
	for i := range lines {
		fmt.Fprintf(&b, "%.1f,%d\n", 380+float64(i)*0.5, 1000+rng.IntN(9000))
	}
	return b.Bytes()
}

// TestDF243ArchiveRecords: generations of record collections are archive roots. All of them, with values inline and in chunks,
// keys that are not UTF-8 and deletions, in one archive and in one that builds on it; written again from the archive the bytes
// are the same; an import gives every root its commitment back, and Python reads the records without this program.
func TestDF243ArchiveRecords(t *testing.T) {
	s := df163Open(t, t.TempDir())
	rng := rand.New(rand.NewPCG(243, 1))
	big := make([]byte, 200<<10)
	for i := range big {
		big[i] = byte(rng.IntN(16)) // compressible, many chunks
	}
	c := must2(s.RecordsCreate("catalog"))
	ops := []RecordOp{{Op: "put", Key: "small", Value: []byte("v1")}, {Op: "put", Key: "big", Value: big}, {Op: "put", Key: "n\xffkey", Value: []byte("not UTF-8")},
		{Op: "put", Key: "empty", Value: nil}}
	must2(s.RecordsCommit(c.ID, &RecordBatch{Ops: ops}))
	tree := must2(s.FileTreeCreate())
	dir := t.TempDir()
	one, all := filepath.Join(dir, "one.zsa"), filepath.Join(dir, "all.zsa")
	write := func(name string, bases []string, roots []archiveRoot) ArchiveStats {
		t.Helper()
		f := must2(os.Create(name))
		defer f.Close()
		var b *Store
		if len(bases) > 0 {
			b = must2(openBundles(bases, false))
			defer closeBundles(b)
		}
		return must2(writeArchive(s, b, roots, f, archiveOptions{codec: archLZMA}))
	}
	first := write(one, nil, must2(s.archiveSelect(true, nil, nil)))
	if !slices.ContainsFunc(first.Roots, func(r archiveRoot) bool {
		return r.Kind == "records" && r.ID == c.ID && r.Generation == 2 && r.Keys == 4
	}) ||
		!slices.ContainsFunc(first.Roots, func(r archiveRoot) bool { return r.Kind == "tree" && r.ID == tree.Tree }) {
		t.Fatalf("-all: %+v", first.Roots)
	}
	must2(s.RecordsCommit(c.ID, &RecordBatch{Ops: []RecordOp{{Op: "delete", Key: "small"}, {Op: "put", Key: "later", Value: big[:5000]}}}))
	inc := filepath.Join(dir, "inc.zsa")
	st := write(inc, []string{one}, []archiveRoot{{Kind: "records", ID: c.ID, Generation: 3}})
	if st.Roots[0].Base != "2" || st.ContentBytes > 6000 {
		t.Fatalf("the generation after the base: %+v", st)
	}
	write(all, nil, must2(s.archiveSelect(true, nil, nil)))
	// From a running server, with what its lender gives (DF240): the same bytes.
	srv := df145Serve(t, s)
	online := must2(df239Call(srv, http.MethodGet, zeros3ExportPath, url.Values{"all": {"1"}, "format": {"archive"}}, nil, nil))
	if !bytes.Equal(online, must2(os.ReadFile(all))) {
		t.Fatal("the server's archive of all differs from the store's")
	}
	if _, err := verifyArchives([]string{inc, one}); err != nil {
		t.Fatal(err)
	}
	if _, err := verifyArchives([]string{all}); err != nil {
		t.Fatal(err)
	}
	from := must2(openBundles([]string{all}, false))
	again := filepath.Join(dir, "again.zsa")
	f := must2(os.Create(again))
	must2(writeArchive(from, nil, must2(from.archiveSelect(true, nil, nil)), f, archiveOptions{codec: archLZMA}))
	mustOK(t, f.Close())
	closeBundles(from)
	if a, b := must2(os.ReadFile(all)), must2(os.ReadFile(again)); !bytes.Equal(a, b) {
		t.Fatal("written again from the archive, the archive differs")
	}
	a := must2(openArchive(must2(os.Open(all)), int64(len(must2(os.ReadFile(all)))), all))
	if !slices.Contains(a.hdr.Features, archiveRecords) {
		t.Fatalf("features %q: an older reader would not refuse the archive", a.hdr.Features)
	}

	// Imported: the same roots, the same records; the base and its changes as well. Again: present.
	for _, files := range [][]string{{all}, {inc, one}} {
		d := t.TempDir()
		res := must2(importArchiveFiles(d, files, nil))
		x := df163Open(t, d)
		for g := uint64(1); g <= 3; g++ {
			if g < 3 && len(files) == 2 && g == 1 {
				continue // the base archive holds the head of then, generation 2, and the generation of the tree
			}
			want, got := must2(s.RecordsRootAt(c.ID, g)), must2(x.RecordsRootAt(c.ID, g))
			if want.commit != got.commit || !maps2Equal(df243Scan(t, s, c.ID, g), df243Scan(t, x, c.ID, g)) {
				t.Fatalf("%v: generation %d differs", files, g)
			}
		}
		if len(res.Imported) == 0 {
			t.Fatalf("%v: nothing imported", files)
		}
		x.Close()
		if again := must2(importArchiveFiles(d, files, nil)); len(again.Imported) != 0 || len(again.Present) != len(res.Imported) {
			t.Fatalf("again: %+v", again)
		}
	}
	// Cut after its first root: the rerun adds the rest, and the store has exactly the archive's generations.
	cut := t.TempDir()
	func() {
		n := 0
		withTestHook(t, func(point string) {
			if point == hookArchiveRoot {
				if n++; n == 1 {
					panic("cut")
				}
			}
		})
		defer func() { recover() }()
		importArchiveFiles(cut, []string{all}, nil)
	}()
	withTestHook(t, nil)
	if res := must2(importArchiveFiles(cut, []string{all}, nil)); len(res.Present) != 1 || len(res.Imported) == 0 {
		t.Fatalf("the rerun: %+v", res)
	}
	y := df163Open(t, cut)
	if g := must2(y.RecordsGenerations(c.ID)); len(g) != 3 || must2(y.RecordsRootAt(c.ID, 3)).commit != must2(s.RecordsRootAt(c.ID, 3)).commit {
		t.Fatalf("after the rerun: %v", g)
	}
	y.Close()

	// A store with another generation under the same number refuses.
	x := df163Open(t, t.TempDir())
	must2(x.recordsCreateAs(c.ID, "another"))
	must2(x.RecordsCommit(c.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "other", Value: []byte("x")}}}))
	if _, err := x.importArchives(must2(openBundles([]string{all}, false)), nil); err == nil || !strings.Contains(err.Error(), "different generation") {
		t.Fatalf("an import over other generations: %v", err)
	}

	// Python's standard library alone: verify, and the records of the newest generation, the base before the changes.
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Log("no python3: the independent reader is not run")
		return
	}
	tool := filepath.Join(dir, "zs3archive.py")
	mustOK(t, os.WriteFile(tool, []byte(archiveReader), 0o644))
	for _, args := range [][]string{{"verify", all}, {"verify", inc, one}} {
		if out, err := exec.Command(py, append([]string{tool}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %v %s", args, err, out)
		}
	}
	jl := filepath.Join(dir, "py.jsonl")
	if out, err := exec.Command(py, tool, "extract", inc, one, "-r", c.ID+"@3", "-o", jl).CombinedOutput(); err != nil {
		t.Fatalf("extract: %v %s", err, out)
	}
	got := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(must2(os.ReadFile(jl)))), "\n") {
		var v struct{ Key, Value string }
		var raw struct {
			K string `json:"key_base64"`
			V string `json:"value_base64"`
		}
		mustOK(t, json.Unmarshal([]byte(l), &raw))
		k, _ := base64.StdEncoding.DecodeString(raw.K)
		val, _ := base64.StdEncoding.DecodeString(raw.V)
		v.Key, v.Value = string(k), string(val)
		got[v.Key] = v.Value
	}
	if !maps2Equal(got, df243Scan(t, s, c.ID, 3)) {
		t.Fatal("Python's records are not the collection's")
	}
	if out, err := exec.Command(py, tool, "cat", all, "-r", c.ID+"@2", "-k", "big").Output(); err != nil || !bytes.Equal(out, big) {
		t.Fatalf("cat of a chunked value: %v", err)
	}
}

func maps2Equal(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

// TestDF243Workflow is one owner's versioned collection of instrument data: the files as objects and as a tree, a catalog
// collection that names each file by the tree's generation and commitment and keeps a quality report per sample, captured at
// one instant per run. The owner's archive is the independent closure: protected, damaged and repaired, then a recovery plan
// restores a store that checks equal, whose captures verify and whose catalog is record for record the source's. A control
// collection of random values (nothing to share) goes with it; what captures do not do with collections is refused by name.
func TestDF243Workflow(t *testing.T) {
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	lab := df231Owner(t, s, "lab")
	df231Owner(t, s, "rival")
	at, rival := df231At(c, "lab"), df231At(c, "rival")
	mustOK(t, s.ownCreateBucket(lab, "raw"))
	rng := rand.New(rand.NewPCG(243, 2))

	var data df239Recs
	must2(df239Call(at, http.MethodPost, zeros3RecordsPrefix+"create", nil, nil, &data))
	tree := must2(s.FileTreeCreate())
	must2(s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: "lab", Roots: []string{"tree:" + tree.Tree + "=spectra"}}))

	files := map[string][]byte{}
	run := func(n int, change []string) *CaptureResult {
		t.Helper()
		for _, smp := range change {
			files[smp] = df243Spectrum(rng, smp, 4000+rng.IntN(2000))
			must2(s.PutObject("raw", "run"+fmt.Sprint(n)+"/"+smp+".csv", files[smp], "text/csv", nil))
		}
		w := must2(s.FileTreeOpen(tree.Tree, 0))
		for _, smp := range change {
			h := must2(w.OpenFile("/"+smp+".csv", os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0o644))
			must2(h.WriteAt(files[smp], 0))
			mustOK(t, h.Close())
		}
		head := must2(w.Commit())
		mustOK(t, w.Close())
		var ops []RecordOp
		for _, smp := range change {
			sum := sha256.Sum256(files[smp])
			ops = append(ops, RecordOp{Op: "put", Key: "files/" + smp, Value: fmt.Appendf(nil, `{"tree":"%s","generation":%d,"commitment":"%s","sha256":"%s","size":%d}`,
				head.Tree, head.Gen, hex.EncodeToString(head.commit[:]), hex.EncodeToString(sum[:]), len(files[smp]))},
				RecordOp{Op: "put", Key: "qc/" + smp, Value: files[smp]}) // the report holds the spectrum it judged: chunks shared with the file
		}
		if n == 2 {
			ops = append(ops, RecordOp{Op: "delete", Key: "qc/s01"})
		}
		var br RecordBatchResult
		must2(df239Call(at, http.MethodPost, zeros3RecordsPrefix+"batch", url.Values{"id": {data.ID}}, RecordBatch{Ops: ops}, &br))
		req := CaptureRequest{Version: 1, Series: series243, Operation: newUUIDv7(), Declared: fmt.Sprintf("run %d done", n)}
		if n == 1 {
			req.New, req.Name, req.Members = true, "study", []CaptureMember{{Name: "spectra", Kind: "tree", ID: tree.Tree},
				{Name: "catalog", Kind: "records", ID: data.ID}, {Name: "raw", Kind: "snapshot", Bucket: "raw"}}
		}
		cr := &CaptureResult{}
		mustOK(t, captureCall(at, http.MethodPost, url.Values{}, req, cr))
		return cr
	}
	series243 = newUUIDv7()
	cap1 := run(1, []string{"s01", "s02", "s03", "s04", "s05", "s06"})
	cap2 := run(2, []string{"s02", "s07"})
	if cap1.Members[1].Kind != "records" || cap2.Generation != 2 {
		t.Fatalf("captures: %+v %+v", cap1.Members, cap2)
	}
	// A control that shares nothing: random values in a collection of the store, outside the owner.
	noise := must2(s.RecordsCreate("control"))
	var nops []RecordOp
	for i := range 8 {
		v := make([]byte, 64<<10)
		for k := range v {
			v[k] = byte(rng.Uint32())
		}
		nops = append(nops, RecordOp{Op: "put", Key: fmt.Sprintf("r%02d", i), Value: v})
	}
	must2(s.RecordsCommit(noise.ID, &RecordBatch{Ops: nops}))

	// A table of the store with rows deleted by position (DF242): a tree, so the store's copy carries it and its delete files.
	tbl, tby := df242Table(t, s, df242Rows{0, 600, 2, "a", 0}, df242Rows{600, 400, 2, "b", 0})
	var apath string
	for p, r := range tby {
		if r.cat == "a" {
			apath = p
		}
	}
	df212Put(t, s, "in", "pos", tableWritePositions([]tablePosition{{apath, 3}, {apath, 599}}))
	df212Do(t, s, TableChange{Table: tbl, AddDeletes: []TableAddDelete{{From: ComposeSource{Bucket: "in", Key: "pos"}}}})
	liveRows := df242Live(t, s, tbl, TableScanOptions{}, tby)
	if len(liveRows) != 998 {
		t.Fatalf("table rows: %d", len(liveRows))
	}

	// The owner's archive, as `owner archive` writes it after a checkpoint; the control in an archive of its own.
	must2(s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "checkpoint", Owner: "lab"}))
	var show OwnerReport
	must2(df239Call(c, http.MethodGet, zeros3OwnerPath, url.Values{"owner": {"lab"}, "archive": {"1"}}, nil, &show))
	var roots []archiveRoot
	for _, x := range show.Archive {
		kind, id, _ := strings.Cut(x, ":")
		mustOK(t, archiveRootFlag{kind: kind, to: &roots}.Set(id))
	}
	dir := t.TempDir()
	owned, control := filepath.Join(dir, "lab.zsa"), filepath.Join(dir, "control.zsa")
	write := func(name string, roots []archiveRoot) ArchiveStats {
		f := must2(os.Create(name))
		defer f.Close()
		return must2(writeArchive(s, nil, roots, f, archiveOptions{codec: archLZMA}))
	}
	st := write(owned, roots)
	var nroots []archiveRoot
	for _, g := range must2(s.RecordsGenerations(noise.ID)) {
		nroots = append(nroots, archiveRoot{Kind: "records", ID: noise.ID, Generation: g})
	}
	cst := write(control, nroots)
	held := 0
	for _, r := range st.Roots {
		held += b2i(r.Kind == "records" && r.ID == data.ID)
	}
	gens := must2(s.RecordsGenerations(data.ID))
	if held != len(gens) {
		t.Fatalf("the owner's archive holds %d generations of the catalog of %d", held, len(gens))
	}
	var raw int64
	for _, b := range files {
		raw += int64(len(b))
	}
	if st.ContentBytes > 2*raw { // the files, as objects, tree files and reports: each chunk once
		t.Fatalf("content %d bytes for %d bytes of distinct files", st.ContentBytes, raw)
	}
	if cst.ContentBytes < 8*64<<10 || cst.StoredContent < cst.ContentBytes*99/100 {
		t.Fatalf("control: %+v", cst)
	}
	for _, q := range []url.Values{{"records": {data.ID}}, {"records": {data.ID + "@1"}}} { // below another prefix: nothing of the owner's
		q.Set("format", "archive")
		if _, err := df239Call(rival, http.MethodGet, zeros3ExportPath, q, nil, nil); err == nil {
			t.Fatalf("another owner archived the owner's collection: %v", q)
		}
	}
	if err := s.ownIn(must2(openBundles([]string{owned}, false)), "lab"); err != nil {
		t.Fatalf("the owner's archive does not prove to hold it: %v", err)
	}
	// The store's independent copy: every root, the control's collection too, and the bucket with its versions.
	whole := filepath.Join(dir, "store.zsa")
	write(whole, must2(s.archiveSelect(true, nil, []string{"s3://raw", "s3://in"})))

	// Protected, then damaged: repair brings it back byte for byte.
	pst := must2(protectFile(whole, 0, 2, "", nil, true))
	good := must2(os.ReadFile(whole))
	bad := bytes.Clone(good)
	for i := len(bad) / 4; i < len(bad)/4+int(min(pst.Run, int64(len(bad)/2))); i++ { // one run of at most the promised length
		bad[i] ^= 0x5a
	}
	damaged := filepath.Join(dir, "damaged.zsa")
	mustOK(t, os.WriteFile(damaged, bad, 0o644))
	if _, err := verifyArchives([]string{damaged}); err == nil {
		t.Fatal("a damaged archive verified")
	}
	repaired := filepath.Join(dir, "repaired.zsa")
	must2(recoverFile([]string{damaged}, pst.Files, repaired))
	if !bytes.Equal(must2(os.ReadFile(repaired)), good) {
		t.Fatal("the repaired archive differs")
	}

	// A recovery plan names every generation of both collections, held by the archives; the restore checks equal.
	plan, p := df235Plan(t, s.root, []string{repaired}, nil)
	n := 0
	for _, r := range p.Roots {
		if r.Kind == "records" {
			n++
			if len(r.Covered) == 0 {
				t.Fatalf("records root %s@%d not covered", r.ID, r.Generation)
			}
		}
	}
	if n != len(gens)+len(must2(s.RecordsGenerations(noise.ID))) || len(p.Uncovered) > 0 {
		t.Fatalf("plan: %d record roots, uncovered %q", n, p.Uncovered)
	}
	dest := filepath.Join(t.TempDir(), "restored")
	rc, err := runRecovery(plan, dest, recoveryOptions{Archives: []string{repaired}})
	if err != nil || !rc.Same {
		t.Fatalf("recovery: %+v %v", rc, err)
	}
	d := must2(openStoreWith(dest, true, true, false))
	defer d.Close()
	for _, g := range gens {
		want, got := must2(s.RecordsRootAt(data.ID, g)), must2(d.RecordsRootAt(data.ID, g))
		if want.commit != got.commit || !maps2Equal(df243Scan(t, s, data.ID, g), df243Scan(t, d, data.ID, g)) {
			t.Fatalf("catalog generation %d", g)
		}
	}
	for _, cr := range []*CaptureResult{cap1, cap2} {
		v := must2(d.CaptureVerify(cr.Series, cr.Generation))
		if len(v.Missing) > 0 || v.Members[1].Commitment != cr.Members[1].Commitment {
			t.Fatalf("capture %d in the restored store: %+v", cr.Generation, v)
		}
	}
	// What the catalog says of a file holds in the restored tree at the generation it names.
	cat := df243Scan(t, d, data.ID, cap2.Members[1].Generation)
	var row struct {
		Tree       string `json:"tree"`
		Generation uint64 `json:"generation"`
		Commitment string `json:"commitment"`
		SHA        string `json:"sha256"`
	}
	mustOK(t, json.Unmarshal([]byte(cat["files/s07"]), &row))
	tr := must2(d.FileTreeOpenReader(row.Tree, row.Generation))
	fr := must2(tr.Open("/s07.csv"))
	b := make([]byte, len(files["s07"]))
	must2(fr.ReadAt(b, 0))
	tr.Close()
	if sum := sha256.Sum256(b); hex.EncodeToString(sum[:]) != row.SHA || hex.EncodeToString(must2(d.FileTreeRootAt(row.Tree, row.Generation)).commit[:]) != row.Commitment {
		t.Fatal("the restored tree is not what the catalog names")
	}
	if _, ok := cat["qc/s01"]; ok {
		t.Fatal("a deleted report came back")
	}
	if got := df242Live(t, d, tbl, TableScanOptions{}, tby); len(got) != len(liveRows) || got[3] || got[599] || !got[4] {
		t.Fatalf("the restored table's rows: %d", len(got))
	}

	// Into a running server: an archive with a collection goes in by the server's records import, once; then it is present.
	srv := df163Open(t, t.TempDir())
	sc := df145Serve(t, srv)
	if res := must2(restoreFiles(rootTransferConfig{Dest: sc, Workers: 1}, []string{control})); len(res.Imported) != len(nroots) {
		t.Fatalf("into a running server: %+v", res)
	}
	for _, r := range nroots {
		if must2(srv.RecordsRootAt(noise.ID, r.Generation)).commit != must2(s.RecordsRootAt(noise.ID, r.Generation)).commit {
			t.Fatalf("the server's generation %d", r.Generation)
		}
	}
	if res := must2(restoreFiles(rootTransferConfig{Dest: sc, Workers: 1}, []string{control})); len(res.Present) != len(nroots) || len(res.Imported) != 0 {
		t.Fatalf("again into the server: %+v", res)
	}
	must2(srv.RecordsCommit(noise.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "server", Value: []byte("went on")}}}))
	must2(s.RecordsCommit(noise.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "source", Value: []byte("went on too")}}}))
	moved := filepath.Join(dir, "control2.zsa")
	write(moved, []archiveRoot{{Kind: "records", ID: noise.ID}})
	if _, err := restoreFiles(rootTransferConfig{Dest: sc, Workers: 1}, []string{moved}); err == nil {
		t.Fatal("a generation that the server's own head does not lead to went in")
	}

	// Going back to a capture takes the collection with it since DF247 (its transactions take collections since DF246).
	head := must2(s.CaptureAt(series243, 0, false))
	back := must2(s.CaptureRevert(context.Background(), CaptureRequest{Version: 1, Series: series243, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: 1}}, 0))
	first := must2(s.CaptureAt(series243, 1, false))
	for i, m := range back.Capture.Members {
		if m.Kind == "records" && (m.Generation <= head.Members[i].Generation || !maps2Equal(df243Scan(t, s, m.ID, m.Generation), df243Scan(t, s, m.ID, first.Members[i].Generation))) {
			t.Fatalf("gone back: %+v", m)
		}
	}
}

var series243 string

// TestDF243Lifecycle: the features of the group over one collection. DF241's rules end old generations of a record collection
// but the one a capture names, which the plan names as held; an archive of all then holds what stayed, and a recovery plan
// carries the rules (DF241) and every generation (DF243): the restored store checks equal and has the rules.
func TestDF243Lifecycle(t *testing.T) {
	t0 := time.Now()
	dir := t.TempDir()
	s := df163Open(t, dir)
	c := must2(s.RecordsCreate("log"))
	for i := range 4 {
		must2(s.RecordsCommit(c.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: fmt.Sprintf("k%d", i), Value: []byte(strings.Repeat("v", 2000+i))}}}))
		if i == 1 {
			must2(s.CaptureTake(CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Name: "run", Operation: newUUIDv7(),
				Members: []CaptureMember{{Name: "log", Kind: "records", ID: c.ID}}}, nil))
		}
	}
	held := uint64(3) // generation 1 is the empty one; the capture took the head after the second batch
	rules := df241Rules(t, GenRule{ID: "recs", Kind: "records", Days: 1})
	mustOK(t, s.SetGenRules(rules))
	now := t0.Add(3 * 24 * time.Hour)
	p := must2(s.PlanGenLifecycle(rules, now, true))
	var ends []uint64
	for _, r := range p.Roots {
		for _, g := range r.End {
			ends = append(ends, g.Gen)
		}
		for _, g := range r.Held {
			if g.Gen != held || !strings.Contains(strings.Join(g.Why, ";"), "capture") {
				t.Fatalf("held %d for %q", g.Gen, g.Why)
			}
		}
	}
	slices.Sort(ends)
	if !slices.Equal(ends, []uint64{1, 2, 4}) || p.Held != 1 {
		t.Fatalf("ends %v, held %d", ends, p.Held)
	}
	must2(s.RunGenLifecycle(context.Background(), p, now, 0))
	if g := must2(s.RecordsGenerations(c.ID)); !slices.Equal(g, []uint64{held, 5}) {
		t.Fatalf("after the run: %v", g)
	}
	arch := filepath.Join(t.TempDir(), "all.zsa")
	f := must2(os.Create(arch))
	st := must2(writeArchive(s, nil, must2(s.archiveSelect(true, nil, nil)), f, archiveOptions{codec: archLZMA}))
	mustOK(t, f.Close())
	var gens []uint64
	for _, r := range st.Roots {
		if r.Kind == "records" {
			gens = append(gens, r.Generation)
		}
	}
	if !slices.Equal(gens, []uint64{held, 5}) {
		t.Fatalf("archived %v", gens)
	}
	plan, pl := df235Plan(t, dir, []string{arch}, nil)
	if len(pl.Uncovered) > 0 {
		t.Fatalf("uncovered %q", pl.Uncovered)
	}
	dest := filepath.Join(t.TempDir(), "restored")
	if rc, err := runRecovery(plan, dest, recoveryOptions{Archives: []string{arch}}); err != nil || !rc.Same {
		t.Fatalf("recovery: %+v %v", rc, err)
	}
	d := must2(openStoreWith(dest, true, true, false))
	defer d.Close()
	if g := must2(d.RecordsGenerations(c.ID)); !slices.Equal(g, []uint64{held, 5}) {
		t.Fatalf("restored generations %v", g)
	}
	if b, err := os.ReadFile(filepath.Join(dest, "GENERATION_RULES.json")); err != nil || !bytes.Contains(b, []byte(`"recs"`)) {
		t.Fatalf("the rules did not come back: %v", err)
	}
}
