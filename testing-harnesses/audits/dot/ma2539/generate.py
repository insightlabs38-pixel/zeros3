from pathlib import Path
import sys
p,q,t=map(Path,sys.argv[1:])
s=p.read_text()
a=s.index('func (srv *Server) writeSyncObjectDescriptor(')
b=s.index('// rootRef identifies one authoritative GC root',a)
old=s[a:b]
new=old
def change(x,y):
 global new
 assert new.count(x)==1,(x[:75],new.count(x))
 new=new.replace(x,y,1)
change('''	entry, man, err := srv.store.headReplicaVersion(bucket, key, version)''','''	var entry *objectEntry
	var man manifestV1
	var served *servedManifest
	var err error
	if version == "" && !wantComponents {
		// Same verified lookup as HeadObject, but we only need one roster.
		entry, served, err = srv.store.headServed(bucket, key)
		if err == nil {
			man = served.man
		}
	} else {
		entry, man, err = srv.store.headReplicaVersion(bucket, key, version)
	}''')
change('''	chunks := make([]syncChunkDescriptor, len(man.Chunks))
	for i, c := range man.Chunks {
		chunks[i] = syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length}
	}''','''	var chunks []syncChunkDescriptor
	if served != nil {
		chunks = make([]syncChunkDescriptor, served.chunkCount())
		for i := range chunks {
			chunks[i] = syncChunkDescriptor{
				SHA256: hex.EncodeToString(served.sums[i*32 : i*32+32]), Length: served.length(i),
			}
		}
	} else {
		chunks = make([]syncChunkDescriptor, len(man.Chunks))
		for i, c := range man.Chunks {
			chunks[i] = syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length}
		}
	}''')
q.write_text(s[:a]+new+s[b:])
t.write_text('package main\nimport("encoding/hex";"errors";"net/http";"slices")\n'+old.replace('func (srv *Server) writeSyncObjectDescriptor(','func ma2539OldDescriptor(srv *Server, ',1))
