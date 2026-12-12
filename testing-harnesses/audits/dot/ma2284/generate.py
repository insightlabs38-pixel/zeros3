from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func chooseSmallRecordContext(');z=s.index('\nfunc choosePackPreset',a);q=s[a:z]
x=q.index('\n\tsmall :=');y=q.index('\n\tsample :=',x)
old=q[x:y]
assert 'smallContextMinRecords' in old
q=q[:x]+'''
 var train,held []compactCandidate
 smallN:=0
 if ma2284Split.Load(){
  trainN,heldN:=0,0
  for _,c:=range batch{
   if c.size<=0||c.size>packPresetMaxRecord{continue}
   if c.sum[31]&1==0{trainN++}else{heldN++}
  }
  smallN=trainN+heldN
  if smallN<smallContextMinRecords{return nil}
  train,held=make([]compactCandidate,0,trainN),make([]compactCandidate,0,heldN)
  for _,c:=range batch{
   if c.size<=0||c.size>packPresetMaxRecord{continue}
   if c.sum[31]&1==0{train=append(train,c)}else{held=append(held,c)}
  }
 }else{'''+old.replace('train, held :=','train, held =')+'''
 smallN=len(small)
 }'''+q[y:]
q=q.replace('int64(len(small))*4','int64(smallN)*4')
p.write_text(s[:a]+'var ma2284Split atomic.Bool\n'+q+s[z:])
