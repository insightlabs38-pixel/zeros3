package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"
)

type rangeShardDesc5025 struct {
	Epoch, Rows int
	Ranges      []string
	Owners      []int
	LogicalSHA  string
}

func shaRange5025(rows map[string][]byte) string {
	keys := make([]string, 0, len(rows))
	for k := range rows {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	h.Write([]byte("ZeroS3 range partition reference v1\x00"))
	for _, k := range keys {
		h.Write([]byte(k))
		h.Write([]byte{0})
		sum := sha256.Sum256(rows[k])
		h.Write(sum[:])
	}
	return hex.EncodeToString(h.Sum(nil))
}
func readRecords5025(t *testing.T, s *Store, id string, gen uint64) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	rd, e := s.RecordsOpen(id, gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	after := ""
	for {
		next, e := rd.Scan(RecordsScan{Limit: 1024, After: after, Values: true}, func(r Record) error {
			if sha256.Sum256(r.Value) != r.SHA256 {
				return fmt.Errorf("value identity")
			}
			if _, ok := out[r.Key]; ok {
				return fmt.Errorf("duplicate")
			}
			out[r.Key] = bytes.Clone(r.Value)
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
		if next == "" {
			break
		}
		if next <= after {
			t.Fatal("nonprogress")
		}
		after = next
	}
	return out
}
func TestCapturedPartitionCatalog5025(t *testing.T) {
	root := os.Getenv("ZS_RANGE5025")
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	var ids []string
	var heads []*RecordsRoot
	plans := []CaptureMember{}
	for i := 0; i < 5; i++ {
		r, e := s.RecordsCreate("partition")
		if e != nil {
			t.Fatal(e)
		}
		ids = append(ids, r.ID)
		heads = append(heads, r)
		name := fmt.Sprintf("shard%d", i)
		if i == 4 {
			name = "catalog"
		}
		plans = append(plans, CaptureMember{Name: name, Kind: "records", ID: r.ID})
	}
	state := make([]map[string][]byte, 4)
	for i := range state {
		state[i] = map[string][]byte{}
	}
	var captures []*CaptureResult
	series := newUUIDv7()
	oracle := map[uint64]rangeShardDesc5025{}
	check := func(c *CaptureResult) {
		t.Helper()
		d := oracle[c.Generation]
		var all = map[string][]byte{}
		if len(c.Members) != 5 {
			t.Fatal("members")
		}
		members := map[string]CaptureMember{}
		for _, m := range c.Members {
			if _, ok := members[m.Name]; ok {
				t.Fatal("duplicate member")
			}
			members[m.Name] = m
		}
		catalog, ok := members["catalog"]
		if !ok || catalog.ID != ids[4] {
			t.Fatal("catalog identity")
		}
		desc := readRecords5025(t, s, catalog.ID, catalog.Generation)
		var got rangeShardDesc5025
		if e := json.Unmarshal(desc["descriptor"], &got); e != nil || got.Epoch != d.Epoch || got.Rows != d.Rows || got.LogicalSHA != d.LogicalSHA || !slices.Equal(got.Ranges, d.Ranges) || !slices.Equal(got.Owners, d.Owners) {
			t.Fatal("descriptor", got, d, e)
		}
		for i := 0; i < 4; i++ {
			m, ok := members[fmt.Sprintf("shard%d", i)]
			if !ok || m.ID != ids[i] {
				t.Fatal("identity")
			}
			rows := readRecords5025(t, s, m.ID, m.Generation)
			for k, v := range rows {
				if d.Owners[sort.Search(len(d.Ranges), func(j int) bool { return d.Ranges[j] > k })] != i {
					t.Fatal("routing", i, k)
				}
				if _, ok := all[k]; ok {
					t.Fatal("duplicate across roots")
				}
				all[k] = v
			}
		}
		if len(all) != d.Rows || shaRange5025(all) != d.LogicalSHA {
			t.Fatal("compound exact", len(all), d)
		}
	}
	for _, ep := range []int{1, 4, 8, 12} {
		descriptor, e := os.ReadFile(filepath.Join(root, fmt.Sprintf("epoch%d-descriptor.json", ep)))
		if e != nil {
			t.Fatal(e)
		}
		var d rangeShardDesc5025
		if e = json.Unmarshal(descriptor, &d); e != nil || d.Epoch != ep {
			t.Fatal(e, d)
		}
		next := make([]map[string][]byte, 4)
		for i := range next {
			next[i] = map[string][]byte{}
		}
		f, e := os.Open(filepath.Join(root, fmt.Sprintf("epoch%d-rows.jsonl.gz", ep)))
		if e != nil {
			t.Fatal(e)
		}
		gz, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		sc := bufio.NewScanner(gz)
		for sc.Scan() {
			var r struct {
				Key, Value string
				Owner      int
			}
			if e = json.Unmarshal(sc.Bytes(), &r); e != nil || r.Owner < 0 || r.Owner >= 4 {
				t.Fatal(e, r)
			}
			next[r.Owner][r.Key] = []byte(r.Value)
		}
		if e = sc.Err(); e != nil {
			t.Fatal(e)
		}
		gz.Close()
		f.Close()
		for i := 0; i < 4; i++ {
			ops := []RecordOp{}
			for k, v := range next[i] {
				if !bytes.Equal(v, state[i][k]) {
					ops = append(ops, RecordOp{Op: "put", Key: k, Value: v})
				}
			}
			for k := range state[i] {
				if _, ok := next[i][k]; !ok {
					ops = append(ops, RecordOp{Op: "delete", Key: k})
				}
			}
			if len(ops) > 0 {
				r, e := s.RecordsCommit(ids[i], &RecordBatch{Expect: heads[i].Gen, Ops: ops})
				if e != nil {
					t.Fatal(e)
				}
				heads[i] = r.Root
			}
			// The previous published capture remains exact despite advancing only one direct head.
			if i == 0 && len(captures) > 0 {
				check(captures[len(captures)-1])
			}
		}
		cur, e := s.RecordsCommit(ids[4], &RecordBatch{Expect: heads[4].Gen, Ops: []RecordOp{{Op: "put", Key: "descriptor", Value: descriptor}}})
		if e != nil {
			t.Fatal(e)
		}
		heads[4] = cur.Root
		q := CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), New: len(captures) == 0, Name: "partition"}
		if q.New {
			q.Members = plans
		}
		c, e := s.CaptureTake(q, func() {})
		if e != nil {
			t.Fatal(e)
		}
		captures = append(captures, c)
		oracle[c.Generation] = d
		if _, e = s.CaptureVerify(c.Series, c.Generation); e != nil {
			t.Fatal(e)
		}
		check(c)
		state = next
		t.Logf("epoch=%d captured_gen=%d records=%d logical_sha=%s members=%d exact=true", ep, c.Generation, d.Rows, d.LogicalSHA, len(c.Members))
	}
	for _, id := range ids {
		if _, e = s.RecordsRetain(id, 1); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range captures {
		if _, e = s.CaptureVerify(c.Series, c.Generation); e != nil {
			t.Fatal(e)
		}
		check(c)
	}
}
