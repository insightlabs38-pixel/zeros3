from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (r *remoteStore) fill(');z=s.index('\n// readAt reads',a);q=s[a:z]
needle='run := make([]*remotePage, 0, hi-lo)'
assert q.count(needle)==1
q=q.replace(needle,'''var run []*remotePage
  reuse:=ma2319ReuseRun.Load()
  if reuse{
   // The run covers consecutive owned page indices within this immutable
   // page-pointer list, including after any disk-hit filtering.
   run=pages[owned[lo]-first:owned[hi-1]-first+1]
  }else{run=make([]*remotePage,0,hi-lo)}''')
needle='run, dst = append(run, p), append(dst, p.data)'
assert q.count(needle)==1
q=q.replace(needle,'''if !reuse{run=append(run,p)}
   dst=append(dst,p.data)''')
p.write_text(s[:a]+'var ma2319ReuseRun atomic.Bool\n\n'+q+s[z:])
