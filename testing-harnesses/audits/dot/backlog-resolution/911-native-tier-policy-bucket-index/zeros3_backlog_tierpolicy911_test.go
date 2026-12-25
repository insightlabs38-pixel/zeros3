package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func stockResolver911(p tierPolicy) tierResolver {
	var rs tierResolver
	for _, r := range p.rules {
		sc, _ := parseScope(r.Scope)
		t, _ := parseTier(r.Tier)
		rank := [2]int{0, 0}
		if r.Bucket != "" {
			rank = [2]int{1, 0}
			if r.Prefix != "" {
				rank = [2]int{1, 1 + len(r.Prefix)}
			}
		}
		rs.rules[sc] = append(rs.rules[sc], resolvedRule{r.Bucket, r.Prefix, rank, t})
	}
	return rs
}
func cpu911() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogTierPolicy911(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_911_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	type item struct {
		b, k string
		data []byte
	}
	var items []item
	put := func(b, k string, data []byte) {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested(b, k, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		must(e)
	}
	for bi := 0; bi < 8; bi++ {
		b := fmt.Sprintf("b%02d", bi)
		must(s.CreateBucket(b))
		for j := 0; j < 256; j++ {
			k := fmt.Sprintf("grp-%03d/object-%05d", j%64, j)
			at := (bi*77777 + j*3163) % (len(raw) - 4096)
			data := raw[at : at+4096]
			put(b, k, data)
			items = append(items, item{b, k, data})
		}
	}
	for i := 0; i < len(items); i += 17 {
		it := &items[i]
		at := (i*7793 + 1521) % (len(raw) - 4096)
		it.data = raw[at : at+4096]
		put(it.b, it.k, it.data)
	}
	for bi := 0; bi < 2; bi++ {
		b := fmt.Sprintf("b%02d", bi)
		entries, e := s.captureSnapshotEntries(b, "")
		must(e)
		must(s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: b, Entries: entries}))
	}
	u, e := s.CreateMultipartUpload("b00", "grp-000/pending", "", nil)
	must(e)
	done := s.beginOp()
	ing, e := s.ingestStream(bytes.NewReader(raw[:16384]), true, ingestOptions{size: 16384})
	if e == nil {
		_, e = s.commitPart("b00", "grp-000/pending", u, 1, ing)
	}
	done()
	must(e)
	must(s.Close())
	co := defaultCompactOptions()
	co.MinBytes = 1
	co.TargetBytes = 512 << 10
	co.Compress = false
	co.PackSmall = true
	cr, e := compactStore(dir, co)
	must(e)
	if cr.PacksWritten == 0 {
		t.Fatal("actual source pack")
	}
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	for _, n := range []int{0, 8, 128, 4096} {
		for _, shape := range []string{"distributed", "onebucket"} {
			t.Run(fmt.Sprintf("%d-%s", n, shape), func(t *testing.T) {
				p := tierPolicy{}
				seen := map[[3]string]bool{}
				add := func(r tierPolicyRule) {
					z := r.selector()
					if !seen[z] {
						seen[z] = true
						p.rules = append(p.rules, r)
					}
				}
				tiers := []string{"hot", "warm", "cold"}
				for i := 0; i < n; i++ {
					b := fmt.Sprintf("b%02d", i%8)
					if shape == "onebucket" {
						b = "b00"
					}
					pre := fmt.Sprintf("grp-%03d/", (i/8)%64)
					if i >= 64 {
						pre += fmt.Sprintf("object-%05d", i)
					}
					if i%13 == 0 {
						pre = fmt.Sprintf("unused-%05d", i)
					}
					add(tierPolicyRule{Scope: "current", Bucket: b, Prefix: pre, Tier: tiers[i%3]})
				}
				if n > 0 {
					add(tierPolicyRule{Scope: "current", Tier: "warm"})
					add(tierPolicyRule{Scope: "history", Bucket: "b00", Tier: "hot"})
					add(tierPolicyRule{Scope: "snapshot", Bucket: "b00", Prefix: "grp-001/", Tier: "cold"})
					add(tierPolicyRule{Scope: "multipart", Bucket: "b00", Tier: "warm"})
				}
				p.canonicalize()
				var gold []byte
				for rep := 0; rep < 6; rep++ {
					for j := 0; j < 2; j++ {
						mode := (rep + j) % 2
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at, cpu := time.Now(), cpu911()
						tg := &tierTargets{want: map[string]chunkWant{}}
						var rs tierResolver
						if mode == 0 {
							rs = stockResolver911(p)
						} else {
							rs = p.resolver()
						}
						compile := cpu911() - cpu
						rr, e := s.computeReachabilityObserved(false, tg.observer(rs))
						must(e)
						res, e := s.rebalance(&rr, tg, rebalanceOptions{TargetBytes: 512 << 10})
						must(e)
						if !rr.OK() {
							t.Fatal("actual complete live proof", rr.Issues)
						}
						wall, spent := time.Since(at), cpu911()-cpu
						runtime.ReadMemStats(&b)
						res.PolicyRules = len(p.rules)
						wire, e := json.Marshal(res)
						must(e)
						var human bytes.Buffer
						printRebalanceHuman(&human, res)
						wire = append(wire, human.Bytes()...)
						if gold == nil {
							gold = bytes.Clone(wire)
						} else if !bytes.Equal(gold, wire) {
							t.Fatal("exact complete native report")
						}
						t.Logf("policy911 n=%d shape=%s actualrules=%d rep=%d mode=%d roots=%d history=%d snapshots=%d multipart=%d compile=%s cpu=%s wall=%s alloc=%d", n, shape, len(p.rules), rep, mode, rr.CurrentRootCount, rr.HistoricalRootCount, rr.SnapshotRootCount, rr.MultipartRootCount, compile, spent, wall, b.TotalAlloc-a.TotalAlloc)
					}
				}
			})
		}
	}
	for _, it := range items {
		_, sm, e := s.headServed(it.b, it.k)
		must(e)
		got, e := s.readServedRange(sm, 0, int64(len(it.data)))
		must(e)
		if !bytes.Equal(got, it.data) {
			t.Fatal("exact source data", it.k)
		}
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal("native deep", deep.Issues)
	}
}

