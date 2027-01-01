package sidecar

import (
	"bufio"
	"compress/gzip"
	"encoding/hex"
	"encoding/json"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func mustDigest(t *testing.T, s string) (d digest) {
	b, e := hex.DecodeString(s)
	if e != nil || len(b) != 32 {
		t.Fatal(s, e)
	}
	copy(d[:], b)
	return
}
func TestActualCoalescedSidecar5015(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_SIDECAR_ORACLE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	type ref struct {
		Kind, Label, Mode, Root                           string
		Nodes, All_retained_nodes                         int
		Current_bytes, All_retained_bytes, New_ever_bytes int64
	}
	oracle := map[string]ref{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var r ref
		if e = json.Unmarshal(sc.Bytes(), &r); e != nil {
			t.Fatal(e)
		}
		if r.Mode == "radix" {
			oracle[r.Label] = r
		}
	}
	if e = sc.Err(); e != nil || len(oracle) != 5 {
		t.Fatal(e, oracle)
	}
	labels := []string{"base", "scatter32", "dense32", "mixed512", "revert"}
	batches := map[string][]operation{}
	for _, label := range labels {
		fd, e := os.Open(filepath.Join(os.Getenv("ZS_SIDECAR_INPUT"), label+".jsonl.gz"))
		if e != nil {
			t.Fatal(e)
		}
		gz, e := gzip.NewReader(fd)
		if e != nil {
			t.Fatal(e)
		}
		s := bufio.NewScanner(gz)
		for s.Scan() {
			var r struct {
				Key   string
				Value *string
			}
			if e = json.Unmarshal(s.Bytes(), &r); e != nil {
				t.Fatal(e)
			}
			k, e := hex.DecodeString(r.Key)
			if e != nil {
				t.Fatal(e)
			}
			var v digest
			if r.Value != nil {
				v = mustDigest(t, *r.Value)
			}
			batches[label] = append(batches[label], makeOp(string(k), v, r.Value == nil))
		}
		if e = s.Err(); e != nil {
			t.Fatal(e)
		}
		gz.Close()
		fd.Close()
	}
	for rep := 0; rep < 5; rep++ {
		t0 := newSidecar()
		want := map[string]digest{}
		for _, label := range labels {
			ops := append([]operation(nil), batches[label]...)
			rnd := rand.New(rand.NewSource(int64(7919 + rep)))
			rnd.Shuffle(len(ops), func(i, j int) { ops[i], ops[j] = ops[j], ops[i] })
			for _, o := range ops {
				if o.remove {
					delete(want, o.key)
				} else {
					want[o.key] = o.value
				}
			}
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			if e = t0.apply(ops); e != nil {
				t.Fatal(e)
			}
			r, e := t0.commit()
			if e != nil {
				t.Fatal(e)
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&after)
			check := oracle[label]
			if t0.root.hash != mustDigest(t, check.Root) || r.bytes != check.New_ever_bytes || r.discarded != 0 {
				t.Fatal(label, r, check)
			}
			seen, leaves, total, e := t0.verify()
			if e != nil || len(seen) != check.Nodes || total != check.Current_bytes || len(leaves) != len(want) || len(t0.published) != check.All_retained_nodes {
				t.Fatal(label, e, len(seen), total, len(leaves))
			}
			for k, v := range want {
				if leaves[k] != v {
					t.Fatal("leaf", k)
				}
			}
			var allBytes int64
			for _, n := range t0.published {
				allBytes += int64(len(n.wire))
			}
			if allBytes != check.All_retained_bytes {
				t.Fatal(allBytes, check.All_retained_bytes)
			}
			t.Logf("rep=%d label=%s ops=%d root=%x new_nodes=%d new_bytes=%d encode_nodes=%d encode_bytes=%d alloc=%d elapsed_ns=%d exact=true", rep, label, len(ops), t0.root.hash, r.nodes, r.bytes, t0.encoded, t0.encodedBytes, after.TotalAlloc-before.TotalAlloc, elapsed.Nanoseconds())
		}
	}
}
