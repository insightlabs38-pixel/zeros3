#!/usr/bin/env python3
from pathlib import Path
import difflib,sys
a=Path(sys.argv[1]).read_text()
b=a
def one(before,after):
 global b
 assert b.count(before)==1,before
 b=b.replace(before,after,1)
x="// reachabilityResult is computeReachability's output: the authoritative"
one(x,'''type wholeManifestRef struct {
	uuid string
	manifest *reachManifest
}

'''+x)
one('manifests     map[string]*reachManifest // live manifest UUID -> decoded manifest (reachOpts.keepManifests)','manifests     []wholeManifestRef       // distinct referenced UUIDs for deep proof (reachOpts.keepManifests)')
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
one(old,new)
one('uuids := slices.Sorted(maps.Keys(rr.manifests))','''manifests := rr.manifests
	slices.SortFunc(manifests, func(a, b wholeManifestRef) int { return cmp.Compare(a.uuid, b.uuid) })''')
one('found := make([][]VerifyIssue, len(uuids))','found := make([][]VerifyIssue, len(manifests))')
one('parallelForState(len(uuids), workers, 4, func() *packHandles {','parallelForState(len(manifests), workers, 4, func() *packHandles {')
one('id := uuids[k]\n\t\t\tm := rr.manifests[id]','id, m := manifests[k].uuid, manifests[k].manifest')
assert 'h.data165 = &packDataScratch165{limit: cdcMaxChunkSize}' in b
Path(sys.argv[2]).write_text(b)
