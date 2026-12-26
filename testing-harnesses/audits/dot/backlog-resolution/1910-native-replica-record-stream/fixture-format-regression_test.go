package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestBacklogNativeReplicaProofStream1910(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	r, e := s.FileTreeCreate()
	ok(e)
	id := r.Tree
	w, e := s.FileTreeOpen(id, 0)
	ok(e)
	f, e := w.OpenFile("body", os.O_CREATE|os.O_RDWR, 0644)
	ok(e)
	_, e = f.WriteAt([]byte("native source verified bytes"), 0)
	ok(e)
	ok(f.Close())
	_, e = w.Commit()
	ok(e)
	ok(w.Close())
	series := newUUIDv7()
	var p []ReplicaProof
	for i := 0; i < 16; i++ {
		q := CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}
		if i == 0 {
			q.New = true
			q.Name = "actual"
			q.Members = []CaptureMember{{Name: "files", Kind: "tree", ID: id}}
		}
		got, e := s.CaptureTake(q, nil)
		ok(e)
		c, e := s.CaptureVerify(series, got.Generation)
		ok(e)
		if c.Commitment != got.Commitment || len(c.Missing) != 0 {
			t.Fatal("local native proof")
		}
		v := ReplicaProof{Generation: c.Generation, Commitment: c.Commitment, At: time.Now().UTC()}
		if i > 0 {
			v.Since = p[i-1].Generation
			v.OldestRead = p[0].At
		}
		p = append(p, v)
	}
	dir := t.TempDir()
	a, b := filepath.Join(dir, "stock.json"), filepath.Join(dir, "candidate.json")
	mk := func(n int) *replicaRecord {
		r := &replicaRecord{Format: replicaRecordFormat, Version: 1, Series: series, Source: "local <&☀> \u2028", Replica: s.formatSnapshot().StoreID}
		if n == len(p) {
			r.Proofs = append(r.Proofs, p...)
			return r
		}
		for i := 0; i < n; i++ {
			v := p[i%len(p)]
			v.Generation = uint64(i + 1)
			if i%2 == 0 {
				v.Since = 0
				v.OldestRead = time.Time{}
			} else {
				v.Since = uint64(i)
			}
			if i%29 == 0 {
				v.Commitment = fmt.Sprintf("fixture control %q \u2028<&>", fmt.Sprint(i))
			}
			r.Proofs = append(r.Proofs, v)
		}
		return r
	}
	for _, n := range []int{0, 16, 127, 128, 2047, 2048, 2049, 8192, 32768} {
		for _, empty := range []bool{false, true} {
			r := mk(n)
			if empty {
				r.Source = ""
				if n == 0 {
					r.Proofs = []ReplicaProof{}
				}
			}
			ok(stockReplicaWrite1910(r, a))
			ok(r.write(b))
			x, e := os.ReadFile(a)
			ok(e)
			y, e := os.ReadFile(b)
			ok(e)
			if !bytes.Equal(x, y) {
				t.Fatal("native exact durable wire", n)
			}
			got, e := readReplicaRecord(b, series)
			ok(e)
			if !reflect.DeepEqual(got, r) {
				t.Fatal("native exact parsed record", n)
			}
			t.Logf("rows=%d emptySource=%t wireBytes=%d", n, empty, len(y))
		}
	}
	before, e := os.ReadFile(b)
	ok(e)
	bad := mk(2048)
	bad.Proofs[len(bad.Proofs)-1].At = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
	if e := bad.write(b); e == nil {
		t.Fatal("late invalid time accepted")
	}
	after, e := os.ReadFile(b)
	ok(e)
	if !bytes.Equal(before, after) || !json.Valid(after) {
		t.Fatal("late error replaced prior record")
	}
	entries, e := os.ReadDir(dir)
	ok(e)
	if len(entries) != 2 {
		t.Fatal("staged record leaked", entries)
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Log("16 native capture verifies; larger records are controlled synthetic serializer fixtures, no remote proof claim")
}
