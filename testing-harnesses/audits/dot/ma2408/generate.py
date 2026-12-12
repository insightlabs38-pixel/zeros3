from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('func (s *Store) ListMultipartUploads(');j=s.index('// multipartETag',i)
a=s[i:j]
def sub(x,y):
    global a
    assert a.count(x)==1,(x,a.count(x));a=a.replace(x,y)
sub('''	var out []*multipartUpload
	for _, up := range s.uploads {
		if up.bucket == bucket && strings.HasPrefix(up.key, prefix) {''','''    if ma2408Mode!=0 {
        if maxUploads<=0 {s.mu.Unlock();return listMultipartUploadsPage{},nil}
        if keyMarker=="" {uploadIDMarker=""}
    }
	var out []*multipartUpload
	for _, up := range s.uploads {
		if up.bucket == bucket && strings.HasPrefix(up.key, prefix) &&
            (ma2408Mode==0 || afterMultipartMarker(up.key,up.uploadID,keyMarker,uploadIDMarker)) {''')
sub('''	sort.Slice(out, func(i, j int) bool {
		if out[i].key != out[j].key {
			return out[i].key < out[j].key
		}
		return out[i].uploadID < out[j].uploadID
	})''','''    if ma2408Mode==2 {
        slices.SortFunc(out,func(a,b *multipartUpload)int{
           if c:=cmp.Compare(a.key,b.key);c!=0{return c}
           return cmp.Compare(a.uploadID,b.uploadID)
        })
    } else {
        sort.Slice(out, func(i, j int) bool {
            if out[i].key != out[j].key { return out[i].key < out[j].key }
            return out[i].uploadID < out[j].uploadID
        })
    }''')
sub('if !afterMultipartMarker(up.key, up.uploadID, keyMarker, uploadIDMarker) {','if ma2408Mode==0 && !afterMultipartMarker(up.key, up.uploadID, keyMarker, uploadIDMarker) {')
p.write_text(s[:i]+'var ma2408Mode int\n\n'+a+s[j:])
