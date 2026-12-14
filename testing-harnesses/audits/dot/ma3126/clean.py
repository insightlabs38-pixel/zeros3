from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (srv *Server) handleSyncDescribeObject(')
j=s.index('// rootRef identifies one authoritative GC root',i)
old=s[i:j]
a='''	bucket := r.URL.Query().Get("bucket")
	key := r.URL.Query().Get("key")
	version := r.URL.Query().Get("retained-version")'''
b='''    q:=r.URL.Query()
    srv.writeSyncObjectDescriptor(w,q.Get("bucket"),q.Get("key"),q.Get("retained-version"),q.Get("closure")=="1",q.Get("closure-bases")=="1")
}

func (srv *Server) writeSyncObjectDescriptor(w http.ResponseWriter,bucket,key,version string,wantComponents,wantBases bool){'''
assert old.count(a)==1 and old.count('r.URL.Query()')==5
new=old.replace(a,b,1).replace('\twantComponents := r.URL.Query().Get("closure") == "1"\n','').replace('r.URL.Query().Get("closure-bases") == "1"','wantBases')
assert new.count('r.URL.Query()')==1
s=s[:i]+new+s[j:]
a='''			query := url.Values{"bucket": {item.Bucket}, "key": {item.Key}, "retained-version": {item.RetainedVersion}}
			var captured nativeBatchWriter
			srv.handleSyncDescribeObject(&captured, &http.Request{URL: &url.URL{RawQuery: query.Encode()}})'''
b='''			var captured nativeBatchWriter
            srv.writeSyncObjectDescriptor(&captured,item.Bucket,item.Key,item.RetainedVersion,false,false)'''
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b))
if len(sys.argv)>3:
    Path(sys.argv[3]).write_text('package main\nimport("encoding/hex";"errors";"net/http";"slices")\n'+old.replace('handleSyncDescribeObject(', 'ma3126OwnerDescribe(',1))