func TestBacklogTierPolicyLexical911(t *testing.T) {
	for _, n := range []int{0, 1, 63, 64, 65, 1024} {
		p := tierPolicy{}
		tiers := []string{"hot", "warm", "cold"}
		for sc := range numScopes {
			add := func(bucket, prefix string, i int) {
				p.rules = append(p.rules, tierPolicyRule{Scope: sc.String(), Bucket: bucket, Prefix: prefix, Tier: tiers[i%3]})
			}
			add("", "", int(sc))
			add("b", "", 1)
			add("a", "", 2)
			for i := 0; i < n; i++ {
				add("b", strings.Repeat("x", i+1), i)
			}
			add("b", "é/", 0)
			add("b", "é/β", 2)
			add("c", "prefix", 0)
		}
		p.canonicalize()
		for shape := 0; shape < 2; shape++ {
			if shape == 1 {
				slices.Reverse(p.rules)
			}
			stock, actual := stockResolver911(p), p.resolver()
			for sc := range numScopes {
				for _, b := range []string{"", "a", "b", "c", "missing"} {
					for _, k := range []string{"", "x", "é", "é/βtail", "prefix", "xyz", strings.Repeat("x", n), strings.Repeat("x", n+5), strings.Repeat("x", n/2) + "y"} {
						if x, y := stock.resolve(sc, b, k), actual.resolve(sc, b, k); x != y {
							t.Fatalf("n=%d shape=%d scope=%s bucket=%q keylen=%d stock=%v actual=%v", n, shape, sc, b, len(k), x, y)
						}
					}
				}
			}
		}
	}
}
