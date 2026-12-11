from pathlib import Path
p=Path(__file__).resolve().parent
e=p/'src/zeros3.go'
s=e.read_text()
a=s.index('func (s *Store) remoteOffload(opt RemoteOffloadOptions)')
z=s.index('// errOffloadShared',a)
f=s[a:z]
x='rr, err := s.computeReachabilityObserved(false, func(scope rootScope, bucket, key string, chunks []chunkRef) {'
assert f.count(x)==1
f=f.replace(x,'''observe:=s.computeReachabilityObserved
 mode:=ma1239Mode.Load()
 if mode!=0{observe=s.reachabilityScan}
 rr, err := observe(false, func(scope rootScope, bucket, key string, chunks []chunkRef) {''')
x='''metadata := map[string]bool{}
	for _, u := range s.packUsages(rr.live()) {
		if u.LiveManifestRecords > 0 {
			metadata[u.ID] = true
		}
	}'''
assert f.count(x)==1
f=f.replace(x,'''metadata := ma1239ManifestPacks(s, &rr, mode)''')
insert='''func ma1239ManifestPacks(s *Store,rr *reachabilityResult,mode int64) map[string]bool{
 metadata:=make(map[string]bool)
 if mode==2&&rr.manTbl!=nil{
   st:=s.packSnap()
   for _,sum:=range rr.manTbl.keys{
    loc,ok:=st.lookup(sum)
    if !ok || st.packs[loc.pack].open || st.isGone(uint32(loc.pack)) ||
       loc.codec==packCodecDict || loc.codec==packCodecNativeDict{continue}
    metadata[st.packs[loc.pack].id]=true
   }
   return metadata
 }
 var usages []packUsage
 if mode!=0{usages=s.packUsagesLive(rr.liveSet())}else{usages=s.packUsages(rr.live())}
 for _,u:=range usages{if u.LiveManifestRecords>0{metadata[u.ID]=true}}
 return metadata
}

'''
e.write_text(s[:a]+insert+f+s[z:])
