package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma873CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA873NativeSSTHeadHoldout(t *testing.T) {
	for _, name := range []string{"curl_curl-8_15_0_4096", "curl_curl-8_15_0_16384", "jq_jq-1.7_4096", "jq_jq-1.7_16384", "nginx_release-1.28.0_4096", "nginx_release-1.28.0_16384"} {
		t.Run(name, func(t *testing.T) {
			ma873Mode.Store(0)
			b, e := os.ReadFile("../data/" + name + ".sst")
			mustOK(t, e)
			l := newAuthLab(t)
			l.s.rep.hardCodecs.Store(true)
			l.put("wide.sst", b)
			man := l.man("wide.sst")
			root, _, e := l.s.repConstructAt(man, nil, nil, 0, true)
			if name == "pebble-v7" {
				if e == nil || !strings.Contains(e.Error(), "pebble table format 7; footer layout unknown") {
					t.Fatalf("expected unchanged V7 eligibility boundary, got %v", e)
				}
				t.Log("MA873 expected Pebble v7 footer refusal")
				return
			}
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindSST {
				t.Fatal("native SST not exercised")
			}
			raw, plan, e := repSCparseSSTRecipe(c)
			mustOK(t, e)
			segments, members, columns := len(plan.Blocks), len(c.Rep.Members), len(plan.Groups)
			var base repSSRangeStats
			lo := int64(len(b) / 3)
			for arm := range 2 {
				ma873Mode.Store(int32(arm))
				got, st, e := repSCReadSSTRange(c, lo, 4096)
				mustOK(t, e)
				if !bytes.Equal(got, b[lo:lo+4096]) || (arm == 1 && st != base) {
					t.Fatal("typed head changed native fetched component stats")
				}
				base = st
			}
			ma873Mode.Store(0)
			src.close()
			d := sha256.Sum256(b)
			mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			ranges := make([]byteRange, 16)
			width := min(4096, len(b)-1)
			for i := range ranges {
				p := i * (len(b) - width) / 15
				ranges[i] = byteRange{int64(p), int64(p + width - 1)}
			}
			for r := range 9 {
				for j := range 2 {
					m := (r + j) % 2
					ma873Mode.Store(int32(m))
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					count, heads, w, cpu0 := ma873Calls.Load(), ma873Heads.Load(), time.Now(), ma873CPU()
					for _, rg := range ranges {
						got := l.read("wide.sst", rg)
						if !bytes.Equal(got, b[rg.start:rg.end+1]) {
							t.Fatal("native SST output differs")
						}
					}
					wall, cpu := time.Since(w).Microseconds(), ma873CPU()-cpu0
					runtime.ReadMemStats(&z)
					if ma873Calls.Load()-count != int64(len(ranges)) {
						t.Fatalf("unexpected range route: %d", ma873Calls.Load()-count)
					}
					wantHead := 0
					if m&1 != 0 {
						wantHead = len(ranges)
					}
					if delta := int(ma873Heads.Load() - heads); delta != wantHead {
						t.Fatalf("split uses %d want %d", delta, wantHead)
					}
					t.Logf("MA873 name=%s rep=%x r=%d arm=%d recipe=%d blocks=%d groups=%d members=%d calls=%d cpu=%d wall=%d B=%d N=%d form=%d trailers=%d head_calls=%d", name, root.Rep, r, m, len(raw), segments, columns, members, len(ranges), cpu, wall, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, plan.Form, len(plan.Trailers), ma873Heads.Load()-heads)
				}
			}
		})
	}
}
