package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var errLR183Changed = errors.New("source changed during projected planning")

type lr183Decision struct {
	version string
	size    int64
	count   int
	skip    bool
	chunks  []syncChunkDescriptor
}

func lr183Plan(src, dst syncClientConfig, from, to []nativeBatchObject, projectFirst bool, between func()) ([]lr183Decision, error) {
	first := append([]nativeBatchObject(nil), from...)
	if projectFirst {
		for i := range first {
			first[i].IdentityOnly = true
		}
	}
	a, e := nativeBatchItems(src, nativeBatchDescribe, first)
	if e != nil {
		return nil, e
	}
	b, e := nativeBatchItems(dst, nativeBatchDescribe, to)
	if e != nil {
		return nil, e
	}
	hints := make([]syncObjectDescriptor, len(a))
	out := make([]lr183Decision, len(a))
	var changed []nativeBatchObject
	var indexes []int
	for i, x := range a {
		d, e := nativeObjectDescription(x, first[i])
		if e != nil {
			return nil, e
		}
		hints[i] = d
		count := len(d.Chunks)
		if x.IdentityOnly {
			if d.LR183OccurrenceCount == nil || *d.LR183OccurrenceCount < 0 {
				return nil, errors.New("compact source reply has no count")
			}
			count = *d.LR183OccurrenceCount
		}
		var skip bool
		if b[i].Status != 404 {
			right, e := nativeObjectDescription(b[i], to[i])
			if e != nil {
				return nil, e
			}
			skip, _ = descriptorsMatch250(d, right)
		}
		out[i] = lr183Decision{version: d.VersionID, size: d.Size, count: count, skip: skip}
		if !skip {
			if x.IdentityOnly {
				indexes = append(indexes, i)
				changed = append(changed, from[i])
			} else {
				out[i].chunks = d.Chunks
			}
		}
	}
	if len(changed) == 0 {
		return out, nil
	}
	if between != nil {
		between()
	}
	full, e := nativeBatchItems(src, nativeBatchDescribe, changed)
	if e != nil {
		return nil, e
	}
	for j, x := range full {
		i := indexes[j]
		d, e := nativeObjectDescription(x, changed[j])
		if e != nil {
			return nil, e
		}
		same, known := descriptorsMatch250(d, hints[i])
		// Unknown digests cannot support an equivalence proof, and changed
		// full descriptors cannot be substituted for a prior summary.
		if !known || !same || d.VersionID != hints[i].VersionID || len(d.Chunks) != out[i].count {
			return nil, errLR183Changed
		}
		out[i].chunks = d.Chunks
	}
	return out, nil
}

type lr183Writer struct {
	http.ResponseWriter
	n *atomic.Int64
}

func (w lr183Writer) Write(b []byte) (int, error) {
	w.n.Add(int64(len(b)))
	return w.ResponseWriter.Write(b)
}

func lr183CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}

