from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
once('''	for i, c := range plan.ordered {
		chunks[i] = syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length}
	}
	contentType := cfg.ContentType''','''	for i, c := range plan.ordered {
		chunks[i] = syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length}
	}
	return commitSyncChunks(cfg, chunks, pre)
}

func commitSyncChunks(cfg syncClientConfig, chunks []syncChunkDescriptor, pre syncPrecondition) (syncCommitResponse, error) {
	// The old builder always wrote [] for an empty object, even if the
	// source sent null. Preserve the exact commit wire representation.
	if chunks == nil {
		chunks = []syncChunkDescriptor{}
	}
	contentType := cfg.ContentType''')
once('''type replicationPlan struct {''','''// uniqueReplicaChunks preserves the first occurrence and reuses the
// source descriptor on the all-distinct path. Replica plans never
// reread a local file and do not need any SHA-to-offset map.
func uniqueReplicaChunks(src []syncChunkDescriptor) []syncChunkDescriptor {
	if len(src) < 2 {
		return src
	}
	seen := make(map[string]struct{}, min(len(src), 256))
	var out []syncChunkDescriptor
	for i, c := range src {
		if _, exists := seen[c.SHA256]; exists {
			if out == nil {
				out = slices.Clone(src[:i])
			}
			continue
		}
		seen[c.SHA256] = struct{}{}
		if out != nil {
			out = append(out, c)
		}
	}
	if out == nil {
		return src
	}
	return out
}

type replicationPlan struct {''')
once('''	destDiscovery syncDiscoveryResponse
	plan          syncPlan
	missing''','''	destDiscovery syncDiscoveryResponse
	unique        []syncChunkDescriptor
	missing''')
a=s.index('func planReplication(cfg'); b=s.index('// executeReplicationPlan finishes',a)
t=s[a:b]
prev='''	chunks := make([]syncLocalChunk, len(desc.Chunks))
	for i, c := range desc.Chunks {
		chunks[i] = syncLocalChunk{SHA256: c.SHA256, Length: c.Length}
	}
	plan := buildSyncPlan(chunks, desc.Size)'''
assert t.count(prev)==1
t=t.replace(prev,'	unique := uniqueReplicaChunks(desc.Chunks)').replace('plan.unique','unique').replace('plan.ordered','desc.Chunks').replace('plan: plan,','unique: unique,')
s=s[:a]+t+s[b:]
s=s.replace('p.plan.ordered','p.desc.Chunks').replace('p.plan.unique','p.unique')
once('commitSyncObject(destCommitCfg, p.plan, p.pre)','commitSyncChunks(destCommitCfg, p.desc.Chunks, p.pre)')
assert s.count('commitSyncObject(destCommitCfg, p.plan, syncPrecondition{')==2
s=s.replace('commitSyncObject(destCommitCfg, p.plan, syncPrecondition{','commitSyncChunks(destCommitCfg, p.desc.Chunks, syncPrecondition{')
s=s.replace('plan.ordered/plan.unique/missing','desc.Chunks/unique/missing')
Path(sys.argv[2]).write_text(s)
