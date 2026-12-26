package main

import (
	"errors"
	"os"
	"os/exec"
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
		if _, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Do: []TransactionChange{{Delete: "s3://versioned/key"}}}); e == nil {
			t.Fatal("transactional marker not implemented")
		}
		if _, e = s.Transact(t.Context(), TransactionRequest{Version: 2, Do: []TransactionChange{{Copy: "s3://ordinary/key", To: "s3://versioned/copy"}}}); e == nil {
			t.Fatal("versioned copy not implemented")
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
