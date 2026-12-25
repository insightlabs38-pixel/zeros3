package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func cpu890() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogTierTargetsNative890(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_890_ROOT")
	names := []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "dex111-corpus/calendar-25.dex", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"}
	var data [][]byte
	for _, f := range names {
		b, e := os.ReadFile(filepath.Join(root, f))
		if e != nil {
			t.Fatal(e)
		}
		data = append(data, b)
	}
	for _, count := range []int{128, 1024} {
		if count == 1024 && os.Getenv("ZEROS3_890_RACE_SMALL") != "" {
			continue
		}
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			dir := t.TempDir()
			old := smallObjectSegments
			smallObjectSegments = false
			defer func() { smallObjectSegments = old }()
			must := func(e error) {
				if e != nil {
					t.Fatal(e)
				}
			}
			wanted := map[string][]byte{}
			for i := 0; i < 4; i++ {
				s, e := OpenStore(dir)
				must(e)
				if i == 0 {
					must(s.CreateBucket("b"))
				}
				n := count
				if i == 3 {
					n = count / 4
				}
				for j := 0; j < n; j++ {
					k := fmt.Sprintf("t%d-%05d", i, j)
					size := 1024 + (j%7)*1024
					at := (j*8191 + i*7019) % (len(data[i]) - size)
					body := data[i][at : at+size]
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					must(e)
					wanted[k] = body
				}
				must(s.Close())
				if i < 3 {
					co := defaultCompactOptions()
					co.TargetBytes = 256 << 10
					co.MinBytes = 1
					co.Compress = false
					co.Tier = tier(i)
					co.PackSmall = true
					cr, e := compactStore(dir, co)
					must(e)
					if cr.PacksWritten == 0 {
						t.Fatal("real tier packs", i)
					}
					t.Logf("fixture890 tier=%d packs=%d records=%d bytes=%d", i, cr.PacksWritten, cr.ChunksPacked, cr.PackBytes)
				}
			}
			s, e := OpenStore(dir)
			must(e)
			defer s.Close()
			for j := 0; j < count; j += 17 {
				k := fmt.Sprintf("t%d-%05d", j%3, j)
				must(s.DeleteObject("b", k))
				delete(wanted, k)
			}
			keep := 0
			pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
			must(e)
			must(s.ApplyHistoryPrune(&pr))
			// Add retained historical data through native ordinary operations.
			k := "t0-00001"
			body := data[3][100:4900]
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
			}
			done()
			must(e)
			wanted[k] = body
			up, e := s.CreateMultipartUpload("b", "pending", "", nil)
			must(e)
			part := data[0][500 : 500+(16<<10)]
			done = s.beginOp()
			e = s.requireUpload("b", "pending", up)
			if e == nil {
				ing, e = s.ingestStream(bytes.NewReader(part), true, ingestOptions{size: int64(len(part))})
				if e == nil {
					_, e = s.commitPart("b", "pending", up, 1, ing)
				}
			}
			done()
			must(e)
			pol := tierPolicy{rules: []tierPolicyRule{
				{Scope: "current", Bucket: "b", Prefix: "t1-", Tier: "warm"},
				{Scope: "current", Bucket: "b", Prefix: "t2-", Tier: "cold"},
				{Scope: "current", Bucket: "b", Prefix: "t3-", Tier: "cold"},
			}}
			var oracle []byte
			var stockPlan RebalanceResult
			for rep := 0; rep < 8 && (rep == 0 || os.Getenv("ZEROS3_890_RACE_SMALL") == ""); rep++ {
				for j := 0; j < 2; j++ {
					mode := (j + rep) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at, c := time.Now(), cpu890()
					tg, rr, e := s.rebalanceTargets(pol, mode == 0)
					if mode == 1 && (rr.ReferencedChunks != nil || rr.ChunkLength != nil) {
						t.Fatal("unexpected materialized text maps")
					}
					must(e)
					report, e := s.rebalance(&rr, tg, rebalanceOptions{TargetBytes: 256 << 10})
					must(e)
					report.PolicyRules = len(pol.rules)
					used, wall := cpu890()-c, time.Since(at)
					runtime.ReadMemStats(&b)
					if !report.LiveSetOK || !report.DryRun || report.PacksTotal == 0 {
						t.Fatal("exact native dry plan", report)
					}
					wire, e := json.Marshal(report)
					must(e)
					var human bytes.Buffer
					printRebalanceHuman(&human, report)
					wire = append(wire, human.Bytes()...)
					if oracle == nil {
						oracle = bytes.Clone(wire)
						stockPlan = report
					} else if !bytes.Equal(oracle, wire) {
						t.Fatal("native exact rebalance report", string(oracle), string(wire))
					}
					n := len(tg.want) + len(tg.binaryWant)
					t.Logf("tiertarget890 count=%d rep=%d mode=%d targets=%d packs=%d alloc=%d cpu=%s wall=%s", count, rep, mode, n, report.PacksTotal, b.TotalAlloc-a.TotalAlloc, used, wall)
				}
			}
			for k, w := range wanted {
				_, sm, e := s.headServed("b", k)
				must(e)
				got, e := s.readServedRange(sm, 0, int64(len(w)))
				if e != nil || !bytes.Equal(got, w) {
					t.Fatal("original complete body", k, e)
				}
			}
			deep, e := s.Verify(true)
			if e != nil || !deep.OK() {
				t.Fatal("native deep", e, deep.Issues)
			}

			must(s.Close())
			for _, r := range pol.rules {
				_, e := tierPolicySet(dir, r)
				must(e)
			}
			got, e := tierRebalance(dir, rebalanceOptions{TargetBytes: 256 << 10})
			must(e)
			b, e := json.Marshal(got)
			must(e)
			a, e := json.Marshal(stockPlan)
			must(e)
			if !bytes.Equal(a, b) {
				t.Fatal("actual offline entry point", string(a), string(b))
			}

		})
	}
}

