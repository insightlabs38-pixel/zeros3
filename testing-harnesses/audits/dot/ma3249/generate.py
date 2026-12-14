from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
start=s.index("func (s *Store) ListMultipartUploads(")
end=s.index("var ma3235Fast atomic.Bool",start)
body=s[start:end]
old="""	var out []*multipartUpload
	for _, up := range s.uploads {
		if up.bucket == bucket && strings.HasPrefix(up.key, prefix) &&
			afterMultipartMarker(up.key, up.uploadID, keyMarker, uploadIDMarker) {
			out = append(out, up)
		}
	}"""
assert body.count(old)==1
# Single branch per request, not per row in the default path.
new="""    var out []*multipartUpload
    if ma3249Reserve.Load() && keyMarker=="" && delimiter=="" && prefix=="" && len(s.uploads)>=10000 && maxUploads<=1000 {
        examined:=0
        for _,up:=range s.uploads{
            examined++
            if up.bucket!=bucket||up.key==""{continue}
            out=append(out,up)
            // Reserve at most once, after actual dense membership is seen.
            // A late or sparse match and very large global maps do not
            // cause unbounded byte reservation.
            if len(out)==4096 && examined<=5120{
                out=slices.Grow(out,min(65536,len(s.uploads))-len(out))
            }
        }
    }else{
"""+old.replace("\tvar out []*multipartUpload\n","")+"\n    }"
b.write_text(s[:start]+"var ma3249Reserve atomic.Bool\n\n"+body.replace(old,new)+s[end:])
