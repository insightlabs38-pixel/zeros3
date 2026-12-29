package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeBudgetPartition3883(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var files []struct {
		Name, Path, SHA string
		Size            int64
		Queries         []struct {
			Group, Cols int
			Ranges      []struct {
				Offset, Length int64
				SHA            string
			}
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3837/out/producer.json")
	must(e)
	must(json.Unmarshal(raw, &files))
	if len(files) != 5 {
		t.Fatal("actual Arrow count")
	}
	dir := t.TempDir()
	for _, x := range files {
		b, e := os.ReadFile(x.Path)
		must(e)
		if int64(len(b)) != x.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("source identity")
		}
		must(os.WriteFile(filepath.Join(dir, x.Name), b, 0600))
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir(dir, "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	root, e := w.Commit()
	must(e)
	must(w.Close())
	must(os.RemoveAll(dir))
	type group struct {
		q                    []FileTreeProofRange
		shas                 []string
		pieces               map[[32]byte]int64
		header, output, wire int64
	}
	var groups []group
	var fixed int64
	var largest, totalSingles, maxOutput, totalOutput int64
	// Measure actual complete native proof envelopes, not a synthetic trace.
	for _, x := range files {
		for _, g := range x.Queries {
			if g.Cols > 8 {
				continue
			}
			a := group{pieces: map[[32]byte]int64{}}
			for _, r := range g.Ranges {
				a.q = append(a.q, FileTreeProofRange{"/" + x.Name, r.Offset, r.Length})
				a.shas = append(a.shas, r.SHA)
				a.output += r.Length
			}
			wire, e := s.FileTreeRangeProof(root.Tree, root.Gen, a.q, 32<<20, a.output)
			must(e)
			verified, e := VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, a.q, wire, int64(len(wire)), a.output)
			must(e)
			for i, v := range verified {
				if !v.Found || fmt.Sprintf("%x", sha256.Sum256(v.Data)) != a.shas[i] {
					t.Fatal("single actual range", i)
				}
			}
			prefix, e := ftProofRequest(a.q, 32<<20, a.output)
			must(e)
			a.header = int64(len(prefix) - 12)
			pos := len(prefix)
			rn := int(binary.LittleEndian.Uint32(wire[pos:]))
			pos += 4 + rn
			n := int(binary.LittleEndian.Uint32(wire[pos:]))
			pos += 4
			f := int64(pos) - a.header
			if fixed == 0 {
				fixed = f
			}
			if fixed != f {
				t.Fatal("fixed header mismatch")
			}
			for j := 0; j < n; j++ {
				id := [32]byte(wire[pos : pos+32])
				ln := int(binary.LittleEndian.Uint32(wire[pos+32:]))
				pos += 36 + ln
				a.pieces[id] = int64(36 + ln)
			}
			if pos != len(wire) {
				t.Fatal("measure envelope")
			}
			a.wire = int64(len(wire))
			largest = max(largest, a.wire)
			maxOutput = max(maxOutput, a.output)
			totalSingles += a.wire
			totalOutput += a.output
			groups = append(groups, a)
		}
	}
	if len(groups) < 10 {
		t.Fatal("insufficient actual group geometry")
	}
	t.Logf("actual ordinary proof groups=%d fixed=%d single total=%d largest=%d max group output=%d total output=%d", len(groups), fixed, totalSingles, largest, maxOutput, totalOutput)
	var lastWire []byte
	var lastQ []FileTreeProofRange
	var lastO int64
	for _, order := range []string{"source", "round-robin"} {
		ordered := append([]group(nil), groups...)
		if order == "round-robin" {
			ordered = ordered[:0]
			for start := 0; start < 5; start++ {
				for i := start; i < len(groups); i += 5 {
					ordered = append(ordered, groups[i])
				}
			}
		}
		for _, capWire := range []int64{largest, largest + (128 << 10), largest * 2, largest * 4, 32 << 20} {
			for _, capOut := range []int64{maxOutput * 2, totalOutput} {
				var count int
				var total, peak int64
				for at := 0; at < len(ordered); {
					pieces := map[[32]byte]int64{}
					var head, out int64
					end := at
					for end < len(ordered) {
						a := ordered[end]
						growth := a.header
						for id, n := range a.pieces {
							if _, ok := pieces[id]; !ok {
								growth += n
							}
						}
						if fixed+head+growth > capWire || out+a.output > capOut {
							break
						}
						for id, n := range a.pieces {
							pieces[id] = n
						}
						head += growth
						out += a.output
						end++
					}
					if end == at {
						t.Fatal("single partition infeasible despite measured cap")
					}
					var q []FileTreeProofRange
					var want []string
					for _, a := range ordered[at:end] {
						q = append(q, a.q...)
						want = append(want, a.shas...)
					}
					wire, e := s.FileTreeRangeProof(root.Tree, root.Gen, q, capWire, capOut)
					must(e)
					if int64(len(wire)) != fixed+head {
						t.Fatalf("predicted=%d actual=%d", fixed+head, len(wire))
					}
					got, e := VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, q, wire, capWire, capOut)
					must(e)
					for i, v := range got {
						if !v.Found || fmt.Sprintf("%x", sha256.Sum256(v.Data)) != want[i] {
							t.Fatal("partition actual range", i)
						}
					}
					count++
					total += int64(len(wire))
					peak = max(peak, int64(len(wire)))
					at = end
					lastWire, lastQ, lastO = wire, q, capOut
				}
				t.Logf("%s capWire=%d capOutput=%d envelopes=%d total=%d peak=%d exact actual verified", order, capWire, capOut, count, total, peak)
			}
		}
	}
	must(s.FileTreeDelete(root.Tree))
	_, e = VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, lastQ, lastWire, int64(len(lastWire)), lastO)
	must(e)
}
