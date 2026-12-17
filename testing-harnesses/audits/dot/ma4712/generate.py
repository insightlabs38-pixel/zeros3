"""Test-only binary pack sweep versus direct primary lookups for metadata."""
import sys
from pathlib import Path
stock=Path(sys.argv[1]).read_text()
a=stock.index("func (s *Store) remoteOffload(opt ")
z=stock.index("\n// errOffloadShared",a)
s=stock[a:z]
def replace(t,a,b):
    if t.count(a)!=1: raise SystemExit("source drift: "+a)
    return t.replace(a,b,1)
s=replace(s,"s.computeReachabilityObserved(false,", "s.reachabilityScan(false,")
s=replace(s,"s.packUsages(rr.live())", "s.packUsagesLive(rr.liveSet())")
loop='''metadata := map[string]bool{}
	for _, u := range s.packUsagesLive(rr.liveSet()) {
		if u.LiveManifestRecords > 0 {
			metadata[u.ID] = true
		}
	}'''
def testTwin(name):
    t=replace(s,"remoteOffload(opt RemoteOffloadOptions)","remoteOffload"+name+"MA4712(opt RemoteOffloadOptions, note func([][]offloadMember))")
    t=replace(t,"groups := planRemoteObjects(cands, opt)","groups := planRemoteObjects(cands, opt)\n if note!=nil {note(groups)}")
    if name=="Direct":
        t=replace(t,loop,"metadata := offloadMetadataDirectMA4712(s.packSnap(), rr.manTbl)")
    return t
helper='''
func offloadMetadataDirectMA4712(state *packState, manifests *digestTable) map[string]bool {
    out:=make(map[string]bool)
    for _,sum:=range manifests.keys {
        p,ok:=state.lookup(sum)
        if !ok || state.isGone(uint32(p.pack)) {continue}
        info:=state.packs[p.pack]
        if !info.open && p.codec!=packCodecDict && p.codec!=packCodecNativeDict {
            out[info.id]=true
        }
    }
    return out
}
'''
Path(sys.argv[2]).write_text('package main\nimport("cmp";"context";"errors";"fmt";"os";"slices")\n'+helper+testTwin("Stock")+testTwin("Direct"))
