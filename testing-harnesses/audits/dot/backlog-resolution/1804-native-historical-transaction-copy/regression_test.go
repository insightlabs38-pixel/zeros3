package main

import (
	"bytes"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func versionPutReq1773(vol string) TransactionRequest {
	return TransactionRequest{Version: 2, Do: []TransactionChange{{Put: "s3://versioned/key", Base64: []byte("new body"), ContentType: "text/plain", Metadata: map[string]string{"version": "new"}}, {Put: "s3://ordinary/key", Base64: []byte("ordinary transaction")}}, Roots: []TransactionRoot{{Volume: vol, Create: true, Size: 1 << 20, Write: []TransactionWrite{{Offset: 0, Ranges: []RootRange{{Data: []byte("atomic volume")}}}}}}}
}
func TestBacklogNativeVersionedTransactionPut1773(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if cut := os.Getenv("ZS_VPUT_CUT_1773"); cut != "" {
		testHook = func(p string) {
			if p == cut {
				os.Exit(73)
			}
		}
		s, e := OpenStore(os.Getenv("ZS_VPUT_STORE_1773"))
		ok(e)
		_, e = s.Transact(t.Context(), versionPutReq1773(os.Getenv("ZS_VPUT_VOL_1773")))
		ok(e)
		t.Fatal("missing cut")
	}
	seed := func(s *Store) *objectEntry {
		ok(s.CreateBucket("versioned"))
		ok(s.KeepVersions("versioned"))
		ok(s.CreateBucket("ordinary"))
		p, e := s.PutObject("versioned", "key", []byte("old body"), "text/plain", nil)
		ok(e)
		return p
	}
	check := func(s *Store, old, vol string, ids []string) {
		cur, body, e := s.GetObject("versioned", "key")
		ok(e)
		if string(body) != "new body" || len(ids) > 0 && cur.manifestUUID != ids[len(ids)-1] || cur.manifestUUID == old {
			t.Fatal(cur, body)
		}
		rows, live, e := s.ListVersions("versioned", "key")
		ok(e)
		if live.manifestUUID != cur.manifestUUID || len(rows) != max(1, len(ids)) {
			t.Fatal(rows, live)
		}
		if rows[0].versionID != old || !versionShown(rows[0]) {
			t.Fatal("old visible ID", rows[0])
		}
		for i, r := range rows {
			if !versionShown(r) || i > 0 && rows[i-1].seq >= r.seq {
				t.Fatal("history", i, r)
			}
			if _, m, e := s.objectVersion("versioned", "key", r.versionID); e != nil || m {
				t.Fatal(r, e)
			}
		}
		_, body, e = s.GetObject("ordinary", "key")
		ok(e)
		if string(body) != "ordinary transaction" {
			t.Fatal(body)
		}
		vr, e := s.VolumeOpenReader(vol, 0)
		ok(e)
		defer vr.Close()
		b := make([]byte, len("atomic volume"))
		_, e = vr.ReadAt(b, 0)
		ok(e)
		if string(b) != "atomic volume" {
			t.Fatal(b)
		}
		v, e := s.Verify(true)
		ok(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
	t.Run("native-two-versions", func(t *testing.T) {
		root := t.TempDir()
		s, e := OpenStore(root)
		ok(e)
		defer func() { s.Close() }()
		old := seed(s)
		vol := newUUIDv7()
		q := versionPutReq1773(vol)
		dry := q
		dry.DryRun = true
		p, e := s.Transact(t.Context(), dry)
		ok(e)
		if !p.DryRun {
			t.Fatal(p)
		}
		current, body, e := s.GetObject("versioned", "key")
		ok(e)
		if current.manifestUUID != old.manifestUUID || string(body) != "old body" {
			t.Fatal(current, body)
		}
		if _, e = s.VolumeRootAt(vol, 0); !errors.Is(e, errNoSuchVolume) {
			t.Fatal(e)
		}
		q.If = []TransactionCondition{{Object: "s3://versioned/key", VersionID: old.manifestUUID}}
		res, e := s.Transact(t.Context(), q)
		ok(e)
		var first string
		for _, o := range res.Objects {
			if o.Object == "s3://versioned/key" {
				first = o.VersionID
			}
		}
		if first == "" || first == old.manifestUUID {
			t.Fatal(res)
		}
		check(s, old.manifestUUID, vol, []string{first})
		q2 := TransactionRequest{Version: 2, Do: []TransactionChange{{Put: "s3://versioned/key", Base64: []byte("new body"), ContentType: "text/plain", Metadata: map[string]string{"version": "new"}}}}
		res, e = s.Transact(t.Context(), q2)
		ok(e)
		second := res.Objects[0].VersionID
		if second == first || second == old.manifestUUID {
			t.Fatal("identical body needs fresh visible ID")
		}
		check(s, old.manifestUUID, vol, []string{first, second})
		q2.If = []TransactionCondition{{Object: "s3://versioned/key", VersionID: first}}
		if _, e = s.Transact(t.Context(), q2); !errors.Is(e, errTransactionCond) {
			t.Fatal("stale accepted", e)
		}
		check(s, old.manifestUUID, vol, []string{first, second})
		ok(s.nsConsolidate(true))
		ok(s.Close())
		s, e = OpenStore(root)
		ok(e)
		check(s, old.manifestUUID, vol, []string{first, second})
		if x, _, e := s.objectVersion("versioned", "key", first); e != nil || x == nil {
			t.Fatal(e)
		}
		t.Log("versionPut1773 actual identical-body second version fresh ID, previous visible IDs retained, dry-run/stale/unsupported controls and checkpoint/reopen")
	})
	for _, cut := range []string{hookRootTxnStaged, hookRootTxnDecided} {
		t.Run(cut, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			ok(e)
			old := seed(s)
			ok(s.Close())
			vol := newUUIDv7()
			cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeVersionedTransactionPut1773$")
			cmd.Env = append(os.Environ(), "ZS_VPUT_CUT_1773="+cut, "ZS_VPUT_STORE_1773="+root, "ZS_VPUT_VOL_1773="+vol)
			out, e := cmd.CombinedOutput()
			var ex *exec.ExitError
			if !errors.As(e, &ex) || ex.ExitCode() != 73 {
				t.Fatal(string(out), e)
			}
			s, e = OpenStore(root)
			ok(e)
			defer s.Close()
			if cut == hookRootTxnStaged {
				cur, b, e := s.GetObject("versioned", "key")
				ok(e)
				if string(b) != "old body" || cur.manifestUUID != old.manifestUUID {
					t.Fatal(cur, b)
				}
				if _, e = s.VolumeRootAt(vol, 0); !errors.Is(e, errNoSuchVolume) {
					t.Fatal(e)
				}
				_, e = s.Transact(t.Context(), versionPutReq1773(vol))
				ok(e)
			}
			check(s, old.manifestUUID, vol, nil)
			ok(s.nsConsolidate(true))
			t.Log("exact native mixed publication after cut", cut)
		})
	}
}

func markerReq1778(vol string) TransactionRequest {
	return TransactionRequest{Version: 2, Do: []TransactionChange{{Delete: "s3://versioned/key"}, {Delete: "s3://versioned/absent"}, {Put: "s3://ordinary/marker-side", Base64: []byte("atomic")}}, Roots: []TransactionRoot{{Volume: vol, Create: true, Size: 1 << 20, Write: []TransactionWrite{{Offset: 0, Ranges: []RootRange{{Data: []byte("marker-volume")}}}}}}}
}
func TestBacklogNativeVersionedTransactionDelete1778(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if cut := os.Getenv("ZS_VDEL_CUT_1778"); cut != "" {
		testHook = func(p string) {
			if p == cut {
				os.Exit(73)
			}
		}
		s, e := OpenStore(os.Getenv("ZS_VDEL_STORE_1778"))
		ok(e)
		_, e = s.Transact(t.Context(), markerReq1778(os.Getenv("ZS_VDEL_VOL_1778")))
		ok(e)
		t.Fatal("missing cut")
	}
	seed := func(s *Store) *objectEntry {
		ok(s.CreateBucket("versioned"))
		ok(s.KeepVersions("versioned"))
		ok(s.CreateBucket("ordinary"))
		x, e := s.PutObject("versioned", "key", []byte("old"), "text/plain", nil)
		ok(e)
		return x
	}
	marker := func(s *Store, k string, wantIDs []string) []*historyVersionEntry {
		rows, cur, e := s.ListVersions("versioned", k)
		ok(e)
		if cur != nil || len(rows) != len(wantIDs) {
			t.Fatal("history", k, rows, cur, wantIDs)
		}
		for i, x := range rows {
			if wantIDs[i] != "" && x.versionID != wantIDs[i] || !versionShown(x) || i > 0 && rows[i-1].seq >= x.seq {
				t.Fatal("identity/sequence", k, i, x, wantIDs)
			}
			_, m, e := s.objectVersion("versioned", k, x.versionID)
			if versionMarker(x) {
				if !m || e != nil && !errors.Is(e, errDeleteMarker) {
					t.Fatal("marker lookup", x, m, e)
				}
			} else if e != nil || m {
				t.Fatal("ordinary history lookup", x, m, e)
			}
		}
		if !versionMarker(rows[len(rows)-1]) {
			t.Fatal("not a marker", rows)
		}
		return rows
	}
	for _, compact := range []bool{false, true} {
		t.Run(fmt.Sprint("compact=", compact), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			ok(e)
			defer func() { s.Close() }()
			s.writeCompact2 = compact
			old := seed(s)
			vol := newUUIDv7()
			q := markerReq1778(vol)
			q.If = []TransactionCondition{{Object: "s3://versioned/key", VersionID: old.manifestUUID}}
			dry := q
			dry.DryRun = true
			dr, e := s.Transact(t.Context(), dry)
			ok(e)
			if !dr.DryRun || dr.Removed != 1 || len(dr.Markers) != 0 {
				t.Fatal(dr)
			}
			rows, cur, e := s.ListVersions("versioned", "key")
			ok(e)
			if len(rows) != 0 || cur.manifestUUID != old.manifestUUID {
				t.Fatal(rows, cur)
			}
			res, e := s.Transact(t.Context(), q)
			ok(e)
			if res.Removed != 1 || len(res.Markers) != 2 || res.Transaction == "" {
				t.Fatal(res)
			}
			ids := map[string]string{}
			for _, m := range res.Markers {
				ids[m.Object] = m.VersionID
			}
			first := ids["s3://versioned/key"]
			absent := ids["s3://versioned/absent"]
			if first == "" || absent == "" || first == absent {
				t.Fatal(res)
			}
			a := marker(s, "key", []string{old.manifestUUID, first})
			b := marker(s, "absent", []string{absent})
			if a[1].seq != b[0].seq {
				t.Fatal("marker rows should share frame", a, b)
			}
			stale := q
			stale.Roots = nil // isolate stale object guard from already-created typed target
			if _, e = s.Transact(t.Context(), stale); !errors.Is(e, errTransactionCond) {
				t.Fatal("stale", e)
			}
			res, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Do: []TransactionChange{{Delete: "s3://versioned/key"}, {Delete: "s3://versioned/key"}, {Delete: "s3://ordinary/missing"}}})
			ok(e)
			if res.Removed != 0 || len(res.Markers) != 1 || res.Markers[0].VersionID == first {
				t.Fatal(res)
			}
			second := res.Markers[0].VersionID
			marker(s, "key", []string{old.manifestUUID, first, second})
			// Same request writes win; only the new live version is minted, no extra marker.
			res, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Do: []TransactionChange{{Delete: "s3://versioned/key"}, {Put: "s3://versioned/key", Base64: []byte("new")}}})
			ok(e)
			if len(res.Markers) != 0 || len(res.Objects) != 1 {
				t.Fatal(res)
			}
			live := res.Objects[0].VersionID
			rows, cur, e = s.ListVersions("versioned", "key")
			ok(e)
			if len(rows) != 3 || cur.manifestUUID != live {
				t.Fatal(rows, cur)
			}
			// Larger explicit delete cohort: all predecessor rows precede the single marker phase.
			var do []TransactionChange
			olds := map[string]string{}
			for i := range 256 {
				k := fmt.Sprintf("wide/%03d", i)
				o, e := s.PutObject("versioned", k, []byte(k), "", nil)
				ok(e)
				olds[k] = o.manifestUUID
				do = append(do, TransactionChange{Delete: "s3://versioned/" + k})
			}
			res, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Do: do})
			ok(e)
			if res.Removed != 256 || len(res.Markers) != 256 {
				t.Fatal(res.Removed, len(res.Markers))
			}
			var s1, s2 uint64
			for _, m := range res.Markers {
				k := strings.TrimPrefix(m.Object, "s3://versioned/")
				rs := marker(s, k, []string{olds[k], m.VersionID})
				if s1 == 0 {
					s1, s2 = rs[0].seq, rs[1].seq
				}
				if rs[0].seq != s1 || rs[1].seq != s2 {
					t.Fatal("cohort frame geometry", rs, s1, s2)
				}
			}
			if s2 <= s1 {
				t.Fatal(s1, s2)
			}
			ok(s.nsConsolidate(true))
			ok(s.Close())
			s, e = OpenStore(dir)
			ok(e)
			marker(s, "absent", []string{absent})
			rows, cur, e = s.ListVersions("versioned", "key")
			ok(e)
			if cur.manifestUUID != live || len(rows) != 3 || rows[2].versionID != second {
				t.Fatal(rows, cur)
			}
			vr, e := s.Verify(true)
			ok(e)
			if !vr.OK() {
				t.Fatal(vr.Issues)
			}
			t.Logf("versionedDelete1778 compact=%t 256 old/marker cohort seq=%d/%d, exact IDs and mixed transaction/reopen", compact, s1, s2)
		})
	}
	for _, cut := range []string{hookRootTxnStaged, hookRootTxnDecided} {
		t.Run(cut, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			ok(e)
			old := seed(s)
			ok(s.Close())
			vol := newUUIDv7()
			cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeVersionedTransactionDelete1778$")
			cmd.Env = append(os.Environ(), "ZS_VDEL_CUT_1778="+cut, "ZS_VDEL_STORE_1778="+dir, "ZS_VDEL_VOL_1778="+vol)
			out, e := cmd.CombinedOutput()
			var ex *exec.ExitError
			if !errors.As(e, &ex) || ex.ExitCode() != 73 {
				t.Fatal(string(out), e)
			}
			s, e = OpenStore(dir)
			ok(e)
			defer s.Close()
			if cut == hookRootTxnStaged {
				rows, cur, e := s.ListVersions("versioned", "key")
				ok(e)
				if len(rows) != 0 || cur.manifestUUID != old.manifestUUID {
					t.Fatal(rows, cur)
				}
				if _, e = s.VolumeRootAt(vol, 0); !errors.Is(e, errNoSuchVolume) {
					t.Fatal(e)
				}
				_, e = s.Transact(t.Context(), markerReq1778(vol))
				ok(e)
			}
			marker(s, "key", []string{old.manifestUUID, ""})
			marker(s, "absent", []string{""})
			_, body, e := s.GetObject("ordinary", "marker-side")
			ok(e)
			if string(body) != "atomic" {
				t.Fatal(body)
			}
			r, e := s.VolumeOpenReader(vol, 0)
			ok(e)
			buf := make([]byte, len("marker-volume"))
			_, e = r.ReadAt(buf, 0)
			ok(e)
			r.Close()
			if string(buf) != "marker-volume" {
				t.Fatal(buf)
			}
			vr, e := s.Verify(true)
			ok(e)
			if !vr.OK() {
				t.Fatal(vr.Issues)
			}
			t.Log("exact mixed cut", cut)
		})
	}
}

