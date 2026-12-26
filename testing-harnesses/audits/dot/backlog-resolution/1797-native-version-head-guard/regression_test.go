package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

func oracleHead1759(t *testing.T, s *Store, bucket, prefix string) string {
	t.Helper()
	x, e := s.scopeNow(bucket, prefix)
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	enc := json.NewEncoder(h)
	list := prefix
	if list != "" {
		list += "/"
	}
	enc.Encode([]string{"zeros3-s3-version-head-v1", bucket, list})
	i, j := 0, 0
	for i < len(x.d.Entries) || j < len(x.rows) {
		if i < len(x.d.Entries) && (j == len(x.rows) || x.d.Entries[i].Key <= x.rows[j].Key) {
			v := x.d.Entries[i]
			enc.Encode([]string{v.Key, "object", v.ManifestUUID, v.ManifestSHA256})
			i++
			for j < len(x.rows) && x.rows[j].Key == v.Key {
				j++
			}
			continue
		}
		k := x.rows[j].Key
		var last *scopeRow
		for j < len(x.rows) && x.rows[j].Key == k {
			if x.rows[j].VersionID == x.rows[j].ManifestUUID {
				last = &x.rows[j]
			}
			j++
		}
		if last != nil {
			kind := "history-only"
			if last.Size == 0 && last.ContentType == versionMarkerType {
				kind = "marker"
			}
			enc.Encode([]string{k, kind, last.VersionID, last.ManifestSHA256})
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}
func TestBacklogNativeCaptureVersionHead1759(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var s *Store
	var e error
	var h *VolumeRoot
	armed, fired := false, false
	testHook = func(p string) {
		if p != hookCaptureVersionCut || !armed || fired {
			return
		}
		fired = true
		_, e = s.PutObject("versioned", "p/live", []byte("after"), "", nil)
		ok(e)
		ok(s.DeleteObject("versioned", "p/gone"))
		w, e := s.VolumeOpenWriter(h.Volume, h.Gen)
		ok(e)
		_, e = w.WriteAt([]byte("after"), 0)
		ok(e)
		h, e = w.Commit()
		ok(e)
		ok(w.Close())
	}
	root := t.TempDir()
	s, e = OpenStore(root)
	ok(e)
	defer func() { s.Close(); testHook = nil }()
	ok(s.CreateBucket("versioned"))
	ok(s.KeepVersions("versioned"))
	ok(s.CreateBucket("ordinary"))
	for i := range 128 {
		for v := range 3 {
			_, e = s.PutObject("versioned", fmt.Sprintf("p/key-%03d", i), []byte(fmt.Sprint(i, v)), "", nil)
			ok(e)
		}
		if i%16 == 0 {
			ok(s.DeleteObject("versioned", fmt.Sprintf("p/key-%03d", i)))
		}
	}
	_, e = s.PutObject("versioned", "p/live", []byte("before"), "", nil)
	ok(e)
	_, e = s.PutObject("versioned", "p/gone", []byte("gone"), "", nil)
	ok(e)
	ok(s.DeleteObject("versioned", "p/gone"))
	_, e = s.PutObject("versioned", "outside", []byte("outside"), "", nil)
	ok(e)
	_, e = s.PutObject("ordinary", "key", []byte("ordinary"), "", nil)
	ok(e)
	h, e = s.VolumeCreate(1<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	w, e := s.VolumeOpenWriter(h.Volume, h.Gen)
	ok(e)
	_, e = w.WriteAt([]byte("before"), 0)
	ok(e)
	h, e = w.Commit()
	ok(e)
	ok(w.Close())
	beforeGen := h.Gen
	before := oracleHead1759(t, s, "versioned", "p")
	series := newUUIDv7()
	q := CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "versioned", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "versions", Kind: "snapshot", Bucket: "versioned", Prefix: "p", VersionHead: "caller value"}, {Name: "ordinary", Kind: "snapshot", Bucket: "ordinary"}, {Name: "volume", Kind: "volume", ID: h.Volume}}}
	armed = true
	r, e := s.CaptureTake(q, func() {})
	ok(e)
	armed = false
	if !fired {
		t.Fatal("missing cut")
	}
	member := func(r *CaptureResult, name string) CaptureMember {
		for _, m := range r.Members {
			if m.Name == name {
				return m
			}
		}
		t.Fatal(name)
		return CaptureMember{}
	}
	v := member(r, "versions")
	if v.VersionHead != before || member(r, "ordinary").VersionHead != "" || member(r, "volume").VersionHead != "" || member(r, "volume").Generation != beforeGen {
		t.Fatal(r)
	}
	f, e := s.SnapshotOpenFile(v.ID, "p/live")
	ok(e)
	b := make([]byte, 6)
	_, e = f.ReadAt(b, 0)
	ok(e)
	if string(b) != "before" {
		t.Fatal(b)
	}
	vr, e := s.VolumeOpenReader(h.Volume, beforeGen)
	ok(e)
	_, e = vr.ReadAt(b, 0)
	ok(e)
	ok(vr.Close())
	if string(b) != "before" {
		t.Fatal(b)
	}
	after := oracleHead1759(t, s, "versioned", "p")
	if after == before {
		t.Fatal("witness did not change")
	}
	q.New = false
	q.Members = nil
	q.Operation = newUUIDv7()
	r2, e := s.CaptureTake(q, func() {})
	ok(e)
	if member(r2, "versions").VersionHead != after {
		t.Fatal(r2)
	}
	ok(s.DeleteObject("versioned", "p/gone"))
	markerOnly := oracleHead1759(t, s, "versioned", "p")
	if markerOnly == after {
		t.Fatal("new marker invisible")
	}
	q.Operation = newUUIDv7()
	r3, e := s.CaptureTake(q, func() {})
	ok(e)
	if member(r3, "versions").VersionHead != markerOnly {
		t.Fatal(r3)
	}
	// Existing visible-body diff semantics remain unchanged; version witness is
	// a distinct source receipt, not a new history comparison or revert policy.
	diff, e := s.CaptureDiff(series, r2.Generation, fmt.Sprint(r3.Generation), 10)
	ok(e)
	if !diff.Equal {
		t.Fatal(diff)
	}
	keep, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "kept", Operation: newUUIDv7(), Of: series + "@1"}, func() {})
	ok(e)
	if member(keep, "versions").VersionHead != before {
		t.Fatal(keep)
	}
	// Do not relax owner refusal for versioned restore merely because a
	// current-head commitment can now be recorded.
	if _, e = s.CaptureRevert(t.Context(), CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: r.Generation, Commitment: r.Commitment, Expect: r3.Generation}}, 10); e == nil {
		t.Fatal("versioned restore still unsupported")
	}
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	for _, want := range []*CaptureResult{r, r2, r3, keep} {
		got, e := s.CaptureAt(want.Series, want.Generation, true)
		ok(e)
		if got.Commitment != want.Commitment || len(got.Missing) != 0 || member(got, "versions").VersionHead != member(want, "versions").VersionHead {
			t.Fatal(got)
		}
	}
	bad := r.CaptureRecord
	bad.Members = append([]CaptureMember(nil), bad.Members...)
	for i := range bad.Members {
		if bad.Members[i].Kind == "volume" {
			bad.Members[i].VersionHead = before
		}
	}
	raw, e := json.Marshal(bad)
	ok(e)
	if _, e = parseCaptureRecord(raw); e == nil {
		t.Fatal("typed witness accepted")
	}
	// Exact old record compatibility by omitting field, no reconstruction.
	for i := range bad.Members {
		bad.Members[i].VersionHead = ""
	}
	raw, e = json.Marshal(bad)
	ok(e)
	if _, e = parseCaptureRecord(raw); e != nil {
		t.Fatal(e)
	}
	vfy, e := s.Verify(true)
	ok(e)
	if !vfy.OK() {
		t.Fatal(vfy.Issues)
	}
	if _, e = s.CaptureAt(series, 999, false); !errors.Is(e, errNoSuchFileTree) {
		t.Fatal(e)
	}
	t.Log("capture1759 versioned head witness exact across post-cut write and marker-only change, mixed typed cut, alias/reopen; old record compatible, revert refusal retained")
}