func TestBacklogTierTargetsRootMix890(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	must(s.CreateBucket("b"))
	root := os.Getenv("ZEROS3_BACKLOG_890_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	must(e)
	big := make([]byte, 32<<20)
	for i := 0; i < len(big); {
		i += copy(big[i:], raw)
	}
	ent, e := s.appendObject(appendRequest{bucket: "b", key: "paged", size: int64(len(big))}, bytes.NewReader(big))
	must(e)
	data, e := s.loadManifestBytes(ent.manifestUUID, ent.manifestSHA256)
	must(e)
	if !isPagedManifest(data) {
		t.Fatal("paged control not actually paged")
	}
	// Separate structural representation and native authority pin from actual data.
	gz, e := os.ReadFile(filepath.Join(root, "elf116-corpus", "zstd-1.5.5.tar.gz"))
	must(e)
	put := func(k string, b []byte) manifestV1 {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		must(e)
		ent, _, e := s.headServed("b", k)
		must(e)
		m, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
		must(e)
		return m
	}
	man := put("represented.gz", gz)
	must(s.repBuild(man))
	p, e := s.loadRepRoot(man.ManifestUUID)
	must(e)
	if p == nil {
		t.Fatal("actual representation root missing")
	}
	pinBody := raw[:min(len(raw), 256<<10)]
	man = put("pin", pinBody)
	must(s.authEnsurePin(&authObj{sha: sha256.Sum256(pinBody), man: man, bucket: "b", key: "pin"}))
	rec, e := s.authLoad(sha256.Sum256(pinBody))
	must(e)
	if rec == nil || rec.Form != authFormPin {
		t.Fatal("actual pin missing")
	}
	entries, e := s.captureSnapshotEntries("b", "")
	must(e)
	must(s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}))
	// Current and historical references disagree about tier, including snapshot and authority pin roots.
	_ = put("pin", raw[len(raw)-len(pinBody):])
	pol := tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Prefix: "represented", Tier: "warm"}}}
	a, ra, e := s.rebalanceTargets(pol, true)
	must(e)
	b, rb, e := s.rebalanceTargets(pol, false)
	must(e)
	if !ra.OK() || !rb.OK() || ra.listNodes == nil || ra.listNodes.len() == 0 || ra.RepRoots == 0 || ra.SnapshotRootCount == 0 || !ra.authPresent || !rb.authPresent {
		t.Fatal("root mix not exercised", ra.OK(), rb.OK(), ra.RepRoots, ra.SnapshotRootCount, ra.authPresent)
	}
	// Check exact native live reference and length tables, including map materialization only on independent oracle copy.
	rb.materializeChunkMaps()
	if !reflect.DeepEqual(ra.ReferencedChunks, rb.ReferencedChunks) || !reflect.DeepEqual(ra.ChunkLength, rb.ChunkLength) || !reflect.DeepEqual(ra.ManifestSHA, rb.ManifestSHA) || !reflect.DeepEqual(ra.Issues, rb.Issues) {
		t.Fatal("exact root proof changed")
	}
	rb.ReferencedChunks, rb.ChunkLength, rb.ValidChunks = nil, nil, nil
	ra2, e := s.rebalance(&ra, a, rebalanceOptions{TargetBytes: 256 << 10})
	must(e)
	rb2, e := s.rebalance(&rb, b, rebalanceOptions{TargetBytes: 256 << 10})
	must(e)
	if !reflect.DeepEqual(ra2, rb2) {
		t.Fatal("whole root mix plan changed", ra2, rb2)
	}
	for k, w := range map[string][]byte{"paged": big, "represented.gz": gz, "pin": raw[len(raw)-len(pinBody):]} {
		_, sm, e := s.headServed("b", k)
		must(e)
		got, e := s.readServedRange(sm, 0, int64(len(w)))
		must(e)
		if !bytes.Equal(got, w) {
			t.Fatal("original body", k)
		}
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal("native full deep", deep.Issues)
	}
	t.Logf("actual mixed roots: snapshot=%d history=%d rep=%d listNodes=%d authority=%t exact native reports", ra.SnapshotRootCount, ra.HistoricalRootCount, ra.RepRoots, ra.listNodes.len(), ra.authPresent)
}

