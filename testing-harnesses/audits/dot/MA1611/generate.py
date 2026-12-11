from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go';s=p.read_text()
a=s.index('func (s *Store) ListMultipartUploads(')
b=s.index('// multipartETag implements',a)
t=s[a:b]
x='''	var out []*multipartUpload
	for _, up := range s.uploads {
		if up.bucket == bucket && strings.HasPrefix(up.key, prefix) {
			out = append(out, up)
		}
	}'''
assert t.count(x)==1
t=t.replace(x,'''	var out []*multipartUpload
	if ma1609Mode&1!=0 {
		if maxUploads<=0{s.mu.Unlock();return listMultipartUploadsPage{},nil}
		if keyMarker==""{uploadIDMarker=""}
	}
	for _, up := range s.uploads {
		if up.bucket == bucket && strings.HasPrefix(up.key, prefix) &&
		   (ma1609Mode&1==0||afterMultipartMarker(up.key,up.uploadID,keyMarker,uploadIDMarker)) {
			out = append(out, up)
		}
	}''')
x='''	sort.Slice(out, func(i, j int) bool {
		if out[i].key != out[j].key {
			return out[i].key < out[j].key
		}
		return out[i].uploadID < out[j].uploadID
	})'''
assert t.count(x)==1
t=t.replace(x,'''	if ma1609Mode&2!=0 {
		slices.SortFunc(out,func(a,b *multipartUpload)int{
			if c:=cmp.Compare(a.key,b.key);c!=0{return c}
			return cmp.Compare(a.uploadID,b.uploadID)
		})
	} else {
		sort.Slice(out, func(i, j int) bool {
			if out[i].key != out[j].key {return out[i].key < out[j].key}
			return out[i].uploadID < out[j].uploadID
		})
	}''')
x='''		if !afterMultipartMarker(up.key, up.uploadID, keyMarker, uploadIDMarker) {'''
assert t.count(x)==1
t=t.replace(x,'''		if ma1609Mode&1==0 && !afterMultipartMarker(up.key, up.uploadID, keyMarker, uploadIDMarker) {''')
p.write_text(s[:a]+'var ma1609Mode int\n'+t+s[b:])
s=p.read_text()
a=s.index('func (s *Store) ListMultipartUploads(')
b=s.index('// multipartETag implements',a)
t=s[a:b]
x='''				cp := prefix + remainder[:idx+len(delimiter)]'''
assert t.count(x)==1
t=t.replace(x,'''				var cp string
				if ma1609Mode&4!=0 {
					cp=up.key[:len(prefix)+idx+len(delimiter)]
				} else {
					cp=prefix+remainder[:idx+len(delimiter)]
				}''')
x='''				page.commonPrefixes = append(page.commonPrefixes, cp)'''
assert t.count(x)==1
t=t.replace(x,'''				if ma1609Mode&4!=0 {
					// Keep just the returned prefix, not its object's full name.
					page.commonPrefixes=append(page.commonPrefixes,strings.Clone(cp))
				} else {
					page.commonPrefixes=append(page.commonPrefixes,cp)
				}''')
p.write_text(s[:a]+t+s[b:])
