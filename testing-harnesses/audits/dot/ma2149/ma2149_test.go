//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma2149CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}
func TestMA2149SealedGroupCountSizing(t *testing.T) {
	defer ma2149Mode.Store(0)
	paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), "curl-*.tar.gz"))
	if e != nil || len(paths) != 4 {
		t.Fatal("official source data")
	}
	data := lr651Tar(t, paths[2])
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
	paths = []string{l.s.agPath(first), l.s.agPath(liveSeq)}
	l.verifyOK("native grouped fixture closure")
	l.close()
	for i, seq := range []uint64{first, liveSeq} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			ma2149Mode.Store(0)
			ref, e := agOpenGroup(paths[i], seq)
			if e != nil {
				t.Fatal(e)
			}
			ref.f.Close()
			if ref.sealed != (i == 0) || len(ref.ents) < 100 {
				t.Fatal("expected exact active/verified seal shape", ref.sealed, len(ref.ents))
			}
			for rep := 0; rep < 7; rep++ {
				for arm := 0; arm < 2; arm++ {
					mode := int32((rep + arm) % 2)
					ma2149Mode.Store(mode)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start, cpu0 := time.Now(), ma2149CPU(t)
					for range 25 {
						g, e := agOpenGroup(paths[i], seq)
						if e != nil {
							t.Fatal(e)
						}
						if e = g.f.Close(); e != nil {
							t.Fatal(e)
						}
						if g.seq != ref.seq || g.size != ref.size || g.end != ref.end || g.sealed != ref.sealed || !slices.Equal(g.ents, ref.ents) || !slices.Equal(g.damaged, ref.damaged) {
							t.Fatal("exact native group map", mode)
						}
					}
					ns, cpu := time.Since(start).Nanoseconds(), ma2149CPU(t)-cpu0
					runtime.ReadMemStats(&b)
					t.Logf("MA2149 row case=%d bytes=%d records=%d rep=%d mode=%d loads=25 alloc=%d cpu=%d wall=%d",
						i, ref.size, len(ref.ents), rep, mode, b.TotalAlloc-a.TotalAlloc, cpu, ns)
				}
			}
		})
	}
	l.open()
	_, got, e := l.s.GetObject("b", "target")
	if e != nil || !bytes.Equal(got, body) {
		t.Fatal("exact new loaded body", e)
	}
}
