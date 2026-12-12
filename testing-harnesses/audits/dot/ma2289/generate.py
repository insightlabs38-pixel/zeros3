from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('// stagedRecord is one record'); b=s.index('\n// publishPack verifies',a)
old=s[a:b]
new=old.replace('stagedRecord','ma2289SlimRecord').replace('stageRecordsParallel','ma2289StageRecordsParallel')
new=new.replace('\n\tdata, payload []byte','\n\tpayload []byte').replace('r.data, r.err = read(batch[lo+k].sum)','data, err := read(batch[lo+k].sum)\n\t\t\tr.err=err').replace('len(r.data)','len(data)').replace('comp.encode(r.data)','comp.encode(data)')
assert new!=old and 'r.data' not in new
needle='if err := s.stageRecordsParallel(b, batch, read, skip, comp, workers, pause); err != nil {'
assert s.count(needle)==1
s=s[:b]+'\nvar ma2289Slim atomic.Bool\n'+new+s[b:]
p.write_text(s.replace(needle,'''stage := s.stageRecordsParallel
  if ma2289Slim.Load(){stage=s.ma2289StageRecordsParallel}
  if err := stage(b, batch, read, skip, comp, workers, pause); err != nil {'''))
