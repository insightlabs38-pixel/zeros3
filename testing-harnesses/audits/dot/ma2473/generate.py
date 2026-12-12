from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type syncPlan struct {');b=s.index('\n// negotiateSyncMissing',a)
core='''type syncPlan struct {
	ordered      []syncChunkDescriptor
	unique       []syncChunkDescriptor
	offsetBySHA  map[string]int64
	logicalBytes int64
}

func buildSyncPlan(chunks []syncLocalChunk, total int64) syncPlan {
	plan := syncPlan{ordered: make([]syncChunkDescriptor,len(chunks)), offsetBySHA: make(map[string]int64, len(chunks)), logicalBytes: total}
	for i,c := range chunks {
		d := syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length}
		plan.ordered[i]=d
		if _,ok:=plan.offsetBySHA[c.SHA256];ok {
			continue
		}
		plan.unique = append(plan.unique,d)
		plan.offsetBySHA[c.SHA256] = c.Offset
	}
	return plan
}

// buildDescriptorSyncPlan borrows the immutable remote manifest rows.
// Remote relay addresses bodies by digest, not by local-file offsets.
func buildDescriptorSyncPlan(chunks []syncChunkDescriptor, total int64) syncPlan {
	plan:=syncPlan{ordered:chunks,logicalBytes:total}
	seen:=make(map[string]struct{},len(chunks))
	for _,c:=range chunks{
		if _,ok:=seen[c.SHA256];ok{continue}
		seen[c.SHA256]=struct{}{}
		plan.unique=append(plan.unique,c)
	}
	return plan
}
'''
s=s[:a]+core+s[b:]
old='''chunks := make([]syncLocalChunk, len(desc.Chunks))
	for i, c := range desc.Chunks {
		chunks[i] = syncLocalChunk{SHA256: c.SHA256, Length: c.Length}
	}
	plan := buildSyncPlan(chunks, desc.Size)'''
assert s.count(old)==2
s=s.replace(old,'plan := buildDescriptorSyncPlan(desc.Chunks, desc.Size)')
a=s.index('func commitSyncObject(')
x=s.index('\tchunks := make(',a);y=s.index('\tcontentType :=',x)
assert 'range plan.ordered' in s[x:y]
s=s[:x]+'''	chunks := plan.ordered
	if chunks == nil {
		chunks = []syncChunkDescriptor{} // preserve [] rather than null on the wire
	}
'''+s[y:]
p.write_text(s)
