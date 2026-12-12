from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma2218/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func (s *Store) remoteOffload(');z=s.index('// errOffloadShared defers',a);q=s[a:z]
old='''metadata := map[string]bool{}
	for _, u := range s.packUsagesLive(rr.liveSet()) {
		if u.LiveManifestRecords > 0 {
			metadata[u.ID] = true
		}
	}'''
assert q.count(old)==1
q=q.replace(old,'''metadata := map[string]bool{}
 lv:=rr.liveSet()
 if ma2220Lookup.Load() && lv.g==nil{
  view:=s.packSnap()
  for _,sum:=range lv.manifests.keys{
   if loc,ok:=view.lookup(sum);ok{
    p:=view.packs[loc.pack]
    if !p.open&&loc.codec!=packCodecDict&&loc.codec!=packCodecNativeDict{metadata[p.id]=true}
   }
  }
 }else{
  for _,u:=range s.packUsagesLive(lv){if u.LiveManifestRecords>0{metadata[u.ID]=true}}
 }
 if ma2220Metadata!=nil{
  ma2220Metadata=append(ma2220Metadata,slices.Sorted(maps.Keys(metadata))...)
 }''')
old='groups := planRemoteObjects(cands, opt)'
assert q.count(old)==1
q=q.replace(old,old+'''
 if ma2220Trace!=nil{
  for _,g:=range groups{
   var ids []string
   for _,m:=range g{ids=append(ids,m.info.id+"="+m.cohort)}
   ma2220Trace=append(ma2220Trace,strings.Join(ids,"/"))
  }
 }''')
p.write_text(s[:a]+'''var ma2220Lookup atomic.Bool
var ma2220Trace,ma2220Metadata []string

'''+q+s[z:])