func TestBacklogNativeVersionedTransactionCopy1791(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	root := t.TempDir()
	s, e := OpenStore(root)
	ok(e)
	defer func() { s.Close(); testHook = nil }()
	ok(s.CreateBucket("source"))
	ok(s.CreateBucket("versioned"))
	ok(s.KeepVersions("versioned"))
	ok(s.CreateBucket("ordinary"))
	sourceBody := src[:2<<20]
	source, e := s.PutObject("source", "key", sourceBody, "text/plain", map[string]string{"meta": "source"})
	ok(e)
	old, e := s.PutObject("versioned", "key", []byte("old"), "", nil)
	ok(e)
	q := TransactionRequest{Version: 2, Do: []TransactionChange{{Copy: "s3://source/key", To: "s3://versioned/key", IfMatch: source.etag}}}
	dry := q
	dry.DryRun = true
	dr, e := s.Transact(t.Context(), dry)
	ok(e)
	if !dr.DryRun || len(dr.Objects) != 0 {
		t.Fatal(dr)
	}
	cur, _, e := s.GetObject("versioned", "key")
	ok(e)
	if cur.manifestUUID != old.manifestUUID {
		t.Fatal(cur)
	}
	creds := Credentials{AccessKeyID: "LOCAL1791", SecretAccessKey: "NativeVersionCopyOnly"}
	srv := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Region: "us-east-1", Creds: creds}
	op := newUUIDv7()
	a, e := postTransaction(cfg, &q, op)
	ok(e)
	if len(a.Objects) != 1 || a.Objects[0].VersionID == old.manifestUUID || a.Objects[0].VersionID == source.manifestUUID {
		t.Fatal(a)
	}
	again, e := postTransaction(cfg, &q, op)
	ok(e)
	if again.Transaction != a.Transaction || len(again.Objects) != 1 || again.Objects[0] != a.Objects[0] {
		t.Fatal(again)
	}
	check := func(id string, body []byte, meta string) {
		cur, p, e := s.GetObject("versioned", "key")
		ok(e)
		if cur.manifestUUID != id || !bytes.Equal(p, body) {
			t.Fatal("copy body", cur, len(p))
		}
		m, e := s.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
		ok(e)
		if len(m.Metadata) != 1 || m.Metadata[0].Value != meta {
			t.Fatal("copy metadata", m.Metadata)
		}
	}
	first := a.Objects[0].VersionID
	check(first, sourceBody, "source")
	rows, cur, e := s.ListVersions("versioned", "key")
	ok(e)
	if cur.manifestUUID != first || len(rows) != 1 || rows[0].versionID != old.manifestUUID {
		t.Fatal(rows, cur)
	}
	// Same ETag, different immutable metadata revision after clone staging.
	fired := false
	testHook = func(p string) {
		if p == hookTransactionCopyStaged && !fired {
			fired = true
			_, e = s.PutObject("source", "key", sourceBody, "text/plain", map[string]string{"meta": "new-source"})
			ok(e)
		}
	}
	if _, e = s.Transact(t.Context(), q); !errors.Is(e, errTransactionCond) {
		t.Fatal("source identity race accepted", e)
	}
	testHook = nil
	if !fired {
		t.Fatal("race hook")
	}
	check(first, sourceBody, "source")
	res, e := s.Transact(t.Context(), q)
	ok(e)
	if len(res.Objects) != 1 || res.Objects[0].VersionID == first {
		t.Fatal(res)
	}
	second := res.Objects[0].VersionID
	check(second, sourceBody, "new-source")
	rows, cur, e = s.ListVersions("versioned", "key")
	ok(e)
	if len(rows) != 2 || rows[0].versionID != old.manifestUUID || rows[1].versionID != first || cur.manifestUUID != second {
		t.Fatal(rows, cur)
	}
	// Existing ordinary alias path unchanged, no fresh manifest needed.
	res, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Do: []TransactionChange{{Copy: "s3://source/key", To: "s3://ordinary/key"}}})
	ok(e)
	if len(res.Objects) != 0 {
		t.Fatal(res)
	}
	oo, p, e := s.GetObject("ordinary", "key")
	ok(e)
	ss, _, e := s.GetObject("source", "key")
	ok(e)
	if oo.manifestUUID != ss.manifestUUID || !bytes.Equal(p, sourceBody) {
		t.Fatal("ordinary alias changed", oo, ss)
	}
	// Same-key versioned COPY is an explicit new version, not no-op.
	res, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Do: []TransactionChange{{Copy: "s3://versioned/key", To: "s3://versioned/key"}}})
	ok(e)
	third := res.Objects[0].VersionID
	if third == second {
		t.Fatal(res)
	}
	check(third, sourceBody, "new-source")
	// Actual cost-justified authoritative delta path, no manual CAS deletion.
	raw := append([]byte(nil), src[2<<20:5<<20]...)
	mut := append([]byte(nil), raw...)
	for i := 100; i < len(mut); i += 8192 {
		mut[i] ^= 0xa5
	}
	_, e = s.PutObject("source", "auth-old", raw, "application/octet-stream", nil)
	ok(e)
	auth, e := s.PutObject("source", "auth-new", mut, "application/octet-stream", map[string]string{"meta": "auth"})
	ok(e)
	report, e := s.AuthorityMigrate(AuthPolicy{Bucket: "source", Prefix: "auth", AllowDelta: true, MinSaving: 0.001, MinObject: 32768, MaxDepth: 2, MaxBases: 1, Candidates: 4, Workers: 2, Apply: true})
	ok(e)
	man, e := s.readVerifiedManifest(auth.manifestUUID, auth.manifestSHA256)
	ok(e)
	handled, e := s.authAvailable(man)
	ok(e)
	if !handled {
		t.Fatalf("authority fixture not admitted: %+v", report)
	}
	res, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Do: []TransactionChange{{Copy: "s3://source/auth-new", To: "s3://versioned/auth"}}})
	ok(e)
	if len(res.Objects) != 1 || res.Objects[0].VersionID == auth.manifestUUID {
		t.Fatal(res)
	}
	copied, body, e := s.GetObject("versioned", "auth")
	ok(e)
	if !bytes.Equal(body, mut) {
		t.Fatal("authority copy body")
	}
	cm, e := s.readVerifiedManifest(copied.manifestUUID, copied.manifestSHA256)
	ok(e)
	handled, e = s.authAvailable(cm)
	ok(e)
	if !handled {
		t.Fatal("copied authoritative body unavailable")
	}
	srv.Close()
	ok(s.nsConsolidate(true))
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	check(third, sourceBody, "new-source")
	vv, e := s.Verify(true)
	ok(e)
	if !vv.OK() {
		t.Fatal(vv.Issues)
	}
	t.Log("native fresh versioned COPY, exact metadata race refusal, ordinary alias, same-key fresh ID, signed receipt replay, authoritative body and reopen/deep")
}

