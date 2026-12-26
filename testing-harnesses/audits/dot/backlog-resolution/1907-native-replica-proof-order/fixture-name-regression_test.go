package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeProofOrdered1907(t *testing.T) {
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
	series := newUUIDv7()
	var proofs []ReplicaProof
	for i := 0; i < 64; i++ {
		if i%8 == 0 {
			w, e := s.FileTreeOpen(id, 0)
			ok(e)
			f, e := w.OpenFile("body", os.O_CREATE|os.O_RDWR, 0644)
			ok(e)
			_, e = f.WriteAt([]byte(fmt.Sprintf("capture file %08d", i)), 0)
			ok(e)
			ok(f.Close())
			_, e = w.Commit()
			ok(e)
			ok(w.Close())
		}
		q := CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}
		if i == 0 {
			q.New = true
			q.Name = "proof-actual"
			q.Members = []CaptureMember{{Name: "files", Kind: "tree", ID: id}}
		}
		got, e := s.CaptureTake(q, nil)
		ok(e)
		checked, e := s.CaptureVerify(series, got.Generation)
		ok(e)
		if checked.Commitment != got.Commitment || len(checked.Missing) > 0 {
			t.Fatal("native local capture proof")
		}
		p := ReplicaProof{Generation: got.Generation, Commitment: checked.Commitment, At: time.Now().UTC()}
		if i > 0 {
			p.Since = proofs[i-1].Generation
		}
		proofs = append(proofs, p)
	}
	history, e := s.CaptureHistory(series)
	ok(e)
	if len(history.Generations) != len(proofs) {
		t.Fatal("actual native rows")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")
	other := filepath.Join(dir, "oracle.json")
	for mode := 0; mode < 3; mode++ {
		seed := replicaRecord{Format: replicaRecordFormat, Version: 1, Series: series, Replica: history.StoreID}
		if mode > 0 {
			seed.Proofs = slices.Clone(proofs[:32])
			if mode == 1 {
				seed.Proofs[0], seed.Proofs[1] = seed.Proofs[1], seed.Proofs[0]
			} else {
				seed.Proofs = append(seed.Proofs[:1], append([]ReplicaProof{seed.Proofs[0]}, seed.Proofs[1:]...)...)
			}
		}
		ok(seed.write(path))
		fast, e := readReplicaRecord(path, series)
		ok(e)
		if fast.orderedProofs != (mode != 1) {
			t.Fatal("order classification", mode)
		}
		stock := seed
		stock.Proofs = slices.Clone(seed.Proofs)
		work := append(slices.Clone(proofs), proofs[21], proofs[0], proofs[37])
		for _, p := range work {
			a, b := p, p
			stockProofAdd1907(&stock, &a)
			fast.add(&b)
			if a != b || !reflect.DeepEqual(stock.Proofs, fast.Proofs) {
				t.Fatal("exact local proof ledger", mode, p.Generation)
			}
			if !fast.orderedProofs {
				t.Fatal("native order witness")
			}
		}
		// Native record serialization excludes the private order witness. Preserve exact bytes.
		ok(stock.write(other))
		ok(fast.write(path))
		a, e := os.ReadFile(other)
		ok(e)
		b, e := os.ReadFile(path)
		ok(e)
		if !bytes.Equal(a, b) || !json.Valid(b) {
			t.Fatal("record wire bytes")
		}
		fast, e = readReplicaRecord(path, series)
		ok(e)
		if !fast.orderedProofs || !reflect.DeepEqual(fast.Proofs, stock.Proofs) {
			t.Fatal("reopen")
		}
		subset := *history
		subset.Generations = slices.Clone(history.Generations[10:])
		subset.Generations[3].Commitment = "fixture changed commitment"
		fast.about(&subset)
		stock.about(&subset)
		if !reflect.DeepEqual(fast.Proofs, stock.Proofs) {
			t.Fatal("local receipt filter")
		}
		subset.StoreID = "different store control"
		fast.about(&subset)
		stock.about(&subset)
		if !reflect.DeepEqual(fast.Proofs, stock.Proofs) || len(fast.Proofs) != 0 || !fast.orderedProofs {
			t.Fatal("store switch")
		}
		p := proofs[0]
		q := p
		fast.add(&p)
		stockProofAdd1907(&stock, &q)
		if p != q || !reflect.DeepEqual(fast.Proofs, stock.Proofs) {
			t.Fatal("after store switch")
		}
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual local verified capture records=%d, proof ledger wire/reopen/older-read lineage, duplicate/unsorted compatibility, scope filter and store switch exact", len(proofs))
}
