from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) ma1973Plan(')
b=s.index('// writeBundleManifestRecords',a)
v=s[a:b].replace('ma1973','ma1974')
old='''var priorSHA string
 var prior []chunkRef'''
assert v.count(old)==1
v=v.replace(old,'''type recentVector struct{sha string;chunks []chunkRef}
 var recent [2]recentVector''',1)
old='''if len(prior)>=8 && m.ObjectSHA256==priorSHA && slices.Equal(prior,m.Chunks){continue}
  if len(m.Chunks)>=8{priorSHA,prior=m.ObjectSHA256,m.Chunks}else{priorSHA,prior="",nil}'''
assert v.count(old)==1
v=v.replace(old,'''if len(m.Chunks)>=8&&len(m.Chunks)<=4096{
   if m.ObjectSHA256==recent[0].sha&&slices.Equal(recent[0].chunks,m.Chunks){continue}
   if m.ObjectSHA256==recent[1].sha&&slices.Equal(recent[1].chunks,m.Chunks){
    recent[0],recent[1]=recent[1],recent[0]
    continue
   }
   recent[1],recent[0]=recent[0],recentVector{m.ObjectSHA256,m.Chunks}
  }''',1)
p.write_text(s[:b]+v+s[b:])
