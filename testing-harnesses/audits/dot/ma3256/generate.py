from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
start=s.index("func (s *Store) ListMultipartUploads(")
end=s.index("var ma3235Fast atomic.Bool",start)
body=s[start:end]
k="\ts.mu.Lock()"
assert body.count(k)==1
body=body.replace(k,'''    var pre []*multipartUpload
    if ma3256Outside.Load() && keyMarker=="" && delimiter=="" && prefix=="" && maxUploads>0 && maxUploads<=1000{
        n:=0
        s.mu.Lock()
        if s.buckets[bucket]!=nil && len(s.uploads)>=10000 && len(s.uploads)<=((64<<10)+256){
            seen,hit:=0,0
            for _,u:=range s.uploads{
                seen++
                if u.bucket==bucket && u.key!=""{hit++}
                if seen==128{break}
            }
            if hit>=112{n=min((64<<10)+512,len(s.uploads)+256)}
        }
        s.mu.Unlock()
        if n>0{
            if ma3256After!=nil{ma3256After()}
            pre=make([]*multipartUpload,0,n)
        }
    }
    // Revalidate existence and acquire the real snapshot here; no
    // reference to an upload from the earlier census is retained.
    s.mu.Lock()''',1)
assert body.count("\tvar out []*multipartUpload")==1
body=body.replace("\tvar out []*multipartUpload","\tout := pre",1)
b.write_text(s[:start]+"var ma3256Outside atomic.Bool\nvar ma3256After func() // native proof hook\n\n"+body+s[end:])
