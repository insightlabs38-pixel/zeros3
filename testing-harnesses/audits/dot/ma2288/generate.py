from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func chooseSmallRecordContext(');b=s.index('\nfunc choosePackPreset',a); q=s[a:b]
x=q.index('\n\tsmall :='); y=q.index('\n\tdata := coverPackDict',x);
old=q[x:y]
assert 'sample := func' in old
new='''var ma2288Ordinal atomic.Bool

'''+q[:x]+'''
 nSmall, nTrain := 0, 0
 var pickTrain, pickHeld func(int) [][]byte
 if ma2288Ordinal.Load() {
  for _, c := range batch{
   if c.size<=0||c.size>packPresetMaxRecord {continue}
   nSmall++
   if c.sum[31]&1==0 {nTrain++}
  }
  if nSmall<smallContextMinRecords{return nil}
  sample:=func(n,k int, side byte) [][]byte {
   k=min(n,k)
   out:=make([][]byte,0,k)
   if k==0{return out}
   ordinal,i,next:=0,0,0
   for _,c:=range batch{
    if c.size<=0||c.size>packPresetMaxRecord||c.sum[31]&1!=side{continue}
    if ordinal==next{
     if data,err:=read(c.sum);err==nil{out=append(out,data)}
     i++
     if i==k{break}
     next=i*n/k
    }
    ordinal++
   }
   return out
  }
  pickTrain=func(k int)[][]byte{return sample(nTrain,k,0)}
  pickHeld=func(k int)[][]byte{return sample(nSmall-nTrain,k,1)}
 }else{
'''+old+'''
 nSmall=len(small)
 pickTrain=func(k int)[][]byte{return sample(train,k)}
 pickHeld=func(k int)[][]byte{return sample(held,k)}
 }
'''+q[y:].replace('sample(train, smallContextSample)','pickTrain(smallContextSample)').replace('sample(held, smallContextPrice)','pickHeld(smallContextPrice)').replace('int64(len(small))*4','int64(nSmall)*4')
p.write_text(s[:a]+new+s[b:])
