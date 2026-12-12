package main

import (
	"bytes"
 "context"
 "fmt"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA2101ActualPiecePublication(t *testing.T) {
	paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), "curl-*.tar.gz"))
	if e != nil || len(paths) != 4 {
		t.Fatal("release corpus required")
	}
	files := lr651Tar(t, paths[3])
	var names []string
	for k, data := range files {
		if len(data) >= 64<<10 {
			names = append(names, k)
		}
	}
	slices.Sort(names)
	if len(names) == 0 {
		t.Fatal("need native text fixture")
	}
	sample := files[names[0]]
	const nFrame, litN, copyN = 256, 32 << 10, 256
	src := [][]byte{slices.Clone(sample[:copyN])}
	all := make([]byte, 0, nFrame*(litN+copyN))
	var ops []xdOp
	for i := range nFrame {
		ops = append(ops, xdOp{base: 0, tpos: int64(len(all)), n: copyN})
		all = append(all, src[0]...)
		lit := slices.Clone(sample[(i%2)*litN : (i%2+1)*litN])
		lit[0] ^= byte(i)
		ops = append(ops, xdOp{base: -1, tpos: int64(len(all)), n: litN, lit: lit})
		all = append(all, lit...)
	}
	options := xdEncOpts{span: litN + copyN, coding: true}
	blob, refs, e := xdEncodeOpsPol(df16Srcs(src), ops, all, sha256.Sum256(all), options)
	if e != nil || len(refs) != 1 {
		t.Fatal("valid one-base test", e)
	}
	restored, e := df16EngineDecode(blob, src)
	if e != nil || !bytes.Equal(restored, all) {
		t.Fatal("exact full native restore", e)
	}
	h, more, e := xdParseHeader(blob)
	if e != nil || more || len(h.frames) != nFrame {
		t.Fatal("complete framed envelope required", len(h.frames), e)
	}
	defer ma2099Mode.Store(0)
	short, _, e := xdEncodeOpsPol(df16Srcs(src), ops[:2], all[:(litN+copyN)], sha256.Sum256(all[:(litN+copyN)]), options)
	if e != nil {
		t.Fatal(e)
	}
 for _,f:=range []struct{name string; bytes []byte}{{"wide",blob},{"one",short},{"raw",sample}} {
   t.Run(f.name,func(t *testing.T){
    var want []authPiece
    previous:=0
    for _,end:=range ma2099StockEnds(f.bytes) {
      piece:=f.bytes[previous:end]
      want=append(want,authPiece{sha256.Sum256(piece),int64(len(piece))})
      previous=end
    }
    for _,hold:=range []bool{false,true} {
      for rep:=range 5 {for arm:=range 4 {
        mode:=[]int64{0,1,4,5}[(rep+arm)%4]
        t.Run(fmt.Sprintf("warm=%t/rep=%d/mode=%d",hold,rep,mode),func(t *testing.T){
          l:=newAuthLab(t)
          if hold {
            ma2099Mode.Store(0)
            got,e:=l.s.authWritePieces(context.Background(),f.bytes)
            if e!=nil || !slices.Equal(got,want){t.Fatal("existing exact pieces",e)}
          }
          ma2099Mode.Store(mode)
          iters:=1
          if hold { iters=32 }
          runtime.GC()
          var a,b runtime.MemStats
          runtime.ReadMemStats(&a)
          start:=time.Now()
          var got []authPiece
          for range iters {
            v,e:=l.s.authWritePieces(context.Background(),f.bytes)
            if e!=nil || !slices.Equal(v,want){ t.Fatal("exact published sequence",e) }
            got=v
          }
          wall:=time.Since(start).Nanoseconds()
          runtime.ReadMemStats(&b)
          l.close()
          l.open()
          at:=int64(0)
          for _,p:=range got {
            v,e:=l.s.casRead(p.SHA)
            if e!=nil || !bytes.Equal(v,f.bytes[at:at+p.Len]) { t.Fatal("exact durable piece",e) }
            at+=p.Len
          }
          if at!=int64(len(f.bytes)) {t.Fatal("exact total")}
          t.Logf("MA2101 row case=%s warm=%t rep=%d mode=%d pieces=%d iters=%d bytes=%d allocs=%d wall=%d",f.name,hold,rep,mode,len(got),iters,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,wall)
        })
      }}
    }
   })
 }
}
