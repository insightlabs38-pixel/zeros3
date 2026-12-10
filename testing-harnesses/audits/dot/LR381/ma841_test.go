package main

import (
	"bytes"
	"crypto/sha256"
 "io"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma841CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1000000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA841NativeGitSource(t *testing.T) {
	name := os.Getenv("MA841_FIXTURE")
	if name == "" {
		t.Skip("native build benchmark invocation only")
	}
	mode := os.Getenv("MA841_MODE")
	if len(mode) != 1 || mode[0] < '0' || mode[0] > '3' {
		t.Fatal("invalid test arm")
	}
	modeNum := int(mode[0] - '0')
	b, e := os.ReadFile("testing-harnesses/z3/gitz3/testdata/" + name + ".pack")
	mustOK(t, e)
	l := newAuthLab(t)
	l.put("scope.pack", b)
	man := l.man("scope.pack")
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	w, c := time.Now(), ma841CPU()
	br:=l.s.newManifestReaderAt(man)
 defer br.close()
 cache:=&ma841Source{under:br,size:man.TotalLength}
 switch modeNum {
 case 1: cache.width,cache.num=16<<10,1
 case 2: cache.width,cache.num=16<<10,2
 case 3: cache.width,cache.num=64<<10,2
 }
 root, _, e := l.s.repConstructAt(man, cache, nil, 0, true)
	wall, cpu := time.Since(w), ma841CPU()-c
	runtime.ReadMemStats(&z)
	mustOK(t, e)
	src := l.s.newRepSource(root.Descs, nil)
	call, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
	mustOK(t, e)
	if call.Rep.Kind != repKindGit {
		t.Fatal("native Git recognition not exercised")
	}
	src.close()
	dig := sha256.Sum256(b)
	mustOK(t, l.s.authPublish(&authRecord{SHA: dig, Size: int64(len(b)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
	got := l.read("scope.pack", byteRange{0, int64(len(b)) - 1})
	if !bytes.Equal(got, b) {
		t.Fatal("native constructed representation changed bytes")
	}
	t.Logf("MA841 fixture=%s mode=%d rep=%x descs=%d cpu=%d wall=%d B=%d N=%d req=%d R=%d backing=%d F=%d hits=%d", name, modeNum, root.Rep, len(root.Descs), cpu, wall.Microseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs,cache.req,cache.wanted,cache.backCalls,cache.backBytes,cache.hits)
}
type ma841Page struct { base int64; b []byte; age uint64; good bool }
type ma841Source struct {
 under io.ReaderAt
 size int64
 width int64
 num int
 pages [2]ma841Page
 req,wanted,backCalls,backBytes,hits uint64
}
func (c *ma841Source) fetch(p []byte,off int64)(int,error){
 c.backCalls++;n,e:=c.under.ReadAt(p,off)
 c.backBytes+=uint64(n)
 return n,e
}
func (c *ma841Source) ReadAt(p []byte,off int64)(int,error){
 c.req++;c.wanted+=uint64(len(p))
 n:=int64(len(p))
 if c.num==0||n==0||off<0||off>=c.size||n>c.size-off||n>c.width/2{return c.fetch(p,off)}
 base:=off-off%c.width
 end:=min(base+c.width,c.size)
 if off+n>end{return c.fetch(p,off)}
 oldest:=&c.pages[0]
 for j:=0;j<c.num;j++ {
  x:=&c.pages[j]
  if x.good&&base==x.base {
   x.age=c.req;c.hits++
   return copy(p,x.b[off-base:]),nil
  }
  if !x.good||x.age<oldest.age{oldest=x}
 }
 if cap(oldest.b)<int(end-base) {oldest.b=make([]byte,end-base)}
 oldest.b=oldest.b[:end-base];oldest.good=false
 got,e:=c.fetch(oldest.b,base)
 if int64(got)!=end-base||(e!=nil&&e!=io.EOF){
  // Do not surface speculative read failure before checking the exact request.
  return c.fetch(p,off)
 }
 oldest.good,oldest.base,oldest.age=true,base,c.req
 return copy(p,oldest.b[off-base:]),nil
}
