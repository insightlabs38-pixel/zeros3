"""Generate exact benchmark variants, and selectable standalone engine patches."""
import argparse, pathlib, re
p=argparse.ArgumentParser()
p.add_argument('source',type=pathlib.Path)
p.add_argument('output',type=pathlib.Path)
p.add_argument('variant', choices=['benchmark','sparse','probe','merge','bounded','combo','resident','outline','dispatch','split'])
a=p.parse_args()
s=a.source.read_text()
start=s.index('func packUsagesForState(')
end=s.index('\n// PackSummary',start)
base=s[start:end]
asgn=base.index('\thasManifests :=')
tail=base.index('\n\tfor i := range us {',asgn)
prefix,body,suffix=base[:asgn],base[asgn:tail],base[tail:]
sparse='''
	// Dense and disk-backed states keep their sequential scan, including the
	// locator-run validation/fallback behavior. The largest resident level
	// is a lower bound on the indexed digest count (duplicates across levels).
	if sparsePackUsages(st, live) {
		account := func(sum *[32]byte, manifest bool) {
			r := st.best(sum)
			if r == nil { return }
			p := r.packIdx()
			codec := byte(r.lc >> 24)
			if st.packs[p].open || codec == packCodecDict || codec == packCodecNativeDict { return }
			u := &us[p]
			logical := int64(r.logical())
			u.LiveRecords++
			u.LiveBytes += int64(r.stored)
			u.LiveLogicalBytes += logical
			if manifest {
				u.LiveManifestRecords++
				u.LiveManifestLogicalBytes += logical
			}
		}
		for i := range live.chunks.keys {
			sum := &live.chunks.keys[i]
			account(sum, live.manifests.has(*sum))
		}
		for i := range live.manifests.keys {
			sum := &live.manifests.keys[i]
			if !live.chunks.has(*sum) { account(sum, true) }
		}
	} else {
'''
gate='''
func sparsePackUsages(st *packState, live *liveSet) bool {
	var largest int
	for _, ix := range st.levels {
		if ix.run != nil || ix.disk != nil { return false }
		largest = max(largest, len(ix.recs))
	}
	return largest >= 4096 && live.chunks.len()+live.manifests.len() <= largest/64
}
'''
old='''		if live.has(*sum) {
'''
split='''		isManifest := hasManifests && live.manifests.has(*sum)
		if isManifest || live.chunks.has(*sum) {
'''
probe=body.replace(old,split).replace('if hasManifests && live.hasManifest(*sum) {','if isManifest {')
assert probe!=body and old in body
merged=body.replace('for sum, loc := range st.primaries() {','''walk := st.primaries()
	if len(st.levels) > 1 && !slices.ContainsFunc(st.levels, func(ix *locIndex) bool { return ix.run != nil || ix.disk != nil }) {
		walk = st.primariesMerged
	}
	for sum, loc := range walk {''')
resident=r"""
	if len(st.levels)==1 && st.gone==nil && st.levels[0].run==nil && st.levels[0].disk==nil {
		recs:=st.levels[0].recs
		hasManifests:=live.anyManifests()
		for i:=range recs {
			r:=&recs[i]
			codec:=byte(r.lc>>24)
			idx:=r.packIdx()
			if st.packs[idx].open || codec==packCodecDict || codec==packCodecNativeDict { continue }
			manifest:=hasManifests && live.manifests.has(r.sum)
			if !manifest && !live.chunks.has(r.sum) { continue }
			u:=&us[idx]
			logical:=int64(r.logical())
			u.LiveRecords++
			u.LiveBytes+=int64(r.stored)
			u.LiveLogicalBytes+=logical
			if manifest {
				u.LiveManifestRecords++
				u.LiveManifestLogicalBytes+=logical
			}
		}
	} else {
"""
def outline(dispatch=False):
    loop=sparse.split('if sparsePackUsages(st, live) {',1)[1].rsplit('} else {',1)[0]
    helper='\nfunc fillSparsePackUsages(st *packState, live *liveSet, us []packUsage) {\n'+loop+'\n}\n'
    if dispatch:
        wrapper="""
func packUsagesForState(st *packState, live *liveSet) []packUsage {
    if sparsePackUsages(st,live) { return packUsagesForStateSparse(st,live) }
    return packUsagesForStateScan(st,live)
}

"""
        sp=prefix.replace("packUsagesForState(","packUsagesForStateSparse(")+'fillSparsePackUsages(st,live,us)'+suffix
        return wrapper+base.replace("packUsagesForState(","packUsagesForStateScan(")+sp+helper+gate
    return prefix+'if sparsePackUsages(st,live) { fillSparsePackUsages(st,live,us) } else {\n'+body+'\n}'+suffix+helper+gate

def emit(v):
    if v=='outline': return outline()
    if v=='dispatch': return outline(True)
    if v=='split':
        old=base.replace("packUsagesForState(","packUsagesForStateScan(")
        new=(prefix+resident+body+'\n\t}'+suffix).replace("packUsagesForState(","packUsagesForStateScan(")
        return outline(True).replace(old,new)
    if v=='sparse': return prefix+sparse+body+'\n\t}'+suffix+gate
    if v=='resident': return prefix+resident+body+'\n\t}'+suffix
    if v=='probe': return prefix+probe+suffix
    if v=='merge': return prefix+merged+suffix
    if v=='bounded': return prefix+sparse+merged+'\n\t}'+suffix+gate
    if v=='combo': return prefix+sparse+probe+'\n\t}'+suffix+gate
if a.variant=='benchmark':
    out='package main\n\nimport "slices"\n\n'
    out += base.replace("packUsagesForState(", "ma35Reference(")
    out += emit("sparse").split("\nfunc sparsePackUsages(")[0].replace("sparsePackUsages(st, live)", "true").replace("packUsagesForState(", "ma35AlwaysProbe(")
    for v in ('sparse','probe','merge','bounded','combo','resident','outline','dispatch'):
        out += emit(v).replace('packUsagesForState(', 'ma35'+v.title()+'(').replace('sparsePackUsages(', 'ma35Gate'+v.title()+'(').replace('fillSparsePackUsages(', 'ma35Fill'+v.title()+'(').replace('packUsagesForStateSparse(', 'ma35SparseBranch'+v.title()+'(').replace('packUsagesForStateScan(', 'ma35ScanBranch'+v.title()+'(')
else:
    out=s[:start]+emit(a.variant)+s[end:]
a.output.write_text(out)
