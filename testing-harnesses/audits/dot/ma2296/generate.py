from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) stageRecordsParallel(')
b=s.index('\n// publishPack verifies',a)
f=s[a:b]
needle='\t\tout := make([]stagedRecord, hi-lo)'
assert f.count(needle)==1
f=f.replace(needle,needle+'''
  var arena []byte
  var slot [stageWindowRecords+1]int
  var useArena bool
  if ma2296Arena.Load() && tmpl!=nil && tmpl.preset {
   useArena=true
   for k:=lo;k<hi;k++{
    n:=batch[k].size
    if n<=0||n>packPresetMaxRecord{useArena=false;break}
    slot[k-lo+1]=slot[k-lo]+int(n)
   }
   if slot[hi-lo]>128<<10{useArena=false}
   if useArena{arena=make([]byte,slot[hi-lo]);ma2296Windows.Add(1)}
  }
''')
needle='payload = bytes.Clone(payload) // the encoder reuses its buffer'
assert f.count(needle)==1
f=f.replace(needle,'''if useArena && len(payload)<=slot[k+1]-slot[k]{
     dst:=arena[slot[k]:slot[k]+len(payload)]
     copy(dst,payload)
     payload=dst
    }else{payload=bytes.Clone(payload)} // encoder reuses its buffer''')
p.write_text(s[:a]+'var ma2296Arena atomic.Bool\nvar ma2296Windows atomic.Int64\n'+f+s[b:])
