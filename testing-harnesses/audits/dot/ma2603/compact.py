from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
# DF88 factored this accounting helper out of planReplication.
once('func missingTotals(plan syncPlan, missing map[string]bool)', 'func missingTotals(unique, ordered []syncChunkDescriptor, missing map[string]bool)')
once('missingTotals(plan, missing)', 'missingTotals(unique, desc.Chunks, missing)')
once('missingTotals(p.plan, missing)', 'missingTotals(p.unique, p.desc.Chunks, missing)')
a=s.index('func missingTotals('); b=s.index('// renegotiate refreshes',a)
s=s[:a]+s[a:b].replace('range desc.Chunks','range ordered')+s[b:]
once('''	recent := make([]*authReplStep, authReplLookahead)''','''	// Staleness consumes only the last successful unique digest slices.
	// Keep neither the completed closure nor the negotiation and commit state.
	recent := make([][]syncChunkDescriptor, authReplLookahead)''')
once('''		recent[i%len(recent)] = st''','''		if st.err == nil {
			recent[i%len(recent)] = st.p.unique
		} else {
			recent[i%len(recent)] = nil
		}''')
once('func (st *authReplStep) stale(recent []*authReplStep, i int) bool {','func (st *authReplStep) stale(recent [][]syncChunkDescriptor, i int) bool {')
once('func (st *authReplStep) finish(recent []*authReplStep, i int) {','func (st *authReplStep) finish(recent [][]syncChunkDescriptor, i int) {')
once('''		prev := recent[j%len(recent)]
		if prev == nil || prev.err != nil {
			continue
		}
		for _, d := range prev.p.unique {''','''		for _, d := range recent[j%len(recent)] {''')
Path(sys.argv[2]).write_text(s)
