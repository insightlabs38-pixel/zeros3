from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def part(start,end,change):
 global s
 a=s.index(start); b=s.index(end,a)
 t=s[a:b]
 nt=change(t)
 assert t!=nt
 s=s[:a]+nt+s[b:]
def once(s,a,b):
 assert s.count(a)==1,(a,s.count(a))
 return s.replace(a,b)
part('type nativeBatchObject struct','type nativeBatchItem struct',lambda t:once(t,'RetainedVersion string `json:"retained_version,omitempty"`','RetainedVersion string `json:"retained_version,omitempty"`\n\tIdentityOnly bool `json:"identity_only,omitempty"`'))
part('type syncObjectDescriptor struct','type syncIdentity struct',lambda t:once(t,'AuthorityBases      []string              `json:"authority_bases,omitempty"`','AuthorityBases      []string              `json:"authority_bases,omitempty"`\n\tNativeIdentityOnly bool `json:"native_identity_only,omitempty"`'))
part('case nativeBatchDescribe:','case nativeBatchNegotiate:',lambda t:once(t,'var captured nativeBatchWriter','''if item.IdentityOnly {
				query.Set("native-identity-only", "1")
			}
			var captured nativeBatchWriter'''))
part('func (srv *Server) handleSyncDescribeObject','// rootRef identifies',lambda t:once(once(t,'''	chunks := make([]syncChunkDescriptor, len(man.Chunks))
	for i, c := range man.Chunks {
		chunks[i] = syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length}
	}''','''	project := r.URL.Query().Get("native-identity-only") == "1"
	var chunks []syncChunkDescriptor
	if !project {
		chunks = make([]syncChunkDescriptor, len(man.Chunks))
		for i, c := range man.Chunks {
			chunks[i] = syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length}
		}
	}'''),'Metadata: metadata, Chunks: chunks,','Metadata: metadata, Chunks: chunks, NativeIdentityOnly: project,'))
part('func nativeObjectDescription','// replicateNativeNamespace replicates',lambda t:once(t,'var bytes int64','''if desc.NativeIdentityOnly {
		if !requested.IdentityOnly || desc.Chunks != nil || desc.Size < 0 {
			return desc, errors.New("native identity descriptor does not match the requested projection")
		}
		return desc, nil
	}
	// Older servers ignore the optional request and send their complete
	// descriptors; still verify every length and digest in that case.
	var bytes int64'''))
part('func planDirSyncWindow','// dirSyncCommitChunks',lambda t:once(t,'objects[i] = nativeBatchObject{Bucket: job.cfg.Bucket, Key: job.cfg.Key}','objects[i] = nativeBatchObject{Bucket: job.cfg.Bucket, Key: job.cfg.Key, IdentityOnly: true}'))
part('func planNativeReplWindow','\nfunc ',lambda t:once(t,'nativeBatchObject{Bucket: cfg.Dest.Bucket, Key: key}','nativeBatchObject{Bucket: cfg.Dest.Bucket, Key: key, IdentityOnly: true}'))
Path(sys.argv[2]).write_text(s)
