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

func ma3676Build(t *testing.T,refs []xdBaseRef,modes []byte)([]byte,[]byte){
	t.Helper()
	var target []byte
	spans:=make([]int,len(modes))
	progs:=make([][]byte,len(modes))
	for i,m:=range modes{
		in:=genRandomBytes(3676+int64(i),110<<10)
		if m!=0{in=append(in,bytes.Repeat([]byte("exact frame corpus for lzrc tests"),2500)...)}
		spans[i]=len(in)
		target=append(target,in...)
		p:=append(binary.AppendUvarint([]byte{0},uint64(len(in))),in...)
		if m!=0{
			p=xdLZRCPayload(p,nil,len(p))
			if len(p)<xdPieceSize{t.Fatal("compressed program did not cross an authenticated piece")}
		}
		progs[i]=p
	}
	sum:=sha256Sum(target)
	h:=append([]byte(xdMagic),xdVersionLZRC)
	h=binary.AppendUvarint(h,uint64(len(target)))
	h=append(h,sum[:]...)
	h=append(h,byte(len(refs)))
	for _,b:=range refs{h=append(h,b.SHA[:]...);h=binary.AppendUvarint(h,uint64(b.Size))}
	h=binary.AppendUvarint(h,uint64(len(progs)))
	for i,p:=range progs{h=binary.AppendUvarint(h,uint64(spans[i]));h=append(h,modes[i]);h=binary.AppendUvarint(h,uint64(len(p)))}
	for _,p:=range progs{h=append(h,p...)}
	return target,h
}

func TestMA3676VerifiedRoster(t *testing.T){
	defer func(){ma3676PrefetchRoster=false}()
	s:=newTestStore(t)
	base:=[]byte("checked base not used by the literal op")
	h,e:=g1Pin(s,base);mustOK(t,e)
	refs:=[]xdBaseRef{{h,int64(len(base))}}
	for _,shape:=range []string{"no-candidate","one-candidate","two-candidates","one-cached"}{
		t.Run(shape,func(t *testing.T){
			modes:=[]byte{0,0,0}
			switch shape{case "one-candidate":modes[1]=xdModeLZRC;case "two-candidates","one-cached":modes[1],modes[2]=xdModeLZRC,xdModeLZRC}
			target,blob:=ma3676Build(t,refs,modes)
			c0,rec:=df106Delta(t,s,target,blob,refs,false)
			_,_,e:=c0.body(rec.SHA,0,1);mustOK(t,e)
			rounds:=5
			if os.Getenv("MA3676_RACE")=="1"{rounds=1}
			for r:=0;r<rounds;r++{
				arms:=[]int{0,1,2};if r%2!=0{arms=[]int{2,1,0}}
				for _,m:=range arms{
					ma3676PrefetchRoster=m==1
					c:=s.newAuthScanCtx()
					c.overlay=map[[32]byte]*authRecord{rec.SHA:rec}
					b,_,e:=c.body(rec.SHA,0,1);mustOK(t,e)
					d:=b.(*authDeltaBody)
					if shape=="one-cached"{_,e:=d.loadFrame(1);mustOK(t,e)}
					read0,prog0:=c.st.pieceBytes.Load(),c.st.progs.Load()
					var a,z runtime.MemStats;runtime.ReadMemStats(&a)
					start:=time.Now()
					d.prefetchFrames(0,len(modes)-1)
					ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&z)
					rb,decoded:=c.st.pieceBytes.Load()-read0,c.st.progs.Load()-prog0
					if shape=="two-candidates"&&decoded!=2 || shape!="two-candidates"&&decoded!=0{t.Fatal("parallel frame count changed")}
					if m==1&&(shape=="one-candidate"||shape=="one-cached")&&rb!=0{t.Fatal("singleton prefetch should not read bytes")}
					out:=make([]byte,len(target));mustOK(t,df106ReadAll(d,out,0))
					if !bytes.Equal(out,target){t.Fatal("whole decoded body changed")}
					t.Logf("MA3676 price shape=%s r=%d arm=%d frameBytes=%d ns=%d alloc=%d decodes=%d",shape,r,m,rb,ns,z.TotalAlloc-a.TotalAlloc,decoded)
					c.close()
				}
			}
		})
	}
	t.Logf("MA3676 exact: %s on real verified envelope pieces","all selected body results")
}
