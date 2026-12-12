//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"slices"
 "maps"
	"syscall"
	"testing"
	"time"
)

func ma2140CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}
func TestMA2140FullReopenAuthorityCosts(t *testing.T) {
	defer ma2140Mode.Store(0)
	paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), "curl-*.tar.gz"))
	if e != nil || len(paths) != 4 {
		t.Fatal("official source data")
	}
	data := lr651Tar(t, paths[0])
	var names []string
	for k, b := range data {
		if len(b) >= 32<<10 {
			names = append(names, k)
		}
	}
	slices.Sort(names)
	if len(names) == 0 {
		t.Fatal("pinned valid source")
	}
	body := data[names[0]][:32<<10]
	l := newAuthLab(t)
	l.put("target", body)
	mustOK(t, l.s.ensureFeature(agFeature))
	key := sha256.Sum256(body)
	rec := &authRecord{SHA: key, Form: authFormPin, Size: int64(len(body))}
	for i := 0; i < len(body); i += 512 {
		p := body[i : i+512]
		h, e := l.s.casWrite(p)
		if e != nil {
			t.Fatal(e)
		}
		rec.Pieces = append(rec.Pieces, authPiece{h, int64(len(p))})
	}
	write := func() {
		rec.Gen++
		if e := l.s.authPublish(rec); e != nil {
			t.Fatal(e)
		}
	}
	write()
	first := l.s.auth.ag.last
	for i := 0; i < 900; i++ {
		write()
		if l.s.auth.ag.last > first && l.s.auth.ag.groups[l.s.auth.ag.last].size >= 512<<10 {
			break
		}
		if i == 899 {
			t.Fatal("need one sealed and one large ordinary active group")
		}
	}
	liveSeq := l.s.auth.ag.last
    l.verifyOK("native grouped fixture closure")
    l.close()
    var reference map[[32]byte]agLoc
    var sealed,active []agEnt
    for rep:=0;rep<7;rep++ {
        for arm:=0;arm<4;arm++ {
            mode:=int32((rep+arm)%4)
            ma2140Mode.Store(mode)
            runtime.GC()
            var a,b runtime.MemStats
            runtime.ReadMemStats(&a)
            start,cpu0:=time.Now(),ma2140CPU(t)
            for range 12 {
                l.open()
                _,got,e:=l.s.GetObject("b","target")
                if e!=nil || !bytes.Equal(got,body) {t.Fatal("reopen bytes",e)}
                x:=&l.s.auth.ag
                if x.last!=liveSeq || !x.groups[first].sealed || x.groups[liveSeq].sealed {t.Fatal("group state")}
                if reference==nil {
                   reference=maps.Clone(x.win)
                   active=slices.Clone(x.groups[liveSeq].ents)
                   sealed=slices.Clone(x.groups[first].ents)
                   if len(active)<200||len(sealed)!=0 {t.Fatal("entry retention")}
                }
                if !maps.Equal(reference,x.win)||!slices.Equal(active,x.groups[liveSeq].ents)||!slices.Equal(sealed,x.groups[first].ents) {t.Fatal("exact group state",mode)}
                l.close()
            }
            ns,cpu:=time.Since(start).Nanoseconds(),ma2140CPU(t)-cpu0
            runtime.ReadMemStats(&b)
            t.Logf("MA2140 row rep=%d mode=%d opens=12 alloc=%d cpu=%d wall=%d",rep,mode,b.TotalAlloc-a.TotalAlloc,cpu,ns)
        }
    }
}
