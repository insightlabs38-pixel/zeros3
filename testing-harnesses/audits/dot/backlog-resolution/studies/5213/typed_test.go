package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestTyped5211(t *testing.T) {
	dir := os.Getenv("ZS_TYPED5211")
	f, e := os.Open(os.Getenv("ZS_EXPECT5211"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	h := sha256.Sum256([]byte(dir))
	s := &Store{dir}
	sc := bufio.NewScanner(f)
	n := 0
	extra := 0
	for sc.Scan() {
		var w struct {
			Snapshot, Seq int64
			Files         map[string][]json.RawMessage
		}
		if e = json.Unmarshal(sc.Bytes(), &w); e != nil {
			t.Fatal(e)
		}
		p, e := s.TableV3LocalPlan("portable-typed", IcebergV3LocalPlanOptions{Gen: 1, Metadata: metadata5208(t, dir), RootCommitment: hex.EncodeToString(h[:]), Snapshot: w.Snapshot})
		if e != nil {
			t.Fatal(e)
		}
		if len(p.Data) != len(w.Files) || p.Sequence != w.Seq {
			t.Fatal("plan size")
		}
		localExtra := 0
		for _, a := range p.Data {
			row := w.Files[filepath.Base(a.Path)]
			if len(row) != 4 {
				t.Fatal("missing row")
			}
			var rid *int64
			var ds, fs int64
			var want []string
			for i, d := range []any{&rid, &ds, &fs, &want} {
				if e = json.Unmarshal(row[i], d); e != nil {
					t.Fatal(e)
				}
			}
			if !equalPointer5208(a.FirstRowID, rid) || a.DataSequence != ds || a.FileSequence != fs {
				t.Fatal("sequence or first ID")
			}
			var got []string
			for _, d := range a.Deletes {
				got = append(got, filepath.Base(d.Path))
			}
			slices.Sort(got)
			for _, d := range want {
				if !slices.Contains(got, d) {
					t.Fatal("missing true candidate", a.Path, d)
				}
			}
			for _, d := range got {
				if !slices.Contains(want, d) {
					if !a.ConservativePartition {
						t.Fatal("unmarked extra", a.Path, d)
					}
					localExtra++
					t.Logf("seq=%d extra conservative candidate %s -> %s", p.Sequence, a.Path, d)
				}
			}
		}
		n++
		extra += localExtra
		t.Logf("seq=%d files=%d candidates=%d extra=%d no false exclusion", p.Sequence, len(p.Data), p.CandidateCount, localExtra)
	}
	if sc.Err() != nil || n != 3 || extra != 0 {
		t.Fatal("fixture coverage/observed conservative extras", n, extra, sc.Err())
	}
}
