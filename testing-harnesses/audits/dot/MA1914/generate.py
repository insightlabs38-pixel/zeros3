"""Isolate exact retire cursor from batched catalog read/write of existing rows."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
i=s.index("func reuseAuthSimilarityCatalog(")
j=s.index("var errAuthSimilarityStale",i)
v=s[i:j]
a=v.index("var row [44]byte")
b=v.index("for _, run := range prior.Runs",a)
v=v[:a]+"""var row [44]byte
 cursor:=0
 apply:=func(row []byte,i uint32) error{
  var sum [32]byte
  copy(sum[:],row[4:36])
  var retiredRow bool
  if ma1914Mode&1!=0{
   for cursor<len(prior.retired)&&prior.retired[cursor]<i+1{cursor++}
   retiredRow=cursor<len(prior.retired)&&prior.retired[cursor]==i+1
  }else{
   _,retiredRow=slices.BinarySearch(prior.retired,i+1)
  }
  available:=false
  if live!=nil{_,available=live.get(sum)}
  if (retiredRow||reconcile)&&!available{
   *retired=append(*retired,i+1)
   if len(*retired)>authSimilarityMaxTombstones{return errAuthSimilarityNeedsRebuild}
  }else if live==nil||available{
   contents.put(sum,int64(binary.LittleEndian.Uint64(row[36:])))
  }
  return nil
 }
 for i:=uint32(0);i<prior.Objects;{
  if ma1914Mode&2==0{
   if _,err:=io.ReadFull(reader,row[:]);err!=nil{return err}
   if err:=apply(row[:],i);err!=nil{return err}
   if _,err:=out.Write(row[:]);err!=nil{return err}
   i++
  }else{
   rows:=min(uint32((32<<10)/44),prior.Objects-i)
   slab,err:=reader.Peek(int(rows)*44)
   if err!=nil{return err}
   for offset:=uint32(0);offset<rows;offset++{
    if err:=apply(slab[44*offset:44*(offset+1)],i+offset);err!=nil{return err}
   }
   if _,err:=out.Write(slab);err!=nil{return err}
   reader.Discard(len(slab))
   i+=rows
  }
 }
 """+v[b:]
original=s[i:j]
line=original.index("\n")
original=original[:line]+"""
 if ma1914Mode!=0{return ma1914Reuse(prior,stage,out,contents,live,reconcile,retired)}
"""+original[line:]
v=v.replace("func reuseAuthSimilarityCatalog(","func ma1914Reuse(")
s=s[:i]+"var ma1914Mode int\n\n"+original+v+s[j:]
p.write_text(s)
