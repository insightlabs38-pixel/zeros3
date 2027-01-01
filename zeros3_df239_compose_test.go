package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// df239Call is one JSON request to a native path, as a client below an owner's prefix makes it.
func df239Call(cfg syncClientConfig, method, path string, q url.Values, body, out any) ([]byte, error) {
	var b []byte
	switch x := body.(type) {
	case nil:
	case []byte:
		b = x
	default:
		b, _ = json.Marshal(x)
	}
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	resp, data, err := cfg.signAndDo(context.Background(), method, path, b, nil)
	if err == nil {
		err = volReplyError(path, resp, data)
	}
	if err == nil && out != nil {
		err = json.Unmarshal(data, out)
	}
	return data, err
}

// df239Hollow is an export file of records without its nodes and chunks: one that names content by digest only.
func df239Hollow(b []byte) []byte {
	rest := b[len(recExportMagic):]
	nl := bytes.IndexByte(rest, '\n')
	out := append([]byte(recExportMagic), rest[:nl+1]...)
	for rest = rest[nl+1:]; string(rest[:8]) != recExportEnd; {
		size := 37 + int(binary.LittleEndian.Uint32(rest[1:5]))
		if rest[0] == recExRoot {
			out = append(out, rest[:size]...)
		}
		rest = rest[size:]
	}
	out = append(out, recExportEnd...)
	sum := sha256.Sum256(out)
	return append(out, sum[:]...)
}

type df239Recs struct {
	ID         string `json:"id"`
	Gen        uint64 `json:"generation"`
	Commitment string `json:"commitment"`
}

