package main

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"reflect"
	"testing"
	"time"
)

func TestBacklogNativeAtomicRecoveryNamespace2415(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	for _, n := range []int{2, 32} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			must(e)
			defer func() { s.Close() }()
			names := make([]string, n)
			for i := range n {
				b := fmt.Sprintf("bucket-%03d", i)
				names[i] = b
				must(s.CreateBucket(b))
				if i%2 == 0 {
					must(s.KeepVersions(b))
				}
				q := TransactionRequest{Version: 1}
				for j := range 64 {
					at := (i*7719 + j*1303) % (len(raw) - 1024)
					v := string(raw[at : at+1024])
					q.Do = append(q.Do, TransactionChange{Put: fmt.Sprintf("s3://%s/key-%03d", b, j), Text: &v})
				}
				_, e = s.Transact(t.Context(), q)
				must(e)
			}
			if n == 32 {
				must(s.nsConsolidate(true))
				if s.ns.gen == nil {
					t.Fatal("actual persisted generation")
				}
				must(s.Close())
				s, e = OpenStore(root)
				must(e)
				if s.ns.gen == nil {
					t.Fatal("actual persisted reopen")
				}
			}
			request := func(tag string) TransactionRequest {
				v := tag + string(raw[1000:2000])
				return TransactionRequest{Version: 1, Do: []TransactionChange{{Put: "s3://" + names[0] + "/key-000", Text: &v}, {Put: "s3://" + names[1] + "/key-000", Text: &v}}}
			}
			states := func(p *RecoveryPlan) map[string]RecoveryRoot {
				m := map[string]RecoveryRoot{}
				for _, r := range p.Roots {
					if r.Kind == "bucket" {
						m[r.ID] = r
					}
				}
				return m
			}
			before, e := s.recoveryState()
			must(e)
			for _, name := range names {
				x, e := s.scopeNow(name, "")
				must(e)
				if r := states(before)[name]; r.Commitment != x.state || r.Objects != len(x.d.Entries) || r.Versions != len(x.rows) {
					t.Fatal("scope oracle before", name)
				}
			}
			start := time.Now()
			cut, e := s.captureRecoveryNamespace()
			must(e)
			held := time.Since(start)
			defer cut.close()
			if cut.seq != before.JournalSeq || len(cut.buckets) != n {
				t.Fatal("captured frontier")
			}
			q, e := s.Transact(t.Context(), request("after-cut"))
			must(e)
			if q.Written != 2 {
				t.Fatal("actual changed pair")
			}
			must(s.CreateBucket("later"))
			must(s.KeepVersions(names[1]))
			done := make(chan error, 1)
			go func() { _, e := s.Transact(t.Context(), request("parallel-later")); done <- e }()
			start = time.Now()
			rs, e := s.recoveryNamespaceRoots(cut)
			must(e)
			mat := time.Since(start)
			must(<-done)
			old := map[string]RecoveryRoot{}
			for _, r := range rs {
				old[r.ID] = r
			}
			if !maps.EqualFunc(old, states(before), func(a, b RecoveryRoot) bool { return reflect.DeepEqual(a, b) }) || !reflect.DeepEqual(cut.buckets, before.Settings.Buckets) {
				t.Fatal("exact captured namespace and bucket settings after native commits")
			}
			cut.close()
			after, e := s.recoveryState()
			must(e)
			if after.JournalSeq <= before.JournalSeq || len(after.Settings.Buckets) != n+1 {
				t.Fatal("actual later state")
			}
			for _, name := range names {
				x, e := s.scopeNow(name, "")
				must(e)
				r := states(after)[name]
				if r.Commitment != x.state || r.Objects != len(x.d.Entries) || r.Versions != len(x.rows) {
					t.Fatal("scope oracle after", name)
				}
			}
			for _, name := range names[:2] {
				if states(after)[name].Commitment == old[name].Commitment {
					t.Fatal("actual later content not changed", name)
				}
			}
			if !after.Settings.Buckets[1].Versioning || before.Settings.Buckets[1].Versioning {
				t.Fatal("actual captured versioning")
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("buckets=%d persisted=%v captured_seq=%d later_seq=%d actual_hold=%s materialization=%s exact_stock_scope=true captured_pair_and_settings=true", n, n == 32, before.JournalSeq, after.JournalSeq, held, mat)
		})
	}
}
