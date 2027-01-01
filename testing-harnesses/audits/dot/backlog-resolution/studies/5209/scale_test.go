package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestScale5209(t *testing.T) {
	dir := os.Getenv("ZS_SCALE5209")
	f, e := os.Open(os.Getenv("ZS_EXPECT5209"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	s := &Store{dir}
	h := sha256.Sum256([]byte(dir))
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		var w struct {
			Snapshot, Seq, Files, Attached, Entries int64
			MetadataBytes                           int64 `json:"metadata_bytes"`
			Digest                                  string
		}
		if e = json.Unmarshal(sc.Bytes(), &w); e != nil {
			t.Fatal(e)
		}
		opt := IcebergV3LocalPlanOptions{Gen: 1, Metadata: metadata5208(t, dir), RootCommitment: hex.EncodeToString(h[:]), Snapshot: w.Snapshot}
		start := time.Now()
		p, e := s.TableV3LocalPlan("portable-scale-not-native", opt)
		if e != nil {
			t.Fatal(e)
		}
		lines := make([]string, 0, len(p.Data))
		attached := 0
		for _, a := range p.Data {
			rid := "null"
			if a.FirstRowID != nil {
				rid = fmt.Sprint(*a.FirstRowID)
			}
			if a.ConservativePartition {
				t.Fatal("unexpected conservative integer partition")
			}
			d := make([]string, 0, len(a.Deletes))
			for _, x := range a.Deletes {
				d = append(d, filepath.Base(x.Path))
			}
			slices.Sort(d)
			attached += len(d)
			lines = append(lines, fmt.Sprintf("%s\t%s\t%d\t%d\t%d\t%s\n", filepath.Base(a.Path), rid, a.DataSequence, a.FileSequence, a.Spec, strings.Join(d, "+")))
		}
		slices.Sort(lines)
		dig := sha256.Sum256([]byte(strings.Join(lines, "")))
		if p.Sequence != w.Seq || int64(len(p.Data)) != w.Files || int64(attached) != w.Attached || p.CandidateCount != attached || int64(p.Entries) != w.Entries || p.MetadataBytes != w.MetadataBytes || hex.EncodeToString(dig[:]) != w.Digest {
			t.Fatalf("scale plan mismatch seq=%d files=%d attached=%d entries=%d bytes=%d digest=%x expected=%+v", p.Sequence, len(p.Data), attached, p.Entries, p.MetadataBytes, dig, w)
		}
		t.Logf("seq=%d exact files=%d candidates=%d manifest_entries=%d metadata_bytes=%d wall=%s", p.Sequence, len(p.Data), attached, p.Entries, p.MetadataBytes, time.Since(start))
		if w.Seq == 10 {
			opt.MaxCandidates = attached - 1
			if _, e = s.TableV3LocalPlan("portable-scale-not-native", opt); e == nil {
				t.Fatal("candidate budget not enforced")
			}
			opt.MaxCandidates = attached
			opt.MaxEntries = p.Entries - 1
			if _, e = s.TableV3LocalPlan("portable-scale-not-native", opt); e == nil {
				t.Fatal("entry budget not enforced")
			}
			opt.MaxEntries = p.Entries
			opt.MaxMetadataBytes = p.MetadataBytes - 1
			if _, e = s.TableV3LocalPlan("portable-scale-not-native", opt); e == nil {
				t.Fatal("metadata budget not enforced")
			}
			opt.MaxMetadataBytes = p.MetadataBytes
			if _, e = s.TableV3LocalPlan("portable-scale-not-native", opt); e != nil {
				t.Fatal("exact budgets", e)
			}
		}
		n++
	}
	if e = sc.Err(); e != nil || n != 10 {
		t.Fatal("input", n, e)
	}
}
