from pathlib import Path
import sys
p,q,t=map(Path,sys.argv[1:])
s=p.read_text()
start=s.index('func (srv *Server) writeNativeBatchDescribe(')
end=s.index('func decodeNativeBatch[',start)
ref=s[start:end]
x=s.index('func (srv *Server) handleSyncDescribeObject(')
y=s.index('// rootRef identifies one authoritative GC root',x)
old=s[x:y]
assert old.count('r.URL.Query()')==5
new=old.replace('''	bucket := r.URL.Query().Get("bucket")
	key := r.URL.Query().Get("key")
	version := r.URL.Query().Get("retained-version")''','''	q := r.URL.Query()
	srv.writeSyncObjectDescriptor(w, q.Get("bucket"), q.Get("key"), q.Get("retained-version"),
		q.Get("closure") == "1", q.Get("closure-bases") == "1")
}

func (srv *Server) writeSyncObjectDescriptor(w http.ResponseWriter, bucket, key, version string, wantComponents, wantBases bool) {''')
new=new.replace('\twantComponents := r.URL.Query().Get("closure") == "1"\n','')
new=new.replace('r.URL.Query().Get("closure-bases") == "1"','wantBases')
assert new.count('r.URL.Query()')==1
rn=ref.replace('''		query := url.Values{"bucket": {item.Bucket}, "key": {item.Key}, "retained-version": {item.RetainedVersion}}
		req := &http.Request{URL: &url.URL{RawQuery: query.Encode()}}
		var captured nativeDescribeWriter
		srv.handleSyncDescribeObject(&captured, req)''','''		var captured nativeDescribeWriter
		srv.writeSyncObjectDescriptor(&captured, item.Bucket, item.Key, item.RetainedVersion, false, false)''')
assert rn!=ref
q.write_text(s[:start]+rn+s[end:x]+new+s[y:])
head='package main\nimport("encoding/hex";"errors";"net/http";"net/url";"slices";"strconv")\n'
ref=ref.replace('func (srv *Server) writeNativeBatchDescribe(','func ma2538OldBatch(srv *Server, ').replace('srv.handleSyncDescribeObject(&captured, req)','ma2538OldObject(srv, &captured, req)')
old=old.replace('func (srv *Server) handleSyncDescribeObject(','func ma2538OldObject(srv *Server, ')
t.write_text(head+ref+old)
