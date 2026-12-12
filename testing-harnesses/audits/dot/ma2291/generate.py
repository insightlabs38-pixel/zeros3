from pathlib import Path
import sys
p=Path(sys.argv[1]);test=Path(sys.argv[2]);s=p.read_text()
a=s.index('func chooseSmallRecordContext(');b=s.index('\nfunc choosePackPreset',a);q=s[a:b]
x=q.index('\n\tsmall :=');y=q.index('\n\tdata := coverPackDict',x)
t='''package main

import (
 "crypto/sha256"
 "slices"
)
'''+q.replace('func chooseSmallRecordContext(','func ma2291StockContext(')
test.write_text(t)
new=q[:x]+'''
 // Count the two eligible subsequences, then select the same evenly
 // spaced ordinals as indexed slices would. No descriptor copy is needed.
 nSmall,nTrain:=0,0
 for _,c:=range batch{
  if c.size<=0||c.size>packPresetMaxRecord{continue}
  nSmall++
  if c.sum[31]&1==0{nTrain++}
 }
 if nSmall<smallContextMinRecords{return nil}
 sample:=func(n,k int,side byte)[][]byte{
  k=min(n,k)
  out:=make([][]byte,0,k)
  if k==0{return out}
  ordinal,i,next:=0,0,0
  for _,c:=range batch{
   if c.size<=0||c.size>packPresetMaxRecord||c.sum[31]&1!=side{continue}
   if ordinal==next{
    // A failed read still consumes its original sample ordinal.
    if data,err:=read(c.sum);err==nil{out=append(out,data)}
    i++
    if i==k{break}
    next=i*n/k
   }
   ordinal++
  }
  return out
 }
'''+q[y:].replace('sample(train, smallContextSample)','sample(nTrain, smallContextSample, 0)').replace('sample(held, smallContextPrice)','sample(nSmall-nTrain, smallContextPrice, 1)').replace('int64(len(small))*4','int64(nSmall)*4')
p.write_text(s[:a]+new+s[b:])
