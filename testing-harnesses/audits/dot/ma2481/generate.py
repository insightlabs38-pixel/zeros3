from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
x='keepManifests bool'
assert s.count(x)==1
s=s.replace(x,x+'\n\tkeepWholeOnly bool')
a=s.index('func (s *Store) reachabilityScanOpts(');b=s.index('\nfunc ',a+5)
fn=s[a:b]
old='''if refs[st.aux]--; refs[st.aux] == 0 && !o.keepManifests {
					verdicts[st.aux] = nil // the last root naming this manifest has been merged
				}'''
assert fn.count(old)==1
fn=fn.replace('mergeSteps := func(lo, hi int) {','retainedWhole := 0\n\tmergeSteps := func(lo, hi int) {')
fn=fn.replace(old,'''if refs[st.aux]--; refs[st.aux] == 0 {
					if !o.keepManifests || o.keepWholeOnly && !needsRetainedWholeProof(verdicts[st.aux]) {
						verdicts[st.aux] = nil // its last root has merged
					} else if o.keepWholeOnly {
						retainedWhole++
					}
				}''')
old='''res.manifests = make(map[string]*reachManifest, len(res.ReferencedManifests))
		for i := range steps {
			if st := &steps[i]; st.kind == stepManifest && res.ReferencedManifests[st.uuid] {
				res.manifests[st.uuid] = verdicts[st.aux]
			}
		}'''
assert fn.count(old)==1
fn=fn.replace(old,'''capacity := len(res.ReferencedManifests)
		if o.keepWholeOnly {capacity=retainedWhole}
		res.manifests = make(map[string]*reachManifest, capacity)
		for i := range steps {
			if st := &steps[i]; st.kind == stepManifest && res.ReferencedManifests[st.uuid] {
				if v:=verdicts[st.aux];v!=nil{res.manifests[st.uuid]=v}
			}
		}''')
s=s[:a]+fn+s[b:]
helper='''
var ma2481OnlyWhole bool
var ma2481Observe func(*reachabilityResult)

func needsRetainedWholeProof(v *reachManifest) bool {
	if !v.loaded || !v.ok {return false} // the merge recorded its findings
	if len(v.ends)>1{return true}
	wanted,err:=decodeHexSHA256(v.objSHA)
	if err!=nil{return true} // later pass records its own invalid-digest result
	if len(v.ends)==1{return [32]byte(v.sums[:32])!=wanted}
	return v.total!=0 || wanted!=sha256.Sum256(nil)
}

'''
x='func (s *Store) Verify(deep bool) (VerifyResult, error) {'
assert s.count(x)==1
i=s.index(x);s=s[:i]+helper+s[i:]
x='reachOpts{deep: deep, keepManifests: deep}'
assert s.count(x)==1
s=s.replace(x,'reachOpts{deep: deep, keepManifests: deep, keepWholeOnly: deep && ma2481OnlyWhole && testHook == nil}')
x='s.verifyWholeObjects(&rr, &res)'
assert s.count(x)==1
s=s.replace(x,'if ma2481Observe!=nil {ma2481Observe(&rr)}\n\t\t'+x)
p.write_text(s)
