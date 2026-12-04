from pathlib import Path
s=Path('base.go.txt').read_text()
start=s.index('func projectionTraverse(')
end=s.index('// projectionReplicationDiscovery',start)
s=s[start:end]
s=s.replace('func projectionTraverse(dest, source *projectionPeer, mirror, strict bool)', 'func lr14OverlapTraverse(dest, source *projectionPeer, mirror, strict bool, state *lr14Waves)')
a='''		left, right, err := projectionPair(dest, source, projectionBranchesRequest, request, request)'''
assert s.count(a)==1
s=s.replace(a,'''		left, right, err := state.branches(dest, source, level, ids, bw, request)''')
for a in [
 'left, right, err := projectionPair(dest, source, projectionHintsRequest, request, request)',
 'left, right, err := projectionPair(dest, source, projectionRowsRequest,',
 'result, err := dest.exchange(projectionVerifyRequest, dest.token, projectionAppendEdits',
]:
 assert s.count(a)==1
 s=s.replace(a,'state.steps++\n\t\t'+a)
Path('lr14_overlap_generated_test.go').write_text('package main\nimport ("bytes";"maps";"slices")\n\n'+s)
