import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
a=s.index("func (s *Store) remoteOffload(opt ")
z=s.index("\n// errOffloadShared",a)
t=s[a:z]
old='''metadata := map[string]bool{}
	for _, u := range s.packUsages(rr.live()) {
		if u.LiveManifestRecords > 0 {
			metadata[u.ID] = true
		}
	}'''
for src,dst in (
 ("s.computeReachabilityObserved(false,","s.reachabilityScan(false,"),
 (old,"metadata := offloadMetadataPacks(s.packSnap(), &rr)"),
):
 if t.count(src)!=1:raise SystemExit("source drift "+src)
 t=t.replace(src,dst)
helper='''// offloadUseManifestLocator keeps the full binary sweep for small or
// metadata-dense cases. A single live pack's distinct record count is
// a conservative denominator; summing copies across packs is not.
func offloadUseManifestLocator(st *packState,n int) bool {
    largest:=0
    for i,p:=range st.packs {
        if !p.open&&!st.isGone(uint32(i)) {largest=max(largest,p.records-p.dicts)}
    }
    return largest>=32<<10 && n<=largest/64
}

func offloadMetadataPacks(st *packState, rr *reachabilityResult) map[string]bool {
    metadata:=map[string]bool{}
    roots:=rr.manTbl
    if roots==nil || !offloadUseManifestLocator(st,roots.len()) {
        for _,u:=range packUsagesForState(st,rr.liveSet()) {
            if u.LiveManifestRecords>0 {metadata[u.ID]=true}
        }
        return metadata
    }
    keep:=func(loc packLoc){
        if st.isGone(uint32(loc.pack)){return}
        p:=st.packs[loc.pack]
        if !p.open&&loc.codec!=packCodecDict&&loc.codec!=packCodecNativeDict {metadata[p.id]=true}
    }
    if len(roots.keys)>=32 && slices.ContainsFunc(st.levels,func(ix *locIndex)bool{return ix.run!=nil}){
        var found [128]*locRec
        for start:=0;start<len(roots.keys);start+=len(found){
            group:=roots.keys[start:min(start+len(found),len(roots.keys))]
            matches:=found[:len(group)]
            clear(matches)
            st.bestMany(group,matches)
            for _,r:=range matches{if r!=nil{keep(r.loc())}}
        }
        return metadata
    }
    for _,sha:=range roots.keys {
        if loc,ok:=st.lookup(sha);ok {keep(loc)}
    }
    return metadata
}

'''
Path(sys.argv[2]).write_text(s[:a]+helper+t+s[z:])
