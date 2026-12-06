package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"
)

type dictMode157 struct {
	name  string
	call  func(*packState, int32) packDictFunc
	reset func()
	loads func() uint64
}

func modeList157() []dictMode157 {
	return []dictMode157{
		{"base", (*packState).dictForBase157, func() {
			packDictsBase157.Lock()
			clear(packDictsBase157.m)
			packDictsBase157.order = nil
			packDictsBase157.Unlock()
			loadsBase157.Store(0)
		}, loadsBase157.Load},
		{"rw", (*packState).dictForRw157, func() {
			packDictsRw157.Lock()
			clear(packDictsRw157.m)
			packDictsRw157.order = nil
			packDictsRw157.Unlock()
			loadsRw157.Store(0)
		}, loadsRw157.Load},
		{"share", (*packState).dictForShare157, func() {
			packDictsShare157.Lock()
			clear(packDictsShare157.m)
			packDictsShare157.order = nil
			packDictsShare157.Unlock()
			loadsShare157.Store(0)
		}, loadsShare157.Load},
		{"both", (*packState).dictForBoth157, func() {
			packDictsBoth157.Lock()
			clear(packDictsBoth157.m)
			packDictsBoth157.order = nil
			packDictsBoth157.Unlock()
			loadsBoth157.Store(0)
		}, loadsBoth157.Load},
	}
}
func makeNative157(t *testing.T, s *Store, dict, body []byte) (*packState, packEntry, *packDict) {
	t.Helper()
	d := newNativeDict(dict, nil)
	if d == nil {
		t.Fatal("fixture lacks dictionary")
	}
	c := newPackCompressor()
	c.native, c.blockLog, c.blk = true, nativeBlockLog, d
	b, e := s.newPackBuilder(tierCold, c, 3)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Abort()
	b.addEncoded(d.sha, len(d.data), d.stream, packCodecNativeDict)
	b.Add(sha256.Sum256(body), body)
	b.addEncoded(d.copySHA, len(nativeDictCopyMagic)+len(d.data), append([]byte(nativeDictCopyMagic), d.stream...), packCodecNativeDict)
	path, en, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = os.Remove(path) })
	info, _, e := verifyPackFile(path)
	if e != nil {
		t.Fatal(e)
	}
	info.path, info.tier, info.id = path, tierCold, fmt.Sprintf("%x", sha256.Sum256([]byte(path)))
	st, e := (&packState{}).withPack(info, en)
	if e != nil {
		t.Fatal(e)
	}
	if en[1].codec != packCodecNative {
		t.Fatalf("fixture body codec %d", en[1].codec)
	}
	return st, en[1], d
}
func want157(t *testing.T) []byte {
	t.Helper()
	p := os.Getenv("MA157_DICT_INPUT")
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	if len(b) < 128<<10 {
		t.Fatal("input too small")
	}
	return b[:128<<10]
}
func TestMA157NativeLocal(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	dict := want157(t)
	b := append([]byte{}, dict[25<<10:105<<10]...)
	st, _, d := makeNative157(t, s, dict, b)
	for _, m := range modeList157() {
		for _, workers := range []int{1, 8, 32, 64} {
			for rep := 0; rep < 4; rep++ {
				m.reset()
				read := m.call(st, 0)
				var wg sync.WaitGroup
				ready := make(chan struct{})
				errs := make(chan error, workers)
				for w := 0; w < workers; w++ {
					wg.Go(func() {
						<-ready
						v, e := read(d.sha)
						if e == nil && (v.model == nil || v.wins == nil || !bytes.Equal(v.data, d.data)) {
							e = fmt.Errorf("wrong dictionary")
						}
						errs <- e
					})
				}
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				close(ready)
				wg.Wait()
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&z)
				close(errs)
				for err := range errs {
					if err != nil {
						t.Fatal(err)
					}
				}
				fmt.Printf("MA157LOCAL %s %d %d %d %d %d\n", m.name, workers, rep, m.loads(), ns, z.TotalAlloc-a.TotalAlloc)
				if (m.name == "share" || m.name == "both") && m.loads() != 1 {
					t.Fatalf("%s opened/decoded %d", m.name, m.loads())
				}
			}
		}
	}
}
