package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA3674RankChain(t *testing.T) {
	defer func(){ma3674Mode=0}()
	seq:=make([]byte,2048)
	rng:=rand.New(rand.NewPCG(3674,24))
	for i:=range seq{seq[i]=byte(rng.Uint32())}
	for _,s:=range []struct{name string;data []byte;base int64}{
		{"random",seq,0},
		{"repeat",bytes.Repeat(seq[:64],128),0},
		{"all-same",bytes.Repeat([]byte("a"),2048),0},
		{"wrap",bytes.Repeat(seq[:32],64),1<<32-513},
	}{
		for _,q:=range []int{2,8,150,513,len(s.data)-5}{
			v:=repZSblockView{buf:s.data,base:s.base,start:s.base,end:s.base+int64(len(s.data))}
			rt:=func(m int)([]int64,*repZSmatchModel){
				ma3674Mode=m
				x:=repZSnewMatchModelSpan(1024,int64(len(s.data)))
				x.advance(&v,s.base+int64(q))
				var got []int64
				x.walk(&v,s.base+int64(q),func(src int64)bool{got=append(got,src);return false})
				return got,x
			}
			a,p:=rt(0)
			for _,m:=range []int{1,2,3}{b,y:=rt(m);if !reflect.DeepEqual(a,b)||!reflect.DeepEqual(p,y){t.Fatal(s.name,q,m,"rank chain or complete state changed")}}
		}
	}
	t.Log("MA3674 exact: all head/previous states and walked rank sequences match, including wrap")
}

func TestMA3674ZstdPricing(t *testing.T) {
	defer func(){ma3674Mode=0}()
	for _,family:=range []string{"text","binary"}{
		t.Run(family,func(t *testing.T){
			raw,e:=os.ReadFile(filepath.Join("..","fixtures",family+".zst"));mustOK(t,e)
			wantPlain,e:=os.ReadFile(filepath.Join("..","fixtures",family+".plain"));mustOK(t,e)
			var originalPlain,originalUnits bytes.Buffer
			limits:=repZstdLimits()
			ma3674Mode=0
			want,e:=repZSParse(bytes.NewReader(raw),&originalPlain,&originalUnits,repZSOptions{repZSLimits:limits,CheckpointEvery:1});mustOK(t,e)
			if !bytes.Equal(originalPlain.Bytes(),wantPlain){t.Fatal("plaintext oracle mismatch")}
			modelBlocks:=0
			for _,f:=range want.Skeleton.Frames{for _,b:=range f.Blocks{if b.Model{modelBlocks++}}}
			if modelBlocks==0{t.Fatal(fmt.Sprintf("no rank-coded %s frame",family))}
			t.Logf("MA3674 fixture family=%s input=%d compressed=%d modelBlocks=%d",family,len(wantPlain),len(raw),modelBlocks)
			rounds:=5
			if os.Getenv("MA3674_RACE")=="1"{rounds=1}
			for r:=0;r<rounds;r++{
				arms:=[]int{0,1,2,3,4}
				if r%2!=0{arms=[]int{4,3,2,1,0}}
				for _,arm:=range arms{
					ma3674Mode=arm%4
					var plain,units,out bytes.Buffer
					plain.Grow(len(wantPlain));units.Grow(originalUnits.Len());out.Grow(len(raw))
					runtime.GC()
					var a,b,c runtime.MemStats;runtime.ReadMemStats(&a)
					start:=time.Now()
					got,e:=repZSParse(bytes.NewReader(raw),&plain,&units,repZSOptions{repZSLimits:limits,CheckpointEvery:1});mustOK(t,e)
					parse:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
					start=time.Now()
					n,e:=repZSReplay(&out,got.Raw,bytes.NewReader(units.Bytes()),bytes.NewReader(plain.Bytes()),limits);mustOK(t,e)
					replay:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&c)
					if n!=int64(len(raw)) || !bytes.Equal(out.Bytes(),raw)||!bytes.Equal(got.Raw,want.Raw)||!bytes.Equal(units.Bytes(),originalUnits.Bytes())||!bytes.Equal(plain.Bytes(),wantPlain){t.Fatal("model output, recipe or original compressed bytes changed")}
					t.Logf("MA3674 price family=%s r=%d arm=%d parseNs=%d replayNs=%d parseAlloc=%d replayAlloc=%d",family,r,arm,parse,replay,b.TotalAlloc-a.TotalAlloc,c.TotalAlloc-b.TotalAlloc)
				}
			}
			t.Log("MA3674 exact: all representations and reconstructed compressed bytes equal")
		})
	}
}
