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
q=q.replace(old,'metadata := remoteOffloadMetadataPacks(s.packSnap(), rr.liveSet())')
helper='''// On disk, the full primary iterator materializes rows unrelated to the
// question we ask here: which sealed packs have a live primary manifest?
// Use individual lookup only when the in-pass manifest set is sparse relative
// to the existing disk runs. Keep the scan for resident or graph-backed sets.
func remoteOffloadProbeManifests(st *packState, live *liveSet) bool {
 if live.g != nil {return false}
 var rows int64
 for _, ix := range st.levels {
  if ix.run != nil {rows += int64(ix.run.run.count)}
 }
 return rows > 0 && int64(live.manifests.len()) <= rows/2
}

func remoteOffloadMetadataPacks(st *packState, live *liveSet) map[string]bool {
 kept := map[string]bool{}
 if remoteOffloadProbeManifests(st, live) {
  for _, sum := range live.manifests.keys {
   if loc, ok := st.lookup(sum); ok {
    p := st.packs[loc.pack]
    if !p.open && loc.codec != packCodecDict && loc.codec != packCodecNativeDict {
     kept[p.id] = true
    }
   }
  }
  return kept
 }
 for _, u := range packUsagesForState(st, live) {
  if u.LiveManifestRecords > 0 {kept[u.ID] = true}
 }
 return kept
}

'''
intro=s.rfind('// remoteOffload uploads',0,a)
assert intro>0
p.write_text(s[:intro]+helper+s[intro:a]+q+s[z:])