func TestBacklogNativeVersionedTransactionCopyCut1791(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	req := func(vol string) TransactionRequest {
		return TransactionRequest{Version: 2, Do: []TransactionChange{{Copy: "s3://source/key", To: "s3://versioned/key"}}, Roots: []TransactionRoot{{Volume: vol, Create: true, Size: 1 << 20, Write: []TransactionWrite{{Offset: 0, Ranges: []RootRange{{Data: []byte("atomic copy")}}}}}}}
	}
	if cut := os.Getenv("ZS_VCOPY_CUT_1791"); cut != "" {
		testHook = func(p string) {
			if p == cut {
				os.Exit(73)
			}
		}
		s, e := OpenStore(os.Getenv("ZS_VCOPY_STORE_1791"))
		ok(e)
		_, e = s.Transact(t.Context(), req(os.Getenv("ZS_VCOPY_VOL_1791")))
		ok(e)
		t.Fatal("missing cut")
	}
	for _, cut := range []string{hookRootTxnStaged, hookRootTxnDecided} {
		t.Run(cut, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			ok(e)
			ok(s.CreateBucket("source"))
			ok(s.CreateBucket("versioned"))
			ok(s.KeepVersions("versioned"))
			src, e := s.PutObject("source", "key", []byte("native source"), "text/plain", map[string]string{"meta": "copy"})
			ok(e)
			old, e := s.PutObject("versioned", "key", []byte("old"), "", nil)
			ok(e)
			ok(s.Close())
			vol := newUUIDv7()
			cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeVersionedTransactionCopyCut1791$")
			cmd.Env = append(os.Environ(), "ZS_VCOPY_CUT_1791="+cut, "ZS_VCOPY_STORE_1791="+root, "ZS_VCOPY_VOL_1791="+vol)
			out, e := cmd.CombinedOutput()
			var ex *exec.ExitError
			if !errors.As(e, &ex) || ex.ExitCode() != 73 {
				t.Fatal(string(out), e)
			}
			s, e = OpenStore(root)
			ok(e)
			defer s.Close()
			if cut == hookRootTxnStaged {
				cur, p, e := s.GetObject("versioned", "key")
				ok(e)
				if cur.manifestUUID != old.manifestUUID || string(p) != "old" {
					t.Fatal(cur, p)
				}
				if _, e = s.VolumeRootAt(vol, 0); !errors.Is(e, errNoSuchVolume) {
					t.Fatal(e)
				}
				_, e = s.Transact(t.Context(), req(vol))
				ok(e)
			}
			cur, p, e := s.GetObject("versioned", "key")
			ok(e)
			if cur.manifestUUID == old.manifestUUID || cur.manifestUUID == src.manifestUUID || string(p) != "native source" {
				t.Fatal(cur, p)
			}
			rows, live, e := s.ListVersions("versioned", "key")
			ok(e)
			if len(rows) != 1 || rows[0].versionID != old.manifestUUID || live.manifestUUID != cur.manifestUUID {
				t.Fatal(rows, live)
			}
			r, e := s.VolumeOpenReader(vol, 0)
			ok(e)
			p = make([]byte, len("atomic copy"))
			_, e = r.ReadAt(p, 0)
			ok(e)
			r.Close()
			if string(p) != "atomic copy" {
				t.Fatal(p)
			}
			vv, e := s.Verify(true)
			ok(e)
			if !vv.OK() {
				t.Fatal(vv.Issues)
			}
			t.Log("actual mixed copy cut", cut)
		})
	}
}

