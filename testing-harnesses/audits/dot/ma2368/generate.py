from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('// remoteOffload uploads');z=s.index('var planned int64',a);q=s[a:z]
before='''metadata := map[string]bool{}
	for _, u := range s.packUsagesLive(rr.liveSet()) {
		if u.LiveManifestRecords > 0 {
			metadata[u.ID] = true
		}
	}'''
assert q.count(before)==1
q=q.replace(before,'metadata := offloadMetadataPacks(s.packSnap(), rr.liveSet())')
before='// remoteOffload uploads'
after='''// remoteDirectManifestLimit bounds point lookups on compact locator runs.
// Where manifests are dense the ordinary sequential pass avoids one
// per-manifest temporary lookup result (MA2359/MA2366).
const remoteDirectManifestLimit=128

func offloadMetadataPacks(st *packState, live *liveSet) map[string]bool {
    metadata:=map[string]bool{}
    // The ordinary offload reachability scan supplies binary tables, not
    // a graph-backed live set. Preserve the full walk for any other source.
    if live.g==nil && live.manifests != nil && live.manifests.len()<=remoteDirectManifestLimit {
        for _,sum:=range live.manifests.keys {
            loc,ok:=st.lookup(sum)
            if !ok||st.isGone(uint32(loc.pack))||loc.codec==packCodecDict||loc.codec==packCodecNativeDict {continue}
            if p:=st.packs[loc.pack];!p.open {metadata[p.id]=true}
        }
        return metadata
    }
    for _,u:=range packUsagesForState(st,live) {
        if u.LiveManifestRecords>0 {metadata[u.ID]=true}
    }
    return metadata
}

// remoteOffload uploads'''
assert q.count(before)==1
p.write_text(s[:a]+q.replace(before,after)+s[z:])
