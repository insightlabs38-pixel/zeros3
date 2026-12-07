#!/usr/bin/env python3
from pathlib import Path
import difflib,sys
a=Path(sys.argv[1]).read_text()
where="// reachabilityResult is computeReachability's output: the authoritative"
s='''type wholeManifestRef struct {
	uuid string
	manifest *reachManifest
}

'''
assert a.count(where)==1
b=a.replace(where,s+where)
b=b.replace('manifests     map[string]*reachManifest // live manifest UUID -> decoded manifest (reachOpts.keepManifests)','manifests     []wholeManifestRef       // distinct referenced UUIDs for deep proof (reachOpts.keepManifests)')
old='''	if o.keepManifests {
		res.manifests = make(map[string]*reachManifest, len(res.ManifestSHA))
		for i := range steps {
			if st := &steps[i]; st.kind == stepManifest && res.referencesManifest341(st.uuid) {
				res.manifests[st.uuid] = verdicts[st.aux]
			}
		}
	}'''
new='''	if o.keepManifests {
		res.manifests = make([]wholeManifestRef, 0, len(res.ManifestSHA))
		// uniq is already one slot per UUID. All roots sharing that UUID
		// reference the same verdict slot; membership is checked below.
		for _, i := range uniq {
			st := &steps[i]
			if res.referencesManifest341(st.uuid) {
				res.manifests = append(res.manifests, wholeManifestRef{st.uuid, verdicts[st.aux]})
			}
		}
	}'''
assert b.count(old)==1
b=b.replace(old,new)
old='uuids := slices.Sorted(maps.Keys(rr.manifests))'
new='''manifests := rr.manifests
	slices.SortFunc(manifests, func(a, b wholeManifestRef) int { return cmp.Compare(a.uuid,b.uuid) })'''
assert b.count(old)==1
at=b.index('func (s *Store) verifyWholeObjects(')
end=b.index('// =============================================================================',at)
head,mid,tail=b[:at],b[at:end],b[end:]
mid=mid.replace(old,new).replace('len(uuids)','len(manifests)').replace('id := uuids[k]\n\t\t\tm := rr.manifests[id]','id, m := manifests[k].uuid, manifests[k].manifest')
b=head+mid+tail
Path(sys.argv[2]).write_text(b)