func TestBacklogTierTargetsLexical890(t *testing.T) {
	p := tierPolicy{}
	a := &tierTargets{want: map[string]chunkWant{}}
	b := &tierTargets{want: map[string]chunkWant{}, binaryWant: map[[32]byte]chunkWant{}}
	sum := sha256.Sum256([]byte("native digest"))
	lo := fmt.Sprintf("%x", sum)
	hi := strings.ToUpper(lo)
	refs := []chunkRef{{SHA256: lo, Length: 16}, {SHA256: hi, Length: 16}}
	a.observer(p.resolver())(scopeHistory, "b", "k", refs)
	b.observeBinary(p.resolver())(scopeHistory, "b", "k", nil, refs)
	a.observer(p.resolver())(scopeCurrent, "b", "k", refs[:1])
	b.observeBinary(p.resolver())(scopeCurrent, "b", "k", &reachManifest{sums: sum[:], ends: []int64{16}}, nil)
	tbl := newDigestTable(1)
	tbl.put(sum, 16)
	old := reachabilityResult{tbl: tbl, ChunkLength: map[string]int64{lo: 16}}
	next := reachabilityResult{tbl: tbl}
	var r1, r2 RebalanceResult
	(&Store{}).summarizeTargets(&old, a, &r1)
	(&Store{}).summarizeTargets(&next, b, &r2)
	w1, ok1 := a.of(sum)
	w2, ok2 := b.of(sum)
	if !reflect.DeepEqual(r1, r2) || w1 != w2 || ok1 != ok2 || len(b.want) != 1 {
		t.Fatal("lexical identity report", r1, r2)
	}
}
