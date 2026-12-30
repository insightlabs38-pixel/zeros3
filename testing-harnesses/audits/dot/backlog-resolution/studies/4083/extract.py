from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();a=s.index('func (p *repGTPack) Resolve()');b=s.index('// Port source:',a);f=s[a:b];assert f.count('stack = stack[:len(stack)-1]')==1
f=f.replace('func (p *repGTPack) Resolve()','func (p *repGTPack) auditResolve4083(clear bool, receipt *retained4083, source func(int,[]byte))')
f=f.replace('var stack []frame','''var stack []frame
 observe:=func(root bool){
  live,stale:=int64(0),int64(0);for i,f:=range stack[:cap(stack)]{if i<len(stack){live+=int64(cap(f.payload))}else{stale+=int64(cap(f.payload))}}
  receipt.MaxLive=max(receipt.MaxLive,live);receipt.MaxStale=max(receipt.MaxStale,stale);receipt.MaxCombined=max(receipt.MaxCombined,live+stale);receipt.StaleSum+=stale;receipt.Events++
  if root{runtime.GC();var m runtime.MemStats;runtime.ReadMemStats(&m);receipt.RootStale=append(receipt.RootStale,stale);receipt.RootHeap=append(receipt.RootHeap,m.HeapAlloc);runtime.KeepAlive(stack)}
 }
''')
f=f.replace('e.ID = repGTObjectID(p.Algo, t, payload)','e.ID = repGTObjectID(p.Algo, t, payload)\n source(i,payload)')
f=f.replace('stack = append(stack, frame{idx: i, payload: payload, kids: kids})','stack = append(stack, frame{idx: i, payload: payload, kids: kids})\n observe(false)')
f=f.replace('stack = stack[:len(stack)-1]','if clear {stack[len(stack)-1]=frame{}}\n stack = stack[:len(stack)-1]\n observe(false)')
needle='\t\t}\n\t}\n\tif done != n {';assert f.count(needle)==1
f=f.replace(needle,'\t\t}\n observe(true)\n\t}\n\tif done != n {')
Path(sys.argv[2]).write_text('package main\nimport "runtime"\n'+f)