func TestLR183ProjectedSourceTradeoff(t *testing.T) {
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	var bytes, delay, requests atomic.Int64
	open := func() (*Store, *httptest.Server) {
		st, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		if e = st.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		s := NewServer(st, creds, "us-east-1")
		s.projections = &projectionCache{}
		h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == nativeBatchDescribe {
				requests.Add(1)
				time.Sleep(time.Duration(delay.Load()))
				s.ServeHTTP(lr183Writer{w, &bytes}, r)
			} else {
				s.ServeHTTP(w, r)
			}
		}))
		t.Cleanup(func() { h.Close(); st.Close() })
		return st, h
	}
	_, src := open()
	_, dst := open()
	a := syncClientConfig{Endpoint: src.URL, Creds: creds, Region: "us-east-1", Bucket: "b"}
	b := syncClientConfig{Endpoint: dst.URL, Creds: creds, Region: "us-east-1", Bucket: "b"}
	body := []byte("LR183 reproducible source object payload")
	h := sha256.Sum256(body)
	digest := hex.EncodeToString(h[:])
	for _, c := range []syncClientConfig{a, b} {
		if e := putSyncChunk(context.Background(), c, digest, body); e != nil {
			t.Fatal(e)
		}
	}
	nrows, nobjects := 1024, 16
	if testing.Short() {
		nrows, nobjects = 128, 8
	}
	rows := make([]syncLocalChunk, nrows)
	for i := range rows {
		rows[i] = syncLocalChunk{SHA256: digest, Length: int64(len(body))}
	}
	plan := buildSyncPlan(rows, int64(nrows*len(body)))
	var original, unchanged, modified []nativeBatchObject
	for i := 0; i < nobjects; i++ {
		a.Key = fmt.Sprintf("src/%02d", i)
		if _, e := commitSyncObject(a, plan, syncPrecondition{expectAbsent: true}); e != nil {
			t.Fatal(e)
		}
		original = append(original, nativeBatchObject{Bucket: "b", Key: a.Key})
		b.Key = fmt.Sprintf("same/%02d", i)
		b.Metadata = nil
		if _, e := commitSyncObject(b, plan, syncPrecondition{expectAbsent: true}); e != nil {
			t.Fatal(e)
		}
		unchanged = append(unchanged, nativeBatchObject{Bucket: "b", Key: b.Key, IdentityOnly: true})
		b.Key = fmt.Sprintf("different/%02d", i)
		b.Metadata = map[string]string{"tag": "changed, bytes identical"}
		if _, e := commitSyncObject(b, plan, syncPrecondition{expectAbsent: true}); e != nil {
			t.Fatal(e)
		}
		modified = append(modified, nativeBatchObject{Bucket: "b", Key: b.Key, IdentityOnly: true})
	}
	for _, diff := range []int{0, 1, nobjects / 4, nobjects} {
		targets := append([]nativeBatchObject(nil), unchanged...)
		copy(targets[:diff], modified[:diff])
		want, e := lr183Plan(a, b, original, targets, false, nil)
		if e != nil {
			t.Fatal(diff, e)
		}
		for i, d := range want {
			if d.skip != (i >= diff) || d.count != nrows {
				t.Fatal(i, d.skip, d.count)
			}
		}
		for _, ms := range []int{0, 2, 12} {
			delay.Store(int64(time.Duration(ms) * time.Millisecond))
			for round := 0; round < 4; round++ {
				for k := 0; k < 3; k++ {
					arm := (k + round) % 3
					oldB, oldR := bytes.Load(), requests.Load()
					cpu, at := lr183CPU(), time.Now()
					got, e := lr183Plan(a, b, original, targets, arm == 1, nil)
					wall := time.Since(at)
					cpu = lr183CPU() - cpu
					r := requests.Load() - oldR
					wantR := int64(2)
					if arm == 1 && diff != 0 {
						wantR = 3
					}
					if e != nil || !reflect.DeepEqual(got, want) || r != wantR {
						t.Fatal(diff, ms, arm, r, e)
					}
					fmt.Printf("LR183 %d %d %d %d %d %d %d %d\n", nrows, diff, ms, round, arm, wall.Nanoseconds(), cpu, bytes.Load()-oldB)
				}
			}
		}
	}
	delay.Store(0)
	// Existing FB16 operation is stronger where incremental mode is
	// available: it skips entire equal namespaces before native describe.
	for _, prefix := range []string{"same", "different"} {
		cfg := namespaceReplicateConfig{Source: a, Dest: b, SourcePrefix: "src", DestPrefix: prefix, Incremental: true, NativeBatch: true}
		before := requests.Load()
		objects, discovery, e := namespaceReplicationObjects(cfg)
		want := 0
		if prefix == "different" {
			want = nobjects
		}
		if e != nil || !discovery.active || len(objects) != want || requests.Load() != before {
			t.Fatal("existing incremental baseline", prefix, e, discovery.active, len(objects))
		}
		fmt.Printf("LR183_FB16 %s %d %d\n", prefix, len(objects), discovery.plan.rounds)
	}

	// Change one generated source after its summary but before the full
	// request. Refuse using that mismatched descriptor for planned intent.
	_, e := lr183Plan(a, b, original[:1], modified[:1], true, func() {
		changed := a
		changed.Key = original[0].Key
		changed.Metadata = map[string]string{"tag": "new generated source version"}
		if _, err := commitSyncObject(changed, plan, syncPrecondition{}); err != nil {
			t.Fatal(err)
		}
	})
	if !errors.Is(e, errLR183Changed) {
		t.Fatal("stale source summary was not rejected", e)
	}
}
