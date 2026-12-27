package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func stockRecoveryOwners2499(s *Store) (out []RecoveryOwner, err error) {
	if err = s.ownReady(); err != nil {
		return
	}
	l, err := s.Owners(false)
	if err != nil {
		return nil, err
	}
	for _, o := range l.Owners {
		r := RecoveryOwner{ID: o.ID, Name: o.Name, State: o.State}
		if x, e := s.ownFind(o.ID); e == nil {
			keys, _ := s.ownRows(x, "bucket")
			for _, k := range keys {
				r.Buckets = append(r.Buckets, k.id)
			}
		}
		slices.Sort(r.Buckets)
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b RecoveryOwner) int { return strings.Compare(a.ID, b.ID) })
	return
}
func TestBacklogRecoveryOwnerInventory2499(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	defer func() { must(s.Close()) }()
	for i := 0; i < 32; i++ {
		r, e := s.FileTreeCreate()
		must(e)
		w, e := s.FileTreeOpen(r.Tree, r.Gen)
		must(e)
		f, e := w.OpenFile("actual", os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = f.WriteAt(raw[i*4096:(i+1)*4096], 0)
		must(e)
		must(f.Close())
		_, e = w.Commit()
		must(e)
		must(w.Close())
	}
	var ids []string
	for _, n := range []int{0, 32, 128} {
		for len(ids) < n {
			i := len(ids)
			bucket := fmt.Sprintf("bucket-%03d", i)
			must(s.CreateBucket(bucket))
			_, e = s.PutObject(bucket, "actual", raw[i*8192:(i+1)*8192], "", nil)
			must(e)
			o, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: fmt.Sprintf("owner-%03d", i)})
			must(e)
			_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: o.ID, Roots: []string{"bucket:" + bucket}})
			must(e)
			ids = append(ids, o.ID)
		}
		want, e := stockRecoveryOwners2499(s)
		must(e)
		got, e := s.recoveryOwners()
		must(e)
		if !reflect.DeepEqual(got, want) || len(got) != n {
			t.Fatal("actual owner inventory", n, len(got), len(want))
		}
		plan, e := s.recoveryState()
		must(e)
		if !reflect.DeepEqual(plan.Settings.Owners, want) {
			t.Fatal("native exact owner setting")
		}
		for rep := 0; rep < 4; rep++ {
			for j := 0; j < 2; j++ {
				arm := (rep + j) % 2
				fn := stockRecoveryOwners2499
				if arm == 1 {
					fn = (*Store).recoveryOwners
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				st := time.Now()
				for k := 0; k < 5; k++ {
					v, e := fn(s)
					must(e)
					if !reflect.DeepEqual(v, want) {
						t.Fatal("timed exact")
					}
				}
				wall := time.Since(st)
				runtime.ReadMemStats(&b)
				t.Logf("owners=%d arm=%d rep=%d wall=%s alloc=%d", n, arm, rep, wall, b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
	// Actual native rename updates with concurrent index captures. Ordinary
	// capture is not claimed to bind unrelated root/snapshot generations.
	var wg sync.WaitGroup
	errc := make(chan error, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 16; i++ {
			_, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "rename", Owner: ids[0], Name: fmt.Sprintf("renamed-%02d", i)})
			if e != nil {
				errc <- e
				return
			}
		}
	}()
	for i := 0; i < 32; i++ {
		v, e := s.recoveryOwners()
		if e != nil {
			if !strings.Contains(e.Error(), "inventory changed") {
				t.Fatal(e)
			}
			continue
		}
		for _, o := range v {
			if o.ID == ids[0] && !reflect.DeepEqual(o.Buckets, []string{"bucket-000"}) {
				t.Fatal("owner bucket changed during rename")
			}
		}
	}
	wg.Wait()
	select {
	case e := <-errc:
		t.Fatal(e)
	default:
	}
	// A physically valid, semantically unavailable owner is a real ordinary
	// native file-tree generation, not an invented index entry or injected map.
	o, e := s.ownFind(ids[1])
	must(e)
	good := o.rec
	publish := func(v OwnerRecord) {
		cur, e := s.FileTreeRootAt(ids[1], 0)
		must(e)
		w, e := s.ftWriter(&FileTreeRoot{Tree: ids[1]}, cur.Gen)
		must(e)
		f, e := w.OpenFile(ownerFile, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
		must(e)
		body, e := json.Marshal(v)
		must(e)
		_, e = f.WriteAt(body, 0)
		must(e)
		must(f.Close())
		_, e = w.Commit()
		must(e)
		must(w.Close())
	}
	bad := good
	bad.Version++
	publish(bad)
	l, e := s.Owners(false)
	must(e)
	if l.Damaged[ids[1]] == "" {
		t.Fatal("actual damaged owner not observed")
	}
	stock, e := stockRecoveryOwners2499(s)
	must(e)
	if len(stock) != 127 {
		t.Fatal("old silent omission not reproduced", len(stock))
	}
	if _, e = s.recoveryState(); e == nil || !strings.Contains(e.Error(), ids[1]) {
		t.Fatal("damaged ordinary recovery was not refused", e)
	}
	publish(good)
	plan, e := s.recoveryState()
	must(e)
	if len(plan.Settings.Owners) != 128 {
		t.Fatal("repaired owner not returned")
	}
	_, body, e := s.GetObject("bucket-001", "actual")
	must(e)
	if !bytes.Equal(body, raw[8192:16384]) {
		t.Fatal("rooted bytes changed")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	p, e := s.recoveryState()
	must(e)
	if len(p.Settings.Owners) != 128 {
		t.Fatal("reopen exact owner inventory")
	}
	t.Logf("actual damaged owner omission stock=%d, native refusal and repaired/reopened=%d", len(stock), len(p.Settings.Owners))
}
