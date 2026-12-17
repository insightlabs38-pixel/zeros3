from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4870-compact-live-describe-") as d:
    f=Path(d)/"base.go"
    prior=Path(__file__).resolve().parent.parent/"ma4866/generate.py"
    subprocess.run([sys.executable,str(prior),str(a),str(f)],check=True)
    s=f.read_text()
def once(s,q,r):
    assert s.count(q)==1,q
    return s.replace(q,r)
i=s.index("func (srv *Server) handleSyncDescribeObject(")
j=s.index("\n// rootRef",i)
m=s[i:j]
m=once(m,"entry, man, err := srv.store.headReplicaVersion(bucket, key, version)","""wantComponents := r.URL.Query().Get("closure") == "1"
	var entry *objectEntry
	var man manifestV1
	var fast *servedManifest
	var err error
	if compactLiveDescribeMA4870.Load() && version=="" && !wantComponents {
		entry, fast, err = srv.store.headServed(bucket,key)
		if err==nil {
			if fast.chunkCount()>=1024 {
				man=fast.man
			} else {
				man=fast.manifest()
				fast=nil
			}
		}
	} else {
		entry,man,err=srv.store.headReplicaVersion(bucket,key,version)
	}""")
m=once(m, 'components := man.Chunks\n\twantComponents := r.URL.Query().Get("closure") == "1"', "components := man.Chunks")
q="writeSyncJSONWithLength(w, http.StatusOK, syncObjectDescriptor{"
m=once(m,q,"reply := syncObjectDescriptor{")
q="Metadata: metadata, Chunks: chunks,\n\t}, true)"
m=once(m,q,"""Metadata: metadata, Chunks: chunks,
	}
	if fast!=nil {
		if emitCompactLiveDescribeMA4870(w,reply,fast){return}
		refs:=fast.manifest().Chunks
		reply.Chunks=make([]syncChunkDescriptor,len(refs))
		for i,c:=range refs {reply.Chunks[i]=syncChunkDescriptor{SHA256:c.SHA256,Length:c.Length}}
	}
	writeSyncJSONWithLength(w,http.StatusOK,reply,true)""")
s=s[:i]+m+s[j:]
assert '"sync/atomic"' in s
s+="""

var compactLiveDescribeMA4870 atomic.Bool

func emitCompactLiveDescribeMA4870(w http.ResponseWriter, h syncObjectDescriptor, sm *servedManifest) bool {
	head,err:=json.Marshal(h)
	if err!=nil || !bytes.HasSuffix(head,[]byte(`,"chunks":null}`)) {
		return false
	}
	prefix:=head[:len(head)-len("null}")]
	if len(prefix)>30<<10 {return false}
	const first=`{"sha256":"`
	const middle=`","length":`
	var digits [24]byte
	n:=len(prefix)+len("[]}") + sm.chunkCount()-1
	for i:=0;i<sm.chunkCount();i++ {
		n+=len(first)+64+len(middle)+len(strconv.AppendInt(digits[:0],sm.length(i),10))+1
		if n>maxPeerResponseBytes {return false}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length",strconv.Itoa(n))
	w.WriteHeader(http.StatusOK)
	buf:=make([]byte,0,32<<10)
	buf=append(buf,prefix...)
	buf=append(buf,'[')
	for i:=0;i<sm.chunkCount();i++ {
		if cap(buf)-len(buf)<128 {
			if written,e:=w.Write(buf);e!=nil || written!=len(buf){return true}
			buf=buf[:0]
		}
		if i>0 {buf=append(buf,',')}
		buf=append(buf,first...)
		buf=hex.AppendEncode(buf,sm.sums[32*i:32*(i+1)])
		buf=append(buf,middle...)
		buf=strconv.AppendInt(buf,sm.length(i),10)
		buf=append(buf,'}')
	}
	buf=append(buf,']','}')
	_,_=w.Write(buf)
	return true
}
"""
b.write_text(s)
