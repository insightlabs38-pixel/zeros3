from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) stageRecordsParallel(')
b=s.index('\n// publishPack verifies',a)
f=s[a:b]
target='''		for hi < len(batch) && hi-lo < stageWindowRecords && (hi == lo || bytes+batch[hi].size <= stageWindowBytes) {
			bytes += batch[hi].size
			hi++
		}
'''
assert f.count(target)==1
f=f.replace(target,target+'''  // Extend only an already full small offline window. Preserve
  // foreground callbacks, compressed/plain output and the byte bound.
  if ma2295Wide.Load() && pause==nil && (tmpl==nil||tmpl.fanout==nil) && hi-lo==stageWindowRecords && bytes<=128<<10 {
   for hi<len(batch) && hi-lo<2*stageWindowRecords && batch[hi].size>0 && batch[hi].size<=4096 && bytes+batch[hi].size<=128<<10{
    bytes+=batch[hi].size
    hi++
   }
  }
  ma2295Windows.Add(1)
''')
p.write_text(s[:a]+'var ma2295Wide atomic.Bool\nvar ma2295Windows atomic.Int64\n'+f+s[b:])