// TestDF239Compose is one application of an owner across the new kinds of root and objects: features of a genome as an interval
// collection (16zj10), a package unpacked by a derivation (16zu2), what was found as a record collection (16zz4) naming both by
// generation and commitment, and the objects they came from; captured at one instant, kept, verified, restored and read back by
// another store. Another owner reaches none of it.
func TestDF239Compose(t *testing.T) {
	s := df163Open(t, t.TempDir())
	c := df145Serve(t, s)
	team := df231Owner(t, s, "team")
	df231Owner(t, s, "rival")
	at, rival := df231At(c, "team"), df231At(c, "rival")
	mustOK(t, s.ownCreateBucket(team, "lab"))
	var bed strings.Builder
	type feature struct {
		contig     string
		begin, end int
	}
	var feats []feature
	for i := range 300 {
		f := feature{[]string{"chr1", "chr2"}[i/150], (i % 150) * 40, (i%150)*40 + 25 + i%7*30}
		feats = append(feats, f)
		fmt.Fprintf(&bed, "%s\t%d\t%d\tg%d\n", f.contig, f.begin, f.end, i)
	}
	lines := strings.SplitAfter(bed.String(), "\n")
	must2(s.PutObject("lab", "genes.bed", []byte(bed.String()), "", nil))
	when := time.Unix(1_700_000_000, 0).UTC()
	must2(s.PutObject("lab", "in/pkg-1.0.tar", df238Tar(df238Files{{"pkg/", ""}, {"pkg/a.txt", "alpha"}, {"pkg/b.txt", strings.Repeat("beta ", 5000)}}, when), "", nil))

	// The features, imported from the owner's bucket into a new tree of the owner's; and a region read on the server.
	bedLayout := IntervalsLayout{Preset: "bed"}
	imp := IntervalsChange{Version: intervalsAPI, Tree: newUUIDv7(), Create: true, Layout: &bedLayout, Source: &ComposeSource{Bucket: "lab", Key: "genes.bed"}}
	if _, err := df239Call(rival, http.MethodPost, zeros3IntervalsPath, nil, imp, nil); err == nil {
		t.Fatal("another owner imported from the owner's bucket")
	}
	var iv IntervalsChanged
	must2(df239Call(at, http.MethodPost, zeros3IntervalsPath, nil, imp, &iv))
	if o := s.ownerOf("tree", iv.Tree); o == nil || o.id != team.id {
		t.Fatalf("intervals: %+v", iv)
	}
	region, want := "chr1:1001-2400", ""
	for i, f := range feats {
		if f.contig == "chr1" && f.begin < 2400 && f.end > 1000 {
			want += lines[i]
		}
	}
	got := must2(df239Call(at, http.MethodGet, zeros3IntervalsPath, url.Values{"tree": {iv.Tree}, "region": {region}}, nil, nil))
	if string(got) != want || want == "" {
		t.Fatalf("region %s: %q, want %q", region, got, want)
	}
	if _, err := df239Call(rival, http.MethodGet, zeros3IntervalsPath, url.Values{"tree": {iv.Tree}, "region": {region}}, nil, nil); err == nil {
		t.Fatal("another owner read the owner's intervals")
	}

	// A derivation of the owner's package objects: its series, its output and the snapshot it made are the owner's (DF239).
	recipe := &DeriveRecipe{Version: 1, Inputs: []DeriveInput{{Name: "rel", Bucket: "lab", Prefix: "in"}}, Steps: []DeriveStep{{Input: "rel", Op: "unpack", To: "out"}}}
	run := DeriveRequest{Version: 1, New: true, Name: "pkg", Operation: newUUIDv7(), Recipe: recipe}
	if _, err := df239Call(rival, http.MethodPost, zeros3DerivePath, nil, run, nil); err == nil {
		t.Fatal("another owner derived from the owner's bucket")
	}
	var dv, again DeriveResult
	must2(df239Call(at, http.MethodPost, zeros3DerivePath, nil, run, &dv))
	if must2(df239Call(at, http.MethodPost, zeros3DerivePath, nil, run, &again)); !again.Present || again.Series != dv.Series {
		t.Fatalf("the same request sent again below the prefix: %+v", again)
	}
	for _, x := range []ownKey{{"tree", dv.Series}, {"tree", dv.Output.Tree}} {
		if o := s.ownerOf(x.kind, x.id); o == nil || o.id != team.id {
			t.Fatalf("%s of the derivation is not the owner's", x)
		}
	}
	for _, in := range dv.Inputs {
		if o := s.ownerOf("snapshot", in.ID); in.Kind == "snapshot" && (o == nil || o.id != team.id) {
			t.Fatalf("input snapshot %s is not the owner's", in.ID)
		}
	}
	if _, err := df239Call(rival, http.MethodGet, zeros3DerivePath, url.Values{"series": {dv.Series}}, nil, nil); err == nil {
		t.Fatal("another owner read the owner's derivation")
	}
	if _, err := df239Call(rival, http.MethodPost, zeros3DerivePath, nil, DeriveRequest{Version: 1, Series: dv.Series, Operation: newUUIDv7()}, nil); err == nil {
		t.Fatal("another owner ran the owner's derivation")
	}
	must2(df239Call(at, http.MethodGet, zeros3DerivePath, url.Values{"series": {dv.Series}, "verify": {"1"}}, nil, nil))

	// What was found, as records that name both by generation and commitment.
	var rc df239Recs
	must2(df239Call(at, http.MethodPost, zeros3RecordsPrefix+"create", nil, nil, &rc))
	if o := s.ownerOf("records", rc.ID); o == nil || o.id != team.id {
		t.Fatalf("records: %+v", rc)
	}
	sum := sha256.Sum256(got)
	batch := RecordBatch{Ops: []RecordOp{
		{Op: "put", Key: "roots/intervals", Value: fmt.Appendf(nil, "tree:%s@%d %s", iv.Tree, iv.Generation, iv.Commitment)},
		{Op: "put", Key: "roots/package", Value: fmt.Appendf(nil, "tree:%s@%d %s", dv.Output.Tree, dv.Output.Generation, dv.Output.Commitment)},
		{Op: "put", Key: "regions/" + region, Value: []byte(hex.EncodeToString(sum[:]))},
	}}
	var br RecordBatchResult
	must2(df239Call(at, http.MethodPost, zeros3RecordsPrefix+"batch", url.Values{"id": {rc.ID}}, batch, &br))
	var rl []RecordsListRow
	must2(df239Call(rival, http.MethodGet, zeros3RecordsPrefix+"list", nil, nil, &rl))
	if len(rl) != 0 {
		t.Fatalf("another owner lists the owner's records: %+v", rl)
	}
	for _, x := range []struct{ method, op string }{{"GET", "show"}, {"GET", "scan"}, {"GET", "export"}, {"POST", "fork"}, {"POST", "batch"}, {"POST", "retain"}, {"DELETE", "delete"}} {
		if _, err := df239Call(rival, x.method, zeros3RecordsPrefix+x.op, url.Values{"id": {rc.ID}, "key": {"roots/package"}, "keep": {"1"}}, batch, nil); err == nil {
			t.Fatalf("another owner: records %s", x.op)
		}
	}
	var mine df239Recs
	must2(df239Call(rival, http.MethodPost, zeros3RecordsPrefix+"create", nil, nil, &mine))
	if _, err := df239Call(rival, http.MethodGet, zeros3RecordsPrefix+"diff", url.Values{"id": {mine.ID}, "to_id": {rc.ID}}, nil, nil); err == nil {
		t.Fatal("another owner compared its records with the owner's")
	}

	// Below an owner's prefix an import holds all that it names: a file that builds on a base names nodes it does not hold.
	var full, inc bytes.Buffer
	must2(s.RecordsExport(&full, rc.ID, 0, 0))
	must2(s.RecordsExport(&inc, rc.ID, 1, 0))
	if _, err := df239Call(rival, http.MethodPost, zeros3RecordsPrefix+"import", url.Values{"as_new": {"1"}}, inc.Bytes(), nil); err == nil {
		t.Fatal("an import that builds on a base below an owner's prefix")
	}
	if _, err := df239Call(rival, http.MethodPost, zeros3RecordsPrefix+"import", nil, full.Bytes(), nil); err == nil {
		t.Fatal("another owner imported into the owner's collection")
	}
	hollow := df239Hollow(full.Bytes()) // the store holds what it names: as a whole store's import it goes in
	if _, err := df239Call(rival, http.MethodPost, zeros3RecordsPrefix+"import", url.Values{"as_new": {"1"}}, hollow, nil); err == nil {
		t.Fatal("below an owner's prefix an import took nodes of the store by digest")
	}
	must2(s.RecordsImport(bytes.NewReader(hollow), true))
	var copied RecordsImportResult
	must2(df239Call(rival, http.MethodPost, zeros3RecordsPrefix+"import", url.Values{"as_new": {"1"}}, full.Bytes(), &copied))
	if o := s.ownerOf("records", copied.ID); o == nil || o.rec.Name != "rival" {
		t.Fatalf("a collection imported by an owner is not its own: %+v", copied)
	}

	// All of it at one instant, the objects too; the capture keeps the collection's generation from retention.
	series := newUUIDv7()
	take := CaptureRequest{Version: 1, Series: series, New: true, Name: "study", Operation: newUUIDv7(), Members: []CaptureMember{
		{Name: "features", Kind: "tree", ID: iv.Tree}, {Name: "package", Kind: "tree", ID: dv.Output.Tree},
		{Name: "found", Kind: "records", ID: rc.ID}, {Name: "lab", Kind: "snapshot", Bucket: "lab"}}}
	if err := captureCall(rival, http.MethodPost, url.Values{}, take, &CaptureResult{}); err == nil {
		t.Fatal("another owner captured the owner's roots")
	}
	cap1 := &CaptureResult{}
	mustOK(t, captureCall(at, http.MethodPost, url.Values{}, take, cap1))
	found, head := cap1.Members[2], must2(s.RecordsRootAt(rc.ID, 0))
	if found.Generation != head.Gen || found.Commitment != hex.EncodeToString(head.commit[:]) || found.Files != 3 || br.Root.Gen != head.Gen {
		t.Fatalf("records member: %+v, head %+v", found, head)
	}
	for range 3 {
		must2(s.RecordsCommit(rc.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "regions/" + region, Value: []byte("later")}}}))
	}
	must2(df239Call(at, http.MethodPost, zeros3RecordsPrefix+"retain", url.Values{"id": {rc.ID}, "keep": {"1"}}, nil, nil))
	gens := must2(s.RecordsGenerations(rc.ID))
	if len(gens) != 2 || gens[0] != found.Generation {
		t.Fatalf("retention kept %v; the capture names %d", gens, found.Generation)
	}
	must2(s.CaptureVerify(series, 0))

	// Restored as files, the collection as its export, which another store imports: the captured generation, record for record.
	out := filepath.Join(t.TempDir(), "study")
	must2(s.CaptureRestore(series, 0, out, nil, false))
	f := must2(os.Open(filepath.Join(out, "found.records")))
	defer f.Close()
	d := df163Open(t, t.TempDir())
	must2(d.RecordsImport(f, false))
	rd := must2(d.RecordsOpen(rc.ID, found.Generation))
	defer rd.Close()
	vals := map[string]string{}
	must2(rd.Scan(RecordsScan{Values: true}, func(r Record) error { vals[r.Key] = string(r.Value); return nil }))
	if len(vals) != 3 || vals["regions/"+region] != hex.EncodeToString(sum[:]) || !strings.HasPrefix(vals["roots/intervals"], "tree:"+iv.Tree) {
		t.Fatalf("restored records: %v", vals)
	}
	if b := must2(os.ReadFile(filepath.Join(out, "lab", "genes.bed"))); string(b) != bed.String() {
		t.Fatal("restored objects")
	}
	if b := must2(os.ReadFile(filepath.Join(out, "package", "out", "pkg-1.0", "pkg", "a.txt"))); string(b) != "alpha" {
		t.Fatalf("restored package: %q", b)
	}
	exported := must2(df239Call(at, http.MethodGet, zeros3IntervalsPath+"/export", url.Values{"tree": {iv.Tree}}, nil, nil))
	if !bytes.Equal(exported, []byte(bed.String())) {
		t.Fatal("the intervals' export is not the input")
	}

	// What captures do not do with a collection yet is refused, by name. Archives hold collections since DF243: the owner's
	// archive names every generation of it, an archive of all of the owner is written, and it proves to hold the owner.
	if d, err := s.CaptureDiff(series, 1, captureNow, 10); err != nil || d.Equal { // compared since DF247: the collection went on
		t.Fatalf("diff: %+v %v", d, err)
	}
	fork := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Name: "work", Operation: newUUIDv7(), Fork: &CaptureForkRequest{Of: series}}
	if err := captureCall(at, http.MethodPost, url.Values{}, fork, &CaptureResult{}); err == nil || !strings.Contains(err.Error(), "record collection") {
		t.Fatalf("fork: %v", err)
	}
	var show OwnerReport
	must2(df239Call(c, http.MethodGet, zeros3OwnerPath, url.Values{"owner": {"team"}, "archive": {"1"}}, nil, &show))
	top := must2(s.RecordsRootAt(rc.ID, 0))
	if show.Counts["records"] != 1 || !slices.Contains(show.Archive, fmt.Sprintf("records:%s@%d", rc.ID, top.Gen)) {
		t.Fatalf("owner: %+v", show)
	}
	whole := must2(df239Call(at, http.MethodGet, zeros3ExportPath, url.Values{"all": {"1"}, "format": {"archive"}}, nil, nil))
	file := filepath.Join(t.TempDir(), "team.zsa")
	mustOK(t, os.WriteFile(file, whole, 0o644))
	from := must2(openBundles([]string{file}, false))
	defer closeBundles(from)
	if r := from.bundles.root(recordKind, rc.ID, top.Gen); r == nil || r.commit != top.commit {
		t.Fatal("the owner's archive does not hold its collection's head")
	}
	if err := s.ownIn(from, "team"); err == nil || !errors.Is(err, errOwner) { // before a checkpoint no history of the bucket
		t.Fatalf("a proof against an archive without the bucket's versions: %v", err)
	}

	// A checkpoint of the owner names the collection's head; a deleted owner's collections go with it.
	must2(s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "checkpoint", Owner: "team"}))
	keys, rows := s.ownRows(team, "records")
	if now := must2(s.RecordsRootAt(rc.ID, 0)); len(keys) != 1 || rows[keys[0]].Generation != now.Gen || rows[keys[0]].Commitment != hex.EncodeToString(now.commit[:]) {
		t.Fatalf("checkpoint rows: %v %+v", keys, rows)
	}
	show = OwnerReport{} // as `owner archive` writes it: every root the store-level show names, the owner's record last
	must2(df239Call(c, http.MethodGet, zeros3OwnerPath, url.Values{"owner": {"team"}, "archive": {"1"}}, nil, &show))
	var roots []archiveRoot
	for _, x := range show.Archive {
		kind, id, _ := strings.Cut(x, ":")
		mustOK(t, archiveRootFlag{kind: kind, to: &roots}.Set(id))
	}
	file = filepath.Join(t.TempDir(), "team-checkpoint.zsa")
	w := must2(os.Create(file))
	must2(writeArchive(s, nil, roots, w, archiveOptions{codec: archRaw}))
	mustOK(t, w.Close())
	checked := must2(openBundles([]string{file}, false))
	defer closeBundles(checked)
	if err := s.ownIn(checked, "team"); err != nil { // DF243: the collection is among what the archive is proved to hold
		t.Fatalf("a proof that the archive holds the owner with its collection: %v", err)
	}
	must2(s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "delete", Owner: "rival"}))
	for _, id := range []string{mine.ID, copied.ID} {
		if _, err := s.RecordsGenerations(id); !errors.Is(err, errNoSuchRecords) {
			t.Fatalf("a collection of a deleted owner: %v", err)
		}
	}
}
