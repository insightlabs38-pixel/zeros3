from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('func (s *Store) ListMultipartUploads(');j=s.index('// multipartETag',i)
v=s[i:j];b=v.index('	var page listMultipartUploadsPage');e=v.index('	var lastGroupPrefix',b)
prefix=v[:v.index('	var out []*multipartUpload')]
rest=v[e:]
old='''		if !afterMultipartMarker(up.key, up.uploadID, keyMarker, uploadIDMarker) {
			continue
		}
'''
assert rest.count(old)==1
rest=rest.replace(old,'')
p.write_text(s[:i]+prefix+'''    var page listMultipartUploadsPage
    if maxUploads<=0 {
        s.mu.Unlock()
        return page,nil
    }
    if keyMarker==""{uploadIDMarker=""}

    // This is the same Store.mu snapshot of immutable upload identities.
    // Filter the existing compound cursor before retaining/sorting candidates.
    var out []*multipartUpload
    for _,up:=range s.uploads {
        if up.bucket==bucket && strings.HasPrefix(up.key,prefix) &&
            afterMultipartMarker(up.key,up.uploadID,keyMarker,uploadIDMarker){
            out=append(out,up)
        }
    }
    s.mu.Unlock()
    slices.SortFunc(out,func(a,b *multipartUpload)int{
         if c:=cmp.Compare(a.key,b.key);c!=0{return c}
         return cmp.Compare(a.uploadID,b.uploadID)
    })

'''+rest+s[j:])
