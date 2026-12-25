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
	"time"
)

func reuse340Safetensors(a, b []byte) []byte {
	h := map[string]any{"stable": map[string]any{"dtype": "F32", "shape": []int{len(a) / 4}, "data_offsets": []int{0, len(a)}}, "updated": map[string]any{"dtype": "F32", "shape": []int{len(b) / 4}, "data_offsets": []int{len(a), len(a) + len(b)}}}
	q, _ := json.Marshal(h)
	for len(q)%8 != 0 {
		q = append(q, ' ')
	}
	p := binary.LittleEndian.AppendUint64(nil, uint64(len(q)))
	p = append(p, q...)
	p = append(p, a...)
	return append(p, b...)
}

func reuse340Put(s *Store, bucket, key string, body []byte) (*objectEntry, error) {
	defer s.beginOp()()
	if e := s.HeadBucket(bucket); e != nil {
		return nil, e
	}
	ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
	if e != nil {
		return nil, e
	}
	return s.commitIngested(bucket, key, ing, "application/octet-stream", nil, putCondition{})
}
func TestBacklogReuse340(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	data, e := os.ReadFile(filepath.Join(root, "arrays108/fixtures/ersst-sst-dev-4-180.bin"))
	if e != nil || len(data) < 2<<20 {
		t.Fatal(e)
	}
	fixed := bytes.Clone(data[:1<<20])
	fixedSHA := sha256.Sum256(fixed)
	moving := bytes.Clone(data[1<<20 : 2<<20])
	var bodies [][]byte
	for r := 0; r < 5; r++ {
		for k := r * 400; k < len(moving); k += 4096 {
			moving[k] ^= byte(r + 1)
		}
		bodies = append(bodies, reuse340Safetensors(fixed, moving))
	}
	for _, reuse := range []bool{false, true} {
		t.Run(fmt.Sprint(reuse), func(t *testing.T) {
			backlogReuse340 = reuse
			defer func() { backlogReuse340 = false }()
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			s.setRepMode(repModePrefer)
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			var firstChild [32]byte
			var stableIDs = map[[32]byte]bool{}
			var unique = map[string]int64{}
			var total int64
			for i, p := range bodies {
				at := time.Now()
				ent, e := reuse340Put(s, "b", fmt.Sprintf("v/%d", i), p)
				dur := time.Since(at)
				if e != nil {
					t.Fatal(e)
				}
				rr, e := s.loadRepRoot(ent.manifestUUID)
				if e != nil {
					t.Fatal(e)
				}
				cl, e := s.repClosureOf(rr)
				if e != nil {
					t.Fatal(e)
				}
				var added int64
				for _, c := range cl.chunks {
					if _, ok := unique[c.SHA256]; !ok {
						unique[c.SHA256] = c.Length
						added += c.Length
					}
				}
				total += added
				src := s.newRepSource(rr.Descs, nil)
				env := &repEnv{Src: src, Limits: repProdLimits}
				call, e := env.open(rr.Rep)
				if e != nil || call.Rep.Kind != repKindModel {
					t.Fatal(e)
				}
				var seen int
				for j, m := range call.Rep.Members {
					if m.Role != repDerived || m.SHA != fixedSHA {
						continue
					}
					seen++
					c, e := call.child(j)
					if e != nil {
						t.Fatal(e)
					}
					hops, e := repModelHops(c)
					if e != nil {
						t.Fatal(e)
					}
					if i == 0 {
						firstChild = m.Child
					}
					stableIDs[m.Child] = true
					t.Logf("reuse=%v version=%d fixed_child=%x fixed_hops=%d matches_first=%v new_unique_closure=%d total_unique=%d put_wall=%s", reuse, i, m.Child, hops, m.Child == firstChild, added, total, dur)
				}
				if seen != 1 {
					t.Fatal("fixed tensor identity", seen)
				}
				src.close()
			}
			if reuse && len(stableIDs) != 1 {
				t.Fatal("exact fixed child not reused", len(stableIDs))
			}
			if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
				t.Fatal(e)
			}
			_, r, pb := s.packTotals()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			var readWall time.Duration
			for i, b := range bodies {
				ent, m, e := s.headServed("b", fmt.Sprintf("v/%d", i))
				if e != nil {
					t.Fatal(e)
				}
				at := time.Now()
				p, e := s.readServedRange(m, 0, ent.size)
				readWall += time.Since(at)
				if e != nil || !bytes.Equal(p, b) {
					t.Fatal("exact full native model", i, e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep native", e, v.Issues)
			}
			t.Logf("reuse=%v distinct_fixed_children=%d actual_pack_bytes=%d native_packed_records=%d entire_unique_logical_closure=%d full_read_wall=%s", reuse, len(stableIDs), pb, r, total, readWall)
		})
	}
}
