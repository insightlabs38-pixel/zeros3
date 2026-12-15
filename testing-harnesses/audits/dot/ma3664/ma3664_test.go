package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA3664Cursor(t *testing.T) {
	defer func(){ma3664Mode=0}()
	for _,m:=range []int{1,2,3}{
		ma3664Mode=m
		t.Run(fmt.Sprint(m),func(t *testing.T){
			TestDF106RawFramesExecutedInPlace(t)
			TestDF106RawFramesMalformed(t)
			TestDF106RawFramesCorruptPiece(t)
		})
	}
	t.Log("MA3664 exact: native mixed, nested, backward, and existing error behavior")
}

func TestMA3664Pricing(t *testing.T) {
	defer func(){ma3664Mode=0}()
	s:=newTestStore(t)
	target:=genRandomBytes(3664,2<<20)
	prog:=append(binary.AppendUvarint([]byte{0},uint64(len(target))),target...)
	base:=[]byte("unused but authenticated delta base")
	baseSHA,e:=g1Pin(s,base)
	mustOK(t,e)
	refs:=[]xdBaseRef{{baseSHA,int64(len(base))}}
	blob:=df106Envelope(int64(len(target)),sha256Sum(target),refs,[]int64{int64(len(target))},[][]byte{prog})
	setup:=func()(authBody,*authCtx){
		c,r:=df106Delta(t,s,target,blob,refs,true)
		b,_,e:=c.body(r.SHA,0,1);mustOK(t,e)
		return b,c
	}
	t.Logf("MA3664 fixture real pieces, %d-byte literal",len(target))
	for _,shape:=range []string{"linear","far-local","reverse","single"}{
		t.Run(shape,func(t *testing.T){
			rounds:=5
			if os.Getenv("MA3664_RACE")=="1"{rounds=1}
			for r:=0;r<rounds;r++{
				seq:=[]int{0,1,2,3,4}
				if r%2==1 {seq=[]int{4,3,2,1,0}}
				for _,m:=range seq{
					ma3664Mode=m%4
					b,c:=setup()
					p:=make([]byte,4096)
					n:=128
					if shape=="single"{n=1}
					if shape!="single"{mustOK(t,df106ReadAll(b,p,1000))}
					before:=c.st.pieceBytes.Load()
					var a,z runtime.MemStats;runtime.ReadMemStats(&a)
					start:=time.Now()
					for j:=0;j<n;j++{
						off:=900333+j*4096
						switch shape{case "far-local":off=1100037+(j*11%17)*247;case "reverse":off=1400131-j*4077}
						mustOK(t,df106ReadAll(b,p,int64(off)))
						if !bytes.Equal(p,target[off:off+len(p)]){t.Fatal("literal result differs")}
					}
					ns:=time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&z)
					t.Logf("MA3664 price shape=%s round=%d arm=%d ns=%d alloc=%d pieceBytes=%d ranges=%d",shape,r,m,ns,z.TotalAlloc-a.TotalAlloc,c.st.pieceBytes.Load()-before,n)
				}
			}
		})
	}
	t.Log("MA3664 exact: every result matched source bytes through real verified-piece reads")
}
