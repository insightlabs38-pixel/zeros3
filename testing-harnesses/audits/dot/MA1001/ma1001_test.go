package main

import (
	"bytes"
	"crypto/sha256"
 "fmt"
	"io"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma1001Mode atomic.Int64

func ma1001CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1e6 + u.Utime.Usec + u.Stime.Usec
}
func TestMA1001NativeExecutableBuild(t *testing.T) {
	for _, f := range []string{"link-linux", "asm-windows.exe"} {
		t.Run(f, func(t *testing.T) {
			data, e := os.ReadFile("../../ma992/data/" + f)
			mustOK(t, e)
			want := sha256.Sum256(data)
			var baseRoot, baseBody [32]byte
			var baseSize int64
			modes := []int{0, 1, 2, 4, 8, 15, 16}
			for round := range 5 {
				for j := range modes {
					arm := modes[(round+j)%len(modes)]
					ma1001Mode.Store(int64(arm))
					l := newAuthLab(t)
					l.put(f, data)
					m := l.man(f)
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					c, w := ma1001CPU(), time.Now()
					root, can, e := l.s.repConstructCanon(m, nil, 0, nil, true)
					wall, cpu := time.Since(w).Microseconds(), ma1001CPU()-c
					runtime.ReadMemStats(&z)
					mustOK(t, e)
					if baseRoot == ([32]byte{}) {
						baseRoot, baseBody, baseSize = root.Rep, can.SHA, can.Size
					}
					if root.Rep != baseRoot || can.SHA != baseBody || can.Size != baseSize {
						t.Fatal("canonical identity differs", f, arm)
					}
					src := l.s.newRepSource(root.Descs, nil)
					env := &repEnv{Src: src, Limits: repProdLimits, Body: func(h [32]byte, n int64) (io.ReaderAt, error) {
						if h != can.SHA || n != can.Size {
							return nil, errRepMissing
						}
						return can.File, nil
					}}
					call, e := env.open(root.Rep)
					mustOK(t, e)
					if call.Rep.Kind != repKindExe {
						t.Fatal("native executable representation not used")
					}
					var out bytes.Buffer
					n, h, e := env.reconstruct(root.Rep, &out)
					mustOK(t, e)
					if h != want || n != int64(len(data)) || !bytes.Equal(out.Bytes(), data) {
						t.Fatal("exact native executable bytes differed")
					}
					src.close()
					can.close()
					l.close()
					mustOK(t, os.RemoveAll(l.dir)) // this arm owns its test-only TempDir
					t.Logf("MA1001 fixture=%s arm=%d round=%d bytes=%d body=%d input=%x canonical=%x rep=%x cpu=%d wall=%d B=%d N=%d gc=%d", f, arm, round, len(data), baseSize, want, baseBody, baseRoot, cpu, wall, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, z.NumGC-a.NumGC)
				}
			}
		})
	}
	ma1001Mode.Store(0)
}


func TestMA1001SymbolParity(t *testing.T){
 r:=rand.New(rand.NewPCG(190,4))
 for i:=range 300{
  var input []exeUnit
  for j:=0;j<r.IntN(200)+i%100;j++{input=append(input,exeUnit{va:uint64(r.IntN(100)+i),hash:r.Uint32()%200})}
  ma1001Mode.Store(0)
  want:=exeUniqueUnits(slices.Clone(input))
  for _,arm:=range []int64{1,2,4,8,15}{
   ma1001Mode.Store(arm)
   got:=exeUniqueUnits(slices.Clone(input))
   if !slices.Equal(want,got){t.Fatal("distinct unit rule changed")}
  }
 }
 ma1001Mode.Store(0)
}
func TestMA1001Parse(t *testing.T){
 for _,f:=range []string{"../../ma992/data/link-linux","../../ma992/data/asm-windows.exe","../../ma990/data/go-linux","../../ma990/data/gofmt-windows.exe"}{
  b,e:=os.ReadFile(f);mustOK(t,e)
  ma1001Mode.Store(0)
  im,e:=exeParse(b);mustOK(t,e)
  modes:=[]int{0,1,2,4,8,15,16}
  for round:=range 6{
   for j:=range modes{
    arm:=modes[(j+round)%len(modes)]
    ma1001Mode.Store(int64(arm))
    var a,z runtime.MemStats
    runtime.GC();runtime.ReadMemStats(&a)
    before:=ma1001CPU()
    start:=time.Now()
    var got *exeImage
    for range 12{got,e=exeParse(b);if e!=nil{t.Fatal(e)}}
    duration:=time.Since(start);cpu:=(ma1001CPU()-before)
    runtime.ReadMemStats(&z)
    if !slices.Equal(got.regions,im.regions)||!slices.Equal(got.units,im.units){t.Fatal("executable parse result differs")}
    t.Logf("MA1001 parse=%s arm=%d round=%d rows=%d cpu=%d wall=%d B=%d N=%d sha=%s",f,arm,round,len(got.units),cpu/12,duration.Microseconds()/12,(z.TotalAlloc-a.TotalAlloc)/12,(z.Mallocs-a.Mallocs)/12,fmt.Sprintf("%x",sha256.Sum256(exeUnitTable(got.units))))
   }
  }
 }
 ma1001Mode.Store(0)
}
