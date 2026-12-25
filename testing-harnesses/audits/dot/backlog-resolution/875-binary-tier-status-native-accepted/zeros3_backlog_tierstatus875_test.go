package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func (s *Store) stockTierStatus875(rr reachabilityResult) (TierStatusResult, error) {
	res := TierStatusResult{StoreFormatVersion: s.formatSnapshot().StoreFormatVersion, LiveSetOK: rr.OK()}
	scan, err := s.scanChunkFiles(rr.ReferencedChunks)
	if err != nil {
		return res, err
	}
	res.LooseChunks, res.LooseBytes = scan.totalCount, scan.totalBytes
	usages := s.packUsages(rr.live())
	held := map[string]int{}
	for _, u := range usages {
		held[u.ID]++
	}
	for t := range numTiers {
		var in []packUsage
		dups := 0
		for _, u := range usages {
			if u.tier == t {
				in = append(in, u)
				if held[u.ID] > 1 {
					dups++
				}
			}
		}
		st := TierStatus{Tier: t.String(), Root: tierRoot(s.root, t), Marker: "n/a", DuplicatePacks: dups, PackSummary: summarizePacks(in)}
		if t != tierHot {
			if err := checkTierRoot(s.root, s.formatSnapshot().StoreID, t); err != nil {
				st.Marker = "absent"
				if s.formatSnapshot().StoreFormatVersion >= storeFormatVersionTiers {
					st.Marker = err.Error()
				}
			} else {
				st.Marker = "ok"
			}
		}
		res.Tiers = append(res.Tiers, st)
	}
	return res, nil
}

func cpu875() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogTierStatusNative875(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_875_ROOT")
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
		if count == 1024 && os.Getenv("ZEROS3_875_RACE_SMALL") != "" {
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
					t.Logf("fixture875 tier=%d packs=%d records=%d bytes=%d", i, cr.PacksWritten, cr.ChunksPacked, cr.PackBytes)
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
			var oracle []byte
			for rep := 0; rep < 8 && (rep == 0 || os.Getenv("ZEROS3_875_RACE_SMALL") == ""); rep++ {
				for j := 0; j < 2; j++ {
					mode := (j + rep) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at, c := time.Now(), cpu875()
					var rr reachabilityResult
					var status TierStatusResult
					var e error
					if mode == 0 {
						rr, e = s.computeReachability(false)
						if e == nil {
							status, e = s.stockTierStatus875(rr)
						}
					} else {
						rr, e = s.reachabilityScan(false, nil)
						if e == nil {
							status, e = s.tierStatus(rr)
						}
					}
					must(e)
					used, wall := cpu875()-c, time.Since(at)
					runtime.ReadMemStats(&b)
					wire, e := json.Marshal(status)
					must(e)
					var human bytes.Buffer
					printTierStatusHuman(&human, status)
					wire = append(wire, human.Bytes()...)
					if oracle == nil {
						oracle = bytes.Clone(wire)
					} else if !bytes.Equal(wire, oracle) {
						t.Fatal("actual exact tier status report", string(wire), string(oracle))
					}
					if len(status.Tiers) != 3 || !status.LiveSetOK {
						t.Fatal("native tier report")
					}
					for _, tr := range status.Tiers {
						if tr.PackCount == 0 {
							t.Fatal("no actual packed objects", tr.Tier)
						}
					}
					t.Logf("tierstatus875 count=%d rep=%d mode=%d loose=%d alloc=%d cpu=%s wall=%s", count, rep, mode, status.LooseChunks, b.TotalAlloc-a.TotalAlloc, used, wall)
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
			rr, e := s.computeReachability(false)
			must(e)
			stock, e := s.stockTierStatus875(rr)
			must(e)
			must(s.Close())
			for _, mode := range []string{"json", "human"} {
				cmd := exec.Command(os.Args[0], "-test.run", "^TestBacklogTierStatusCLI875$")
				cmd.Env = append(os.Environ(), "ZEROS3_TIER875_CLI_DIR="+dir, "ZEROS3_TIER875_CLI_MODE="+mode)
				out, e := cmd.Output()
				must(e)
				if mode == "json" {
					var got TierStatusResult
					must(json.Unmarshal(out, &got))
					if !reflect.DeepEqual(stock, got) {
						t.Fatal("actual CLI json", string(out))
					}
				} else {
					var buf bytes.Buffer
					printTierStatusHuman(&buf, stock)
					if !bytes.Equal(out, buf.Bytes()) {
						t.Fatal("actual CLI human", string(out))
					}
				}
				t.Logf("actual CLI %s exact bytes=%d", mode, len(out))
			}

		})
	}
}

func TestBacklogTierStatusCLI875(t *testing.T) {
	dir := os.Getenv("ZEROS3_TIER875_CLI_DIR")
	if dir == "" {
		return
	}
	args := []string{"status", "-store", dir}
	if os.Getenv("ZEROS3_TIER875_CLI_MODE") == "json" {
		args = append(args, "-json")
	}
	runTier(args)
	os.Exit(0)
}
