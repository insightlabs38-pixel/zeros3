package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"
)

func proof1917(g uint64) ReplicaProof {
	return ReplicaProof{Generation: g, Commitment: fmt.Sprintf("local diagnostic %d", g), At: time.Unix(int64(g)*60, 0).UTC(), Since: g - 1, Bytes: int64(g) * 8192}
}
func scope1917(x *replicaRecord, mode string) {
	if mode == "compact" {
		return
	}
	h := &CaptureHistory{StoreID: x.Replica, Series: x.Series}
	if mode == "reset" {
		h.StoreID = "new test store"
	}
	for i, p := range x.Proofs {
		if i%3 != 0 {
			h.Generations = append(h.Generations, CaptureGeneration{p.Generation, p.Commitment, p.At})
		}
	}
	x.about(h)
}
func TestRolloverChild1917(t *testing.T) {
	dir := os.Getenv("ZS_DOT_1917_CHILD")
	if dir == "" {
		return
	}
	cut, e := strconv.Atoi(os.Getenv("ZS_DOT_1917_CUT"))
	if e != nil {
		t.Fatal(e)
	}
	p, r, _, e := openGeneration1917(dir)
	if e != nil {
		t.Fatal(e)
	}
	scope1917(r, os.Getenv("ZS_DOT_1917_MODE"))
	if _, e = publishGeneration1917(dir, p.Generation+1, r, cut); e != nil {
		t.Fatal(e)
	}
}
func TestProofRollover1917(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, mode := range []string{"compact", "retain", "reset"} {
		for cut := 0; cut <= 7; cut++ {
			dir := t.TempDir()
			r := &replicaRecord{Format: "zeros3-replica", Version: 1, Series: "reference", Replica: "old test store"}
			for g := uint64(1); g <= 256; g++ {
				p := proof1917(g)
				r.add(&p)
			}
			p, e := publishGeneration1917(dir, 1, r, 0)
			ok(e)
			for g := uint64(257); g <= 320; g++ {
				v := proof1917(g)
				ok(appendEvent1917(dir, p, g-256, v))
				r.add(&v)
			}
			old := *r
			old.Proofs = slices.Clone(r.Proofs)
			next := old
			next.Proofs = slices.Clone(old.Proofs)
			scope1917(&next, mode)
			_, got, n, e := openGeneration1917(dir)
			ok(e)
			if n != 64 || !reflect.DeepEqual(got, &old) {
				t.Fatal("pre-rollover checkpoint")
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestRolloverChild1917$")
			cmd.Env = append(os.Environ(), "ZS_DOT_1917_CHILD="+dir, "ZS_DOT_1917_CUT="+strconv.Itoa(cut), "ZS_DOT_1917_MODE="+mode)
			o, e := cmd.CombinedOutput()
			if cut == 0 {
				if e != nil {
					t.Fatal(e, string(o))
				}
			} else {
				exit, yes := e.(*exec.ExitError)
				if !yes || exit.ExitCode() != 70+cut {
					t.Fatal("actual process cut", cut, e, string(o))
				}
			}
			active, state, seq, e := openGeneration1917(dir)
			ok(e)
			want := &old
			wantGen := uint64(1)
			if cut == 0 || cut >= 6 {
				want = &next
				wantGen = 2
			}
			if active.Generation != wantGen || !reflect.DeepEqual(want, state) {
				t.Fatal("opened incorrect state", mode, cut, active.Generation, wantGen)
			}
			if _, e = os.Stat(baseName1917(dir, 1)); e != nil {
				t.Fatal("older checkpoint lost", e)
			}
			if _, e = os.Stat(logName1917(dir, 1)); e != nil {
				t.Fatal("older log lost", e)
			}
			v := proof1917(321)
			w := v
			want.add(&w)
			ok(appendEvent1917(dir, active, seq+1, v))
			_, again, seq2, e := openGeneration1917(dir)
			ok(e)
			if seq2 != seq+1 || !reflect.DeepEqual(again, want) {
				t.Fatal("post-cut event replay", mode, cut)
			}
			files, e := os.ReadDir(dir)
			ok(e)
			var size int64
			for _, f := range files {
				if st, e := os.Stat(filepath.Join(dir, f.Name())); e == nil {
					size += st.Size()
				}
			}
			t.Logf("mode=%s actualProcessCut=%d openedGeneration=%d exactRows=%d newEvents=%d retainedFileBytes=%d", mode, cut, active.Generation, len(again.Proofs), seq2, size)
		}
	}
}
