package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"runtime"
	"testing"
	"time"
)

type headWitness1752 struct{ Key, ID, SHA, State string }
type headScope1752 struct {
	Bucket, Prefix string
	Created        time.Time
	Versioned      bool
}

func fullWitness1752(s *Store, bucket, prefix string) ([32]byte, error) {
	x, e := s.scopeNow(bucket, prefix)
	if e != nil {
		return [32]byte{}, e
	}
	if x.bucketCreated == nil {
		return [32]byte{}, errNoSuchBucket
	}
	h := sha256.New()
	enc := json.NewEncoder(h)
	enc.Encode(headScope1752{bucket, prefix, *x.bucketCreated, s.keepsVersions(bucket)})
	i, j := 0, 0
	for i < len(x.d.Entries) || j < len(x.rows) {
		if i < len(x.d.Entries) && (j == len(x.rows) || x.d.Entries[i].Key <= x.rows[j].Key) {
			v := x.d.Entries[i]
			enc.Encode(headWitness1752{v.Key, v.ManifestUUID, v.ManifestSHA256, "object"})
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
			state := "history-only"
			if last.Size == 0 && last.ContentType == versionMarkerType {
				state = "marker"
			}
			enc.Encode(headWitness1752{k, last.VersionID, last.ManifestSHA256, state})
		}
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out, nil
}
func directWitness1752(s *Store, bucket, prefix string) ([32]byte, error) {
	list := prefix
	if list != "" {
		list += "/"
	}
	lo := nsKey(bucket, list)
	s.mu.Lock()
	b := s.buckets[bucket]
	if b == nil {
		s.mu.Unlock()
		return [32]byte{}, errNoSuchBucket
	}
	hdr := headScope1752{bucket, prefix, b.createdAt, b.versions}
	a, freeA, e := s.nsObjectView(lo)
	if e != nil {
		s.mu.Unlock()
		return [32]byte{}, e
	}
	z, freeZ, e := s.nsHistoryView(lo)
	s.mu.Unlock()
	defer freeA()
	if e != nil {
		return [32]byte{}, e
	}
	defer freeZ()
	h := sha256.New()
	enc := json.NewEncoder(h)
	enc.Encode(hdr)
	nextA := func() bool { return a.next() && bytes.HasPrefix(a.key, []byte(lo)) }
	nextZ := func() bool { return z.next() && bytes.HasPrefix(z.key, []byte(lo)) }
	av, zv := nextA(), nextZ()
	for av || zv {
		if av && (!zv || bytes.Compare(a.key, z.key) <= 0) {
			eq := zv && bytes.Equal(a.key, z.key)
			v, e := a.value()
			if e != nil {
				return [32]byte{}, e
			}
			enc.Encode(headWitness1752{string(a.key[len(bucket)+1:]), v.manifestUUID, hex.EncodeToString(v.manifestSHA256[:]), "object"})
			av = nextA()
			if eq {
				zv = nextZ()
			}
			continue
		}
		l, e := z.value()
		if e != nil {
			return [32]byte{}, e
		}
		if v := versionNewest(l); v != nil {
			state := "history-only"
			if versionMarker(v) {
				state = "marker"
			}
			enc.Encode(headWitness1752{string(z.key[len(bucket)+1:]), v.versionID, hex.EncodeToString(v.manifestSHA256[:]), state})
		}
		zv = nextZ()
	}
	if a.err != nil {
		return [32]byte{}, a.err
	}
	if z.err != nil {
		return [32]byte{}, z.err
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out, nil
}
func TestBacklogNativeVersionedHeadWitness1752(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	ok(e)
	defer func() { s.Close() }()
	ok(s.CreateBucket("versioned"))
	ok(s.KeepVersions("versioned"))
	for i := range 1024 {
		key := fmt.Sprintf("p/%06d", i)
		for v := range 5 {
			_, e = s.PutObject("versioned", key, []byte(fmt.Sprintf("body-%d-%d", i, v)), "", nil)
			ok(e)
		}
		if i%16 == 0 {
			ok(s.DeleteObject("versioned", key))
		}
	}
	_, e = s.PutObject("versioned", "other/key", []byte("outside"), "", nil)
	ok(e)
	check := func() [32]byte {
		a, e := fullWitness1752(s, "versioned", "p")
		ok(e)
		b, e := directWitness1752(s, "versioned", "p")
		ok(e)
		if a != b {
			t.Fatal("witness mismatch", a, b)
		}
		return a
	}
	initial := check()
	full, e := s.scopeNow("versioned", "p")
	ok(e)
	// Ordinary noncurrent pruning changes full history but not the captured head.
	keep := 2
	plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "versioned", Key: "p/000001", KeepLast: &keep})
	ok(e)
	if len(plan.Versions) == 0 {
		t.Fatal("missing prune plan")
	}
	ok(s.ApplyHistoryPrune(&plan))
	after := check()
	if initial != after {
		t.Fatal("noncurrent prune changed witness")
	}
	x, e := s.scopeNow("versioned", "p")
	ok(e)
	if x.state == full.state {
		t.Fatal("full history unchanged")
	}
	// The marker-only operation changes head witness despite identical live keys.
	oldMarker := s.versionMarkerOf("versioned", "p/000000")
	ok(s.DeleteObject("versioned", "p/000000"))
	if s.versionMarkerOf("versioned", "p/000000") == oldMarker {
		t.Fatal("marker unchanged")
	}
	changed := check()
	if changed == after {
		t.Fatal("marker absent from witness")
	}
	_, e = s.PutObject("versioned", "other/key", []byte("changed outside"), "", nil)
	ok(e)
	if check() != changed {
		t.Fatal("prefix isolation")
	}
	for trial := range 3 {
		for _, direct := range []bool{trial%2 == 0, trial%2 != 0} {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			var got [32]byte
			if direct {
				got, e = directWitness1752(s, "versioned", "p")
			} else {
				got, e = fullWitness1752(s, "versioned", "p")
			}
			ok(e)
			elapsed := time.Since(start)
			runtime.ReadMemStats(&b)
			if got != changed {
				t.Fatal("repeat")
			}
			t.Logf("head1752 trial=%d direct=%t ns=%d alloc=%d", trial, direct, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
		}
	}
	ok(s.Close())
	s, e = OpenStore(root)
	ok(e)
	if check() != changed {
		t.Fatal("reopen")
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
