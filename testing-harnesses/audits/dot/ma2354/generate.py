from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/'ma2349'/'generate.py'),str(p)],check=True)
s=p.read_text();a=s.index('// remoteOffload uploads');z=s.index('var planned int64',a);q=s[a:z]
def sub(a,b):
 global q
 assert q.count(a)==1,(a,q.count(a))
 q=q.replace(a,b)
sub('// remoteOffload uploads','''var ma2354MetaMode atomic.Uint32

// Like packUsagesForState, count only a digest's live primary record in a
// sealed pack; do not count the special dictionary codecs. Preserve the
// existing ID-only semantics across all tiers, including hot packs.
func ma2354ManifestPacks(st *packState, manifests *digestTable) map[string]bool {
 out:=map[string]bool{}
 for _,sum:=range manifests.keys {
  loc,ok:=st.lookup(sum)
  if !ok || st.isGone(uint32(loc.pack)) || loc.codec==packCodecDict || loc.codec==packCodecNativeDict {continue}
  p:=st.packs[loc.pack]
  if !p.open{out[p.id]=true}
 }
 return out
}

// remoteOffload uploads''')
sub('rr, err := s.computeReachabilityObserved(false, func(scope rootScope, bucket, key string, chunks []chunkRef) {','''metaMode:=ma2354MetaMode.Load()
 scan:=s.computeReachabilityObserved
 if metaMode!=0&&metaMode!=2{scan=s.reachabilityScan}
 rr, err := scan(false, func(scope rootScope, bucket, key string, chunks []chunkRef) {''')
sub('''metadata := map[string]bool{}
	for _, u := range s.packUsages(rr.live()) {
		if u.LiveManifestRecords > 0 {
			metadata[u.ID] = true
		}
	}''','''var metadata map[string]bool
 if metaMode==3{
  metadata=ma2354ManifestPacks(s.packSnap(), rr.manTbl)
 }else{
  var usage []packUsage
  if metaMode==1{usage=s.packUsagesLive(rr.liveSet())}else{usage=s.packUsages(rr.live())}
  metadata=map[string]bool{}
  for _,u:=range usage{if u.LiveManifestRecords>0{metadata[u.ID]=true}}
 }''')
p.write_text(s[:a]+q+s[z:])
