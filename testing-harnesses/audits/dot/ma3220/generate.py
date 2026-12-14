from pathlib import Path
import sys
a,proto,b=map(Path,sys.argv[1:])
s=a.read_text()
p=proto.read_text()
p=p[p.index("type ma3216Edit struct"):p.index("type ma3216Fixture struct")]
start=p.index("func (v *ma3216View) change(")
part=p.index("v.version++",start)
p=p[:start]+'''// Held: Store.mu, after durable publication and before releasing the lock.
func (v *ma3216View) ma3220NoteLocked(row *multipartUpload,live bool){
    if row==nil||row.bucket!="b"{return}
    '''+p[part:]
p=p.replace("v.source.ListMultipartUploads(", "v.source.ma3220StockUploads(")
lookup="v.source.mu.Lock()\n\trows, count"
assert p.count(lookup)==1
p=p.replace(lookup,"v.source.mu.Lock()\n    if _,ok:=v.source.buckets[\"b\"];!ok{v.source.mu.Unlock();return p,errNoSuchBucket}\n\trows, count")

field="uploads map[string]*multipartUpload"
assert s.count(field)==1
s=s.replace(field,field+"\n\tauditMA3220 *ma3216View")
i=s.index("func (s *Store) ListMultipartUploads(")
s=s[:i]+p+'''
var ma3220Enabled atomic.Bool

func (s *Store) ListMultipartUploads(bucket,prefix,delimiter,keyMarker,uploadIDMarker string,maxUploads int)(listMultipartUploadsPage,error){
    if s.auditMA3220!=nil&&ma3220Enabled.Load()&&bucket=="b"&&prefix==""&&delimiter=="" {
        return s.auditMA3220.page(keyMarker,uploadIDMarker,maxUploads)
    }
    return s.ma3220StockUploads(bucket,prefix,delimiter,keyMarker,uploadIDMarker,maxUploads)
}
'''+s[i:].replace("func (s *Store) ListMultipartUploads(","func (s *Store) ma3220StockUploads(",1)
for name,target,live in [
    ("createMultipartUpload","\treturn uploadID, nil","true"),
    ("abortMultipartUpload","\tdelete(s.uploads, uploadID)","false"),
    ("commitMultipartRoot","\tdelete(s.uploads, uploadID)","false"),
]:
    a0=s.index("func (s *Store) "+name+"(")
    a1=s.index("\n}\n",a0)+3
    g=s[a0:a1]
    assert g.count(target)==1,(name,target)
    g=g.replace(target,f"\tif s.auditMA3220!=nil{{s.auditMA3220.ma3220NoteLocked(s.uploads[uploadID],{live})}}\n"+target)
    s=s[:a0]+g+s[a1:]
b.write_text(s)
