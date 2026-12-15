package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

var ma4086Mode int

type ma4086ReadAt struct {
	io.ReaderAt
	ranges [][2]int64
}

func (t *ma4086ReadAt) ReadAt(b []byte, off int64) (int,error){
	t.ranges=append(t.ranges,[2]int64{off,int64(len(b))})
	return t.ReaderAt.ReadAt(b,off)
}

func TestMA4086PlaneWriter(t *testing.T){
	defer func(){ma4086Mode=0}()
	real,e:=os.ReadFile(filepath.Join(os.Getenv("ZEROS3_LR964_DIR"),"data","olmo-mlp.raw"))
	mustOK(t,e)
	if fmt.Sprintf("%x",sha256.Sum256(real))!="0670b5b42b05c7330b0944dd3f5ef2e0a1fb3ef50f9078a1a7cffbb368aa6c7a"{t.Fatal("wrong sample")}
	randSource:=rand.New(rand.NewPCG(4086,3))
	for _,shape:=range []struct{name string;width int;raw []byte}{
		{"real-bf16",2,real},{"wide-tail",4,make([]byte,(5<<20)+68)},{"byte-tail",1,make([]byte,(1<<20)+3)},{"tiny",8,make([]byte,96)},
	}{
		t.Run(shape.name,func(t *testing.T){
			data:=shape.raw
			if shape.name!="real-bf16"{for i:=range data{data[i]=byte(randSource.Uint32())}}
			src:=newRepMem()
			anchor:=bytes.Clone(data)
			for i:=57;i<len(anchor);i+=511{anchor[i]^=42}
			base:=&repObject{Kind:repKindModel, Size:int64(len(anchor)),
				Members:[]repMember{{Role:repStored, SHA:src.put(anchor), Size:int64(len(anchor))}},
				Recipe:repMDBuildModelRecipe([]repMDModelOp{{Tag:repMDopCopy,M:0}})}
			env:=&repEnv{Src:src,Limits:repProdLimits}
			for _,useBase:=range []bool{false,true}{
				var old [32]byte
				var oldRanges [][2]int64
				n:=5
				if testRace{n=1}
				for round:=range n{
					for j:=range 4{
						m:=(round+j)%4
						ma4086Mode=m
						reader:=&ma4086ReadAt{ReaderAt:bytes.NewReader(data)}
						var bc *repCall
						if useBase{bc=env.call([32]byte{},base,1,nil,nil)}
						rd:=&repModelPlaneReader{src:reader,base:bc,size:int64(len(data)),width:shape.width,
							elems:repModelWindow/shape.width,h:sha256.New()}
						output:=sha256.New()
						buf:=make([]byte,4093)
						var a,b runtime.MemStats
						runtime.ReadMemStats(&a)
						start:=time.Now()
						written,e:=io.CopyBuffer(output,rd,buf)
						ns:=time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&b)
						mustOK(t,e)
						var rawDigest,planeDigest [32]byte
						rd.h.Sum(rawDigest[:0])
						output.Sum(planeDigest[:0])
						if written!=int64(len(data))||rawDigest!=sha256.Sum256(data){t.Fatal("source digest or geometry changed")}
						if got,e:=rd.Read(nil);got!=0||e!=nil{t.Fatal("empty read differs",got,e)}
						if got,e:=rd.Read(buf[:1]);got!=0||e!=io.EOF{t.Fatal("end read differs",got,e)}
						if round==0&&j==0{
							old=planeDigest
							oldRanges=slices.Clone(reader.ranges)
						}else if planeDigest!=old||!slices.Equal(oldRanges,reader.ranges){t.Fatal("encoded plane bytes or source windows differ")}
						t.Logf("MA4086 %s base=%t round=%d arm=%d ns=%d alloc=%d calls=%d",shape.name,useBase,round,m,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
					}
				}
			}
			t.Logf("MA4086 exact: %s plane bytes, base XOR, short tail, and source windows",shape.name)
		})
	}
}
