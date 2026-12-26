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
	"syscall"
	"testing"
	"time"
)

func cpu1894() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogReferenceSnappyCommandSink1894(t *testing.T) {
	root := "/tmp/zs-resume/studies/1894/data"
	raw, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Source, Raw, Encoded, RawSHA, EncodedSHA string
		N, Mode                                        int
	}
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	seen := map[string]bool{}
	lim := repSNLimits{}
	for _, r := range rows {
		b, e := os.ReadFile(filepath.Join(root, r.Raw))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != r.RawSHA || len(b) != r.N {
			t.Fatal("source identity")
		}
		p, e := os.ReadFile(filepath.Join(root, r.Encoded))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(p)) != r.EncodedSHA {
			t.Fatal("actual S2 identity")
		}
		decoded, actual, e := repSNParse(p, lim)
		if e != nil || !bytes.Equal(decoded, b) {
			t.Fatalf("S2 compatible native decode %v", e)
		}
		var re bytes.Buffer
		if e = repSNReplay(&re, decoded, actual); e != nil || !bytes.Equal(re.Bytes(), p) {
			t.Fatal("actual S2 exact replay")
		}
		for _, top := range []uint{14, 15} {
			predicted := repSNencodeCPP(b, top)
			_, stock, e := repSNParse(predicted, lim)
			if e != nil {
				t.Fatal(e)
			}
			var cmds []repSNCmd
			tokenCPP1894(b, top, func(u, mask uint32) uint32 { return repSNhashMask(u, mask, top) }, func(x repSNCmd) { cmds = append(cmds, x) })
			if !reflect.DeepEqual(cmds, stock) {
				t.Fatalf("predicted token exact %s %d", r.Name, top)
			}
			re.Reset()
			if e = repSNReplay(&re, b, cmds); e != nil || !bytes.Equal(re.Bytes(), predicted) {
				t.Fatal("predicted wire mismatch")
			}
			pre := 0
			for pre < min(len(cmds), len(actual)) && cmds[pre] == actual[pre] {
				pre++
			}
			t.Logf("source=%s mode=%d top=%d actual=%d predictor=%d common_prefix=%d exact=%v original_recipe=%d", r.Name, r.Mode, top, len(actual), len(cmds), pre, reflect.DeepEqual(actual, cmds), len(repSNMarshal(actual)))
			k := fmt.Sprintf("%s:%d", r.Name, top)
			if seen[k] {
				continue
			}
			seen[k] = true
			for pair := 0; pair < 4; pair++ {
				for j := 0; j < 2; j++ {
					mode := (pair + j) % 2
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					cp := cpu1894()
					var got []repSNCmd
					for i := 0; i < 24; i++ {
						if mode == 0 {
							raw := repSNencodeCPP(b, top)
							_, got, e = repSNParse(raw, lim)
							if e != nil {
								t.Fatal(e)
							}
						} else {
							got = nil
							tokenCPP1894(b, top, func(u, mask uint32) uint32 { return repSNhashMask(u, mask, top) }, func(x repSNCmd) { got = append(got, x) })
						}
					}
					dt := cpu1894() - cp
					wall := time.Since(start)
					runtime.ReadMemStats(&z)
					if !reflect.DeepEqual(got, stock) {
						t.Fatal("timed token exact")
					}
					t.Logf("panel=%s top=%d arm=%d pair=%d cpu_ns=%d wall_ns=%d alloc=%d", r.Name, top, mode, pair, dt/24, wall.Nanoseconds()/24, (z.TotalAlloc-a.TotalAlloc)/24)
				}
			}
		}
	}
}
