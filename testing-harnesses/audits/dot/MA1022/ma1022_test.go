package main

import (
	"bytes"
	"crypto/sha256"
	"maps"
	"os"
	"reflect"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma1022Mode, ma1022Keys atomic.Int64

func ma1022CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1e6 + u.Utime.Usec + u.Stime.Usec
}
func TestMA1022TranslationCatalog(t *testing.T) {
	for _, x := range []struct{ label, first, last string }{
		{"jq", "jq-1.7.tar.gz", "jq-1.8.1.tar.gz"},
		{"nginx", "release-1.26.3.tar.gz", "release-1.29.4.tar.gz"},
		{"same-content", "", ""},
	} {
		t.Run(x.label, func(t *testing.T) {
			root := "../../ma849/archives/"
			var base, target []byte
			if x.first != "" {
				var e error
				base, e = os.ReadFile(root + x.first)
				mustOK(t, e)
				target, e = os.ReadFile(root + x.last)
				mustOK(t, e)
			} else {
				plain := gf2TarFixture(t, false)
				base = gf2GzipFixture(t, plain, 1, 65<<10, "source.tar")
				target = gf2GzipFixture(t, plain, 9, 83<<10, "different.tar")
			}
			var parts []repMember
			stable := map[[32]byte][]byte{}
			for i := 0; i < len(base); i += 64 << 10 {
				b := base[i:min(i+(64<<10), len(base))]
				h := sha256.Sum256(b)
				parts = append(parts, repMember{Role: repStored, SHA: h, Size: int64(len(b))})
				stable[h] = b
			}
			arms := []int64{0, 1, 2, 4, 7, 8}
			var ref []byte
			var refMembers []repMember
			var refData map[[32]byte][]byte
			var refStats translateCompileStats
			for round := range 4 {
				for j := range arms {
					arm := arms[(j+round)%len(arms)]
					ma1022Mode.Store(arm)
					staged := maps.Clone(stable)
					emit := func(b []byte) [32]byte { h := sha256.Sum256(b); staged[h] = b; return h }
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c, start := ma1022CPU(), time.Now()
					wire, members, stats, e := compileDeflateTranslation(t.Context(), base, target, "relative", parts, emit)
					dur, cpu := time.Since(start), ma1022CPU()-c
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if round == 0 && arm == 0 {
						ref, refMembers, refData, refStats = wire, members, staged, stats
					}
					if stats != refStats || !bytes.Equal(wire, ref) || !reflect.DeepEqual(members, refMembers) || !maps.EqualFunc(staged, refData, bytes.Equal) {
						t.Fatal("token filter changed native compiled output")
					}
					p, e := parseDeflateTranslate(wire)
					mustOK(t, e)
					get := func(h [32]byte) ([]byte, error) {
						if v, ok := staged[h]; ok {
							return v, nil
						}
						return nil, errRepMissing
					}
					full, work, e := p.read(0, len(target), len(wire), get)
					mustOK(t, e)
					if !bytes.Equal(full, target) {
						t.Fatal("exact stock target restore differs")
					}
					for _, n := range []int{94, min(4096, len(target)), len(target) / 2} {
						off := (len(target) - n) / 2
						out, _, e := p.read(off, n, len(wire), get)
						mustOK(t, e)
						if !bytes.Equal(out, target[off:off+n]) {
							t.Fatal("exact translated range differs")
						}
					}
					t.Logf("MA1022 fixture=%s round=%d arm=%d cpu=%d wall=%d B=%d N=%d keys=%d placed=%d work=%d", x.label, round, arm, cpu, dur.Microseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, ma1022Keys.Load(), stats.PlannedBlocks, work)
				}
			}
		})
	}
	ma1022Mode.Store(0)
}