func TestBacklogNativeHistoricalTransactionCopy1804(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	ok(e)
	defer func() { s.Close(); testHook = nil }()
	ok(s.CreateBucket("source"))
	ok(s.KeepVersions("source"))
	ok(s.CreateBucket("versioned"))
	ok(s.KeepVersions("versioned"))
	ok(s.CreateBucket("ordinary"))
	old, e := s.PutObject("source", "key", []byte("historical"), "text/plain", map[string]string{"meta": "old"})
	ok(e)
	newer, e := s.PutObject("source", "key", []byte("newer"), "text/plain", map[string]string{"meta": "new"})
	ok(e)
	ok(s.DeleteObject("source", "key"))
	marker := s.versionMarkerOf("source", "key")
	if marker == "" {
		t.Fatal("no source marker")
	}
	prev, e := s.PutObject("versioned", "key", []byte("destination-old"), "", nil)
	ok(e)
	vol := newUUIDv7()
	q := TransactionRequest{Version: 2, Do: []TransactionChange{{Copy: "s3://source/key", SourceVersion: old.manifestUUID, To: "s3://versioned/key", IfMatch: old.etag}, {Copy: "s3://source/key", SourceVersion: old.manifestUUID, To: "s3://ordinary/key"}}, Roots: []TransactionRoot{{Volume: vol, Create: true, Size: 1 << 20}}}
	creds := Credentials{AccessKeyID: "LOCAL1804", SecretAccessKey: "NativeHistoricalCopyOnly"}
	srv := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Region: "us-east-1", Creds: creds}
	op := newUUIDv7()
	r, e := postTransaction(cfg, &q, op)
	ok(e)
	if len(r.Objects) != 1 || len(r.Roots) != 1 || r.Objects[0].VersionID == old.manifestUUID || r.Objects[0].VersionID == prev.manifestUUID {
		t.Fatal(r)
	}
	id := r.Objects[0].VersionID
	repeat, e := postTransaction(cfg, &q, op)
	ok(e)
	if repeat.Transaction != r.Transaction || repeat.Objects[0] != r.Objects[0] {
		t.Fatal(repeat, r)
	}
	check := func() {
		x, b, e := s.GetObject("versioned", "key")
		ok(e)
		if x.manifestUUID != id || string(b) != "historical" {
			t.Fatal(x, b)
		}
		m, e := s.readVerifiedManifest(x.manifestUUID, x.manifestSHA256)
		ok(e)
		if len(m.Metadata) != 1 || m.Metadata[0].Value != "old" {
			t.Fatal(m.Metadata)
		}
		x, b, e = s.GetObject("ordinary", "key")
		ok(e)
		if x.manifestUUID != old.manifestUUID || string(b) != "historical" {
			t.Fatal(x, b)
		}
		rows, live, e := s.ListVersions("versioned", "key")
		ok(e)
		if live.manifestUUID != id || len(rows) != 1 || rows[0].versionID != prev.manifestUUID {
			t.Fatal(rows, live)
		}
		if mk := s.versionMarkerOf("source", "key"); mk != marker {
			t.Fatal("source marker changed", mk, marker)
		}
	}
	check()
	for _, bad := range []TransactionChange{{Copy: "s3://source/key", SourceVersion: marker, To: "s3://versioned/key"}, {Copy: "s3://source/key", SourceVersion: newUUIDv7(), To: "s3://ordinary/key"}, {Move: "s3://source/key", SourceVersion: old.manifestUUID, To: "s3://ordinary/key"}, {Copy: "s3://source/key", SourceVersion: old.manifestUUID, IfMatch: "different", To: "s3://ordinary/key"}} {
		if _, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Do: []TransactionChange{bad}}); e == nil {
			t.Fatal("bad historical copy accepted", bad)
		}
	}
	// Prune a different visible older version after prepare, not the current marker.
	fired := false
	testHook = func(p string) {
		if p == hookTransactionCopyStaged && !fired {
			fired = true
			rq := &rootCommitReq{bucket: "source", key: "key", deleteRoot: true, version: newer.manifestUUID}
			s.submitRootCommit(rq)
			ok(rq.err)
		}
	}
	race := TransactionRequest{Version: 2, Do: []TransactionChange{{Copy: "s3://source/key", SourceVersion: newer.manifestUUID, To: "s3://versioned/key"}, {Put: "s3://ordinary/side", Base64: []byte("should not publish")}}}
	if _, e = s.Transact(t.Context(), race); e == nil {
		t.Fatal("pruned source version accepted")
	}
	testHook = nil
	if !fired {
		t.Fatal("no staged race")
	}
	if _, _, e = s.GetObject("ordinary", "side"); e == nil {
		t.Fatal("partial side publication")
	}
	if _, _, e = s.objectVersion("source", "key", newer.manifestUUID); e == nil {
		t.Fatal("source prune not applied")
	}
	check()
	srv.Close()
	ok(s.nsConsolidate(true))
	ok(s.Close())
	s, e = OpenStore(dir)
	ok(e)
	check()
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	t.Log("explicit historical source while current is marker, exact ordinary alias/fresh versioned COPY, native signed retry, marker and pruned-source refusal, deep/reopen")
}
