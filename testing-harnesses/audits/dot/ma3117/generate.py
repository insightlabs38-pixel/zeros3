from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (srv *Server) handleSyncDescribeObject(')
j=s.index('// rootRef identifies one authoritative GC root',i)
old=s[i:j]
assert old.count('r.URL.Query()')==5
a='''	bucket := r.URL.Query().Get("bucket")
	key := r.URL.Query().Get("key")
	version := r.URL.Query().Get("retained-version")'''
b='''    q:=r.URL.Query()
    srv.writeSyncObjectDescriptor(w,q.Get("bucket"),q.Get("key"),q.Get("retained-version"),q.Get("closure")=="1",q.Get("closure-bases")=="1")
}

func (srv *Server) writeSyncObjectDescriptor(w http.ResponseWriter,bucket,key,version string,wantComponents,wantBases bool){'''
assert old.count(a)==1
new=old.replace(a,b,1).replace('\twantComponents := r.URL.Query().Get("closure") == "1"\n','').replace('r.URL.Query().Get("closure-bases") == "1"','wantBases')
assert new.count('r.URL.Query()')==1
stock=old.replace('handleSyncDescribeObject(', 'ma3117OldDescribe(',1)
s=s[:i]+'var ma3117Dispatch atomic.Uint32\n'+stock+new+s[j:]
a='''			query := url.Values{"bucket": {item.Bucket}, "key": {item.Key}, "retained-version": {item.RetainedVersion}}
			var captured nativeBatchWriter
			srv.handleSyncDescribeObject(&captured, &http.Request{URL: &url.URL{RawQuery: query.Encode()}})'''
b='''			var captured nativeBatchWriter
            if ma3117Dispatch.Load()==1 {
                srv.writeSyncObjectDescriptor(&captured,item.Bucket,item.Key,item.RetainedVersion,false,false)
            }else{
                query:=url.Values{"bucket":{item.Bucket},"key":{item.Key},"retained-version":{item.RetainedVersion}}
                srv.ma3117OldDescribe(&captured,&http.Request{URL:&url.URL{RawQuery:query.Encode()}})
            }'''
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b))
