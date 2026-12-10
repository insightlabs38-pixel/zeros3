package main

import (
	"bytes"
	"os"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma836CPU() int64 {
	var u syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &u); err != nil {
		panic(err)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA836ResolveReuseRealPacks(t *testing.T) {
	for _, name := range []string{"sha1-ofs", "sha1-ref", "sha256-ofs", "sha256-ref", "git-ofs", "git-ref", "libarchive-ofs", "libarchive-ref"} {
		t.Run(name, func(t *testing.T) {
			b, e := os.ReadFile("testing-harnesses/z3/gitz3/testdata/" + name + ".pack")
			mustOK(t, e)
			algo := repGTSHA1
			if strings.HasPrefix(name, "sha256-") {
				algo = repGTSHA256
			}
			a, e := repGTParsePackAt(bytes.NewReader(b), int64(len(b)), algo, repGTDefaultLimits())
			mustOK(t, e)
			var ofs, ref int
			for _, s := range a.Entries {
				if s.Kind == repGTofsDelta {
					ofs++
				}
				if s.Kind == repGTrefDelta {
					ref++
				}
			}
			t.Logf("PACK %s entries=%d stored=%d ofs=%d ref=%d", name, len(a.Entries), len(b), ofs, ref)
			resolve := func() (*repGTPack, repGTResolveStats) {
				p := *a
				p.Entries = append([]repGTEntry(nil), a.Entries...)
				z, e := p.Resolve()
				mustOK(t, e)
				return &p, z
			}
			ma836Mode = 0
			old, st := resolve()
			for j := 1; j < 3; j++ {
				ma836Mode, ma836Borrow, ma836Promote, ma836Detach, ma836Count = j, 0, 0, 0, true
				p, s := resolve()
				ma836Count = false
				t.Logf("USES shape=%s mode=%d borrow=%d promote=%d detach=%d", name, j, ma836Borrow, ma836Promote, ma836Detach)
				if !reflect.DeepEqual(st, s) || !reflect.DeepEqual(old.Entries, p.Entries) || !reflect.DeepEqual(old.ids, p.ids) {
					t.Fatal("resolve receipts or entries changed")
				}
				for _, i := range []int{0, len(a.Entries) / 2, len(a.Entries) - 1} {
					want, e := old.Object(i, nil)
					mustOK(t, e)
					got, e := p.Object(i, nil)
					mustOK(t, e)
					if !bytes.Equal(want, got) {
						t.Fatal("resolved bytes changed")
					}
				}
			}
			loops := 1
			if len(a.Entries) < 100 {
				loops = 16
			}
			for r := range 7 {
				for j := range 3 {
					m := (r + j) % 3
					ma836Mode = m
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					w, c := time.Now(), ma836CPU()
					for range loops {
						_, s := resolve()
						if s != st {
							t.Fatal("summary changed")
						}
					}
					wall, cpu := time.Since(w), ma836CPU()-c
					runtime.ReadMemStats(&b)
					t.Logf("MA836 shape=%s cp=true r=%d mode=%d cpu=%d wall=%d B=%d N=%d", name, r, m, cpu, wall.Microseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
			ma836Mode = 0
		})
	}
}
