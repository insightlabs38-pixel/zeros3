package main

import (
 "bytes"
 "compress/flate"
 "crypto/sha256"
 "encoding/binary"
 "errors"
 "fmt"
 "io"
 "os"
 "slices"
 "testing"
)

func lrExeCols(u []exeUnit, block int)[]byte{
 out:=binary.AppendUvarint(nil,uint64(len(u)))
 var base uint64
 for i:=0;i<len(u);i+=block{
  z:=min(i+block,len(u))
  distances:=make([]byte,0,(z-i)*2)
  for _,r:=range u[i:z]{distances=binary.AppendUvarint(distances,r.va-base);base=r.va}
  out=binary.AppendUvarint(out,uint64(len(distances)))
  out=append(out,distances...)
  for _,r:=range u[i:z]{out=binary.LittleEndian.AppendUint32(out,r.hash)}
 }
 return out
}
func lrExeColsDecode(p []byte,b int)([]exeUnit,error){
 bad:=errors.New("column trial encoding mismatch")
 size,k:=binary.Uvarint(p);if k<=0||size>exeMaxUnits{return nil,bad}
 p=p[k:];out:=make([]exeUnit,0,size)
 var va uint64
 for i:=0;i<int(size);i+=b{
  nr:=min(b,int(size)-i)
  m,k:=binary.Uvarint(p);if k<=0||m>uint64(len(p)-k)||uint64(len(p)-k)-m<uint64(4*nr){return nil,bad}
  col:=p[k:k+int(m)];hashes:=p[k+int(m):k+int(m)+nr*4]
  p=p[k+int(m)+nr*4:]
  for j:=range nr{
   delta,k:=binary.Uvarint(col);if k<=0{return nil,bad}
   col=col[k:];va+=delta
   out=append(out,exeUnit{va:va,hash:binary.LittleEndian.Uint32(hashes[j*4:])})
  }
  if len(col)!=0{return nil,bad}
 }
 if len(p)!=0{return nil,bad}
 return out,nil
}

type lrExeOutput struct{
 unique map[[32]byte][2]int
 calls,raw,newRaw,newDeflate int
}
func lrExeNew()lrExeOutput{return lrExeOutput{unique:map[[32]byte][2]int{}}}
func (a *lrExeOutput)Add(t *testing.T, input ...[]byte){
 t.Helper()
 var wg bytes.Buffer
 z,e:=flate.NewWriter(&wg,6);mustOK(t,e)
 for _,stream:=range input{
  cc:=newCDCChunker(bytes.NewReader(stream))
  for {
   block,e:=cc.nextView()
   if e==io.EOF{break};mustOK(t,e)
   a.calls++;a.raw+=len(block)
   h:=sha256.Sum256(block)
   if _,ok:=a.unique[h];ok{continue}
   wg.Reset();z.Reset(&wg)
   _,e=z.Write(block);mustOK(t,e)
   mustOK(t,z.Close())
   // Excludes actual pack overhead, alternatives compared under the same rule.
   n:=min(wg.Len(),len(block))
   a.unique[h]=[2]int{len(block),n}
   a.newRaw+=len(block);a.newDeflate+=n
  }
  cc.release()
 }
}

func TestLRExeColumns(t *testing.T){
 actual:=make([][]byte,0,3)
 for _,name:=range []string{"df64-linux","df66-linux","ma992-linux"}{
  data,e:=os.ReadFile("../data/"+name);mustOK(t,e)
  actual=append(actual,data)
 }
 controlled:=b9GoBinaries(t)
 lx,pe:=controlled["linux"],controlled["windows"]
 runs:=map[string][][]byte{"zeros3-elf":actual,"b9-elf":lx[:],"b9-pe":pe[:]}
 for _,family:=range []string{"zeros3-elf","b9-elf","b9-pe"}{
  imgs:=runs[family]
  t.Run(family,func(t *testing.T){
   var base,rows,cols,blocks,onlyRows,onlyCols,onlyBlocks,latestRows,latestCols,latestBlocks = lrExeNew(),lrExeNew(),lrExeNew(),lrExeNew(),lrExeNew(),lrExeNew(),lrExeNew(),lrExeNew(),lrExeNew(),lrExeNew()
   for j,b:=range imgs {
    norm:=bytes.Clone(b);im,e:=exeParse(norm);mustOK(t,e)
    tab,e:=exeNormalize(norm,im);mustOK(t,e)
    body:=norm
    rest:=bytes.Clone(norm)
    for i,r:=range im.regions{
     span:=rest[r.off:r.off+r.size]
     if r.code{mustOK(t,tab.exeRestore(i,span,0,0,r.size))}else{tab.restorePtrs(i,span,0,0,r.size)}
    }
    if !bytes.Equal(rest,b){t.Fatal("native exact reconstruction differs")}
    a,x,y:=exeUnitTable(im.units),lrExeCols(im.units,exeMaxUnits),lrExeCols(im.units,1024)
    for k,p:=range [][]byte{x,y}{
     q:=[]int{exeMaxUnits,1024}[k]
     want,e:=lrExeColsDecode(p,q);mustOK(t,e)
     if !slices.Equal(want,im.units)||!bytes.Equal(exeUnitTable(want),a){t.Fatal("column roster differs")}
    }
    t.Logf("LRX fixture=%s rev=%d sha=%x count=%d row=%d column=%d block=%d",family,j,sha256.Sum256(b),len(im.units),len(a),len(x),len(y))
    joined:=append(bytes.Clone(body),a...)
    base.Add(t,joined)
    rows.Add(t,body,a)
    cols.Add(t,body,x)
    blocks.Add(t,body,y)
    onlyRows.Add(t,a);onlyCols.Add(t,x);onlyBlocks.Add(t,y)
    if j==len(imgs)-1{
     latestRows.Add(t,body,a);latestCols.Add(t,body,x);latestBlocks.Add(t,body,y)
    }
    for i,met:=range []lrExeOutput{base,rows,cols,blocks,onlyRows,onlyCols,onlyBlocks,latestRows,latestCols,latestBlocks}{
     t.Logf("LRX family=%s rev=%d arm=%d chunks=%d raw=%d unique=%d distinct=%d flate=%d",family,j,i,met.calls,met.raw,len(met.unique),met.newRaw,met.newDeflate)
    }
   }
  })
 }
 if testing.Verbose(){fmt.Println("LRX exact roster and native whole reconstruction")}
}
