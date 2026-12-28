package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"testing"
)

func TestBacklogSealedUnitEconomics2709(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	var zipped bytes.Buffer
	zw, e := gzip.NewWriterLevel(&zipped, gzip.BestCompression)
	must(e)
	_, e = zw.Write(src)
	must(e)
	must(zw.Close())
	type corpus struct {
		name    string
		data    []byte
		updates int
	}
	const n = 1024
	const size = 1024
	panels := []corpus{{"actual-gzip-zero", zipped.Bytes(), 0}, {"actual-gzip-onepct", zipped.Bytes(), 10}, {"actual-gzip-fivepct", zipped.Bytes(), 51}}
	if len(zipped.Bytes()) < (n+128)*size {
		t.Fatal("actual compressed source too short", zipped.Len())
	}
	for _, panel := range panels {
		for _, mode := range []string{"split", "txn"} {
			t.Run(panel.name+"/"+mode, func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				t.Setenv("ZEROS3_PUBLICATION", mode)
				root := t.TempDir()
				s, e := OpenStore(root)
				must(e)
				must(s.CreateBucket("fixture"))
				must(s.KeepVersions("fixture"))
				bodies := make([][]byte, n)
				for i := 0; i < n; i++ {
					bodies[i] = panel.data[i*size : (i+1)*size]
					_, e = s.PutObject("fixture", fmt.Sprintf("src/%04d", i), bodies[i], "", nil)
					must(e)
				}
				for i := 0; i < panel.updates; i++ {
					bodies[i] = panel.data[(n+i)*size : (n+i+1)*size]
					_, e = s.PutObject("fixture", fmt.Sprintf("src/%04d", i), bodies[i], "", nil)
					must(e)
				}
				keep := 0
				pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", KeepLast: &keep})
				must(e)
				must(s.ApplyHistoryPrune(&pr))
				s.sealSegments()
				must(s.Close())
				measure := func(stage string) {
					r, e := OpenStore(root)
					must(e)
					defer r.Close()
					f, e := readStoreFormat(root)
					must(e)
					var key []byte
					if mode == "txn" {
						key, e = loadTxnKey(root)
						must(e)
					}
					tag := txnStoreTag(f.StoreID)
					rr, e := r.reachabilityScan(false, nil)
					must(e)
					if !rr.OK() {
						t.Fatal(rr.Issues)
					}
					live := rr.liveSet()
					var packBytes, alloc, unitBytes, unitLogical, deadBytes int64
					unitN, liveUnit, packN := 0, 0, 0
					for i, p := range r.packSnap().packs {
						if r.packSnap().isGone(uint32(i)) || p.open {
							continue
						}
						packN++
						alloc += allocatedBytes(p.path)
						info, _, e := verifyPackFileWhile(p.path, func(x packEntry, logical, _ []byte) bool {
							cost := int64(x.stored) + x.recHdr() + packIndexEntrySize
							if !isPackDict(x.codec) && !live.has(x.sha) {
								deadBytes += cost
							}
							if key != nil {
								if _, ok := decodeTxnUnit(key, tag, logical); ok {
									unitN++
									unitBytes += cost
									unitLogical += int64(x.logical)
									if live.has(x.sha) {
										liveUnit++
									}
								}
							}
							return true
						})
						must(e)
						packBytes += info.size
					}
					if liveUnit != 0 {
						t.Fatal("authenticated unit unexpectedly native live", liveUnit)
					}
					for i, want := range bodies {
						_, v, e := r.GetObject("fixture", fmt.Sprintf("src/%04d", i))
						must(e)
						if !bytes.Equal(v, want) {
							t.Fatal("actual native body", i)
						}
					}
					v, e := r.Verify(true)
					must(e)
					if !v.OK() {
						t.Fatal(v.Issues)
					}
					t.Logf("actual corpus=%s mode=%s stage=%s current=%d packs=%d stored=%d alloc=%d units=%d unit logical=%d unit record+index charge=%d dead record charge=%d", panel.name, mode, stage, n, packN, packBytes, alloc, unitN, unitLogical, unitBytes, deadBytes)
				}
				measure("sealed")
				_, e = gcCollect(root, true)
				must(e)
				opt := repackOptions{Tier: "all", TargetBytes: defaultPackTargetBytes, MaxLivePercent: defaultRepackMaxLivePercent, Compress: true, RawMinBenefit: archiveMinBenefit, Layout: layoutLocality}
				r, e := repackStore(root, opt)
				must(e)
				if !r.LiveSetOK {
					t.Fatal(r.Issues)
				}
				measure("normal-repack")
				opt.MaxLivePercent = 100
				opt.RawMinBenefit = 0
				r, e = repackStore(root, opt)
				must(e)
				if !r.LiveSetOK {
					t.Fatal(r.Issues)
				}
				measure("forced-partly-dead-repack")
			})
		}
	}
}