func TestBacklogNativeVersionHeadGuard1797(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	ok(e)
	defer func() { s.Close() }()
	s.writeSnapCatalogs = true
	ok(s.CreateBucket("versioned"))
	ok(s.KeepVersions("versioned"))
	ok(s.CreateBucket("ordinary"))
	for i := range 1024 {
		for j := range 4 {
			_, e = s.PutObject("versioned", fmt.Sprintf("p/key%04d", i), []byte(fmt.Sprintf("%d/%d", i, j)), "", nil)
			ok(e)
		}
		if i%16 == 0 {
			ok(s.DeleteObject("versioned", fmt.Sprintf("p/key%04d", i)))
		}
	}
	series := newUUIDv7()
	r, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "guard", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "versions", Kind: "snapshot", Bucket: "versioned", Prefix: "p"}}}, func() {})
	ok(e)
	want := r.Members[0].VersionHead
	if want == "" {
		t.Fatal("no capture witness")
	}
	measure := func() string {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		ts := time.Now()
		s.commitMu.Lock()
		x, e := s.liveVersionHead("versioned", "p/")
		s.commitMu.Unlock()
		ok(e)
		runtime.ReadMemStats(&b)
		t.Logf("versionGuard1797 scan ns=%d alloc=%d", time.Since(ts).Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
		return x
	}
	if got := measure(); got != want || got != oracleHead1759(t, s, "versioned", "p") {
		t.Fatal(got, want)
	}
	keep := 2
	prune, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "versioned", Key: "p/key0001", KeepLast: &keep})
	ok(e)
	if len(prune.Versions) == 0 {
		t.Fatal("no historical prune")
	}
	ok(s.ApplyHistoryPrune(&prune))
	_, e = s.PutObject("versioned", "outside", []byte("ignored"), "", nil)
	ok(e)
	if got := measure(); got != want {
		t.Fatal("noncurrent/outside changed witness", got, want)
	}
	vol := newUUIDv7()
	cond := TransactionCondition{Prefix: "s3://versioned/p/", VersionHead: want}
	q := TransactionRequest{Version: 2, If: []TransactionCondition{cond}, Do: []TransactionChange{{Put: "s3://ordinary/key", Base64: []byte("guarded")}}, Roots: []TransactionRoot{{Volume: vol, Create: true, Size: 1 << 20}}}
	creds := Credentials{AccessKeyID: "LOCAL1797", SecretAccessKey: "NativeVersionGuardOnly"}
	srv := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Region: "us-east-1", Creds: creds}
	id := newUUIDv7()
	out, e := postTransaction(cfg, &q, id)
	ok(e)
	if out.Transaction == "" || len(out.Roots) != 1 {
		t.Fatal(out)
	}
	rep, e := postTransaction(cfg, &q, id)
	ok(e)
	if out.Transaction != rep.Transaction || rep.Roots[0] != out.Roots[0] {
		t.Fatal(rep, out)
	}
	head, e := s.VolumeRootAt(vol, 0)
	ok(e)
	q.Roots = []TransactionRoot{{Volume: vol, Expect: head.Gen, Commitment: hex.EncodeToString(head.commit[:]), Write: []TransactionWrite{{Offset: 0, Ranges: []RootRange{{Data: []byte("refused")}}}}}}
	q.Do[0].Base64 = []byte("refused")
	for _, bad := range []TransactionCondition{{Prefix: cond.Prefix, Snapshot: r.Members[0].ID, VersionHead: want}, {Object: "s3://versioned/p/key0001", VersionHead: want}, {Prefix: "s3://ordinary/", VersionHead: want}, {Prefix: "s3://versioned/", VersionHead: want}, {Prefix: cond.Prefix, VersionHead: "wrong"}} {
		q.If = []TransactionCondition{bad}
		if _, e = s.Transact(t.Context(), q); e == nil {
			t.Fatal("bad guard accepted", bad)
		}
	}
	q.If = []TransactionCondition{cond}
	// This key already has a delete marker. Another ordinary delete changes
	// only latest visible marker identity, not the live object descriptor.
	ok(s.DeleteObject("versioned", "p/key0000"))
	if got := measure(); got == want {
		t.Fatal("marker-only drift missed")
	}
	liveOnly := q
	liveOnly.DryRun = true
	liveOnly.If = []TransactionCondition{{Prefix: cond.Prefix, Snapshot: r.Members[0].ID}}
	if _, e = s.Transact(t.Context(), liveOnly); e != nil {
		t.Fatal("legacy live-only snapshot should still match", e)
	}
	if _, e = s.Transact(t.Context(), q); !errors.Is(e, errTransactionCond) {
		t.Fatal("marker drift accepted", e)
	}
	h, e := s.VolumeRootAt(vol, 0)
	ok(e)
	if h.Gen != head.Gen || h.commit != head.commit {
		t.Fatal("typed target moved")
	}
	_, p, e := s.GetObject("ordinary", "key")
	ok(e)
	if string(p) != "guarded" {
		t.Fatal(p)
	}
	ref, e := s.CaptureAt(series, 0, true)
	ok(e)
	if ref.Members[0].VersionHead != want {
		t.Fatal("capture witness mutated")
	}
	srv.Close()
	ok(s.nsConsolidate(true))
	ok(s.Close())
	s, e = OpenStore(dir)
	ok(e)
	if got := measure(); got == want {
		t.Fatal("marker drift lost across reopen")
	}
	if _, e = s.Transact(t.Context(), q); !errors.Is(e, errTransactionCond) {
		t.Fatal("after reopen", e)
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Log("exact captured/live version-head condition, noncurrent prune and outside scope allowed, marker-only drift refused mixed publication and old live-only snapshot remains equal")
}
