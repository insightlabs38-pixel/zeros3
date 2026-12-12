from pathlib import Path
import sys
import subprocess
p=Path(sys.argv[1])
subprocess.run([sys.executable, str(Path(__file__).resolve().parent.parent/'lr711'/'generate.py'), str(p)],check=True)
s=p.read_text().replace('lr711','lr712')
s=s.replace('var lr712SuppressSpeculative atomic.Bool','var lr712SuppressSpeculative, lr712Hold atomic.Bool\nvar lr712Deferred atomic.Int64')
a=s.index('func (m *manifestReader) span(');b=s.index('\n// primary is the packed record',a);q=s[a:b]
q=q.replace('if loc, ok := m.primary(sum, length); !ok || !m.pr.st.spanReadable(loc) {','loc,ok:=m.primary(sum,length)\n if !ok || !m.pr.st.spanReadable(loc) {')
needle='''if m.admit && m.cc.repeat(&sum){
  lr712RepeatPromoted.Add(1)
  return nil,false
 }'''
assert q.count(needle)==1
q=q.replace(needle,'''if m.admit && m.cc.repeat(&sum) {
  if lr712Hold.Load() && hi-lo<=4096 && 8*(hi-lo)<=length && isBlockedCodec(loc.codec) && remoteBodyAt(m.pr.st.packs[loc.pack].path)!=nil{
   lr712Deferred.Add(1)
  }else{
   lr712RepeatPromoted.Add(1)
   return nil,false
  }
 }''')
p.write_text(s[:a]+q+s[b:])
