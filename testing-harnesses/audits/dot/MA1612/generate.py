from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go';s=p.read_text()
a=s.index('func (s *Store) ListPartsPage(')
b=s.index('// AbortMultipartUpload',a)
t=s[a:b]
x='''	nums := make([]int, 0, len(up.parts))'''
assert t.count(x)==1
t=t.replace(x,'''	if len(up.parts)>=128 {
		if len(up.parts)>=2048 {
			if page,ok:=probePartPage(up.parts,partNumberMarker,maxParts);ok{return page,nil}
		}
		if page,ok:=bitmapPartPage(up.parts,partNumberMarker,maxParts);ok{return page,nil}
	}
	nums := make([]int, 0, len(up.parts))''')
helper='''// Probe nearby numbers in dense uploads. Only a further live part
// proves truncation; an incomplete probe falls back to exact ordering.
func probePartPage(parts map[int]*multipartPart,marker,limit int)(listPartsPage,bool) {
	if marker<0 || marker>=maxPartNumber || limit<=0 || limit>1000 || len(parts)<=limit {
		return listPartsPage{},false
	}
	var page [1000]*multipartPart
	count,last:=0,0
	end:=marker+min(maxPartNumber-marker,2*limit+64)
	for n:=marker+1;n<=end;n++ {
		if p,ok:=parts[n];ok {
			if count==limit {
				return listPartsPage{parts:append([]*multipartPart(nil),page[:count]...),truncated:true,nextPartNumberMarker:last},true
			}
			page[count],last=p,n
			count++
		}
	}
	return listPartsPage{},false
}

// The supported numeric domain fits in a small temporary bitmap.
// Preserve the sort fallback for entries outside that domain.
func bitmapPartPage(parts map[int]*multipartPart,marker,limit int)(listPartsPage,bool) {
	var words [(maxPartNumber+64)/64]uint64
	match:=0
	for n:=range parts {
		if n<=marker{continue}
		if n<1||n>maxPartNumber{return listPartsPage{},false}
		words[n>>6]|=uint64(1)<<uint(n&63)
		match++
	}
	page:=listPartsPage{parts:make([]*multipartPart,0,min(match,limit)),truncated:match>limit}
	last:=0
	for i,w:=range words {
		for w!=0 && len(page.parts)<limit {
			last=i*64+bits.TrailingZeros64(w)
			page.parts=append(page.parts,parts[last])
			w&=w-1
		}
		if len(page.parts)==limit {break}
	}
	if page.truncated {page.nextPartNumberMarker=last}
	return page,true
}

'''
s=s[:a]+t+helper+s[b:]
a=s.index('func (s *Store) ListMultipartUploads(')
b=s.index('// multipartETag implements',a)
t=s[a:b]
x='''	var out []*multipartUpload'''
assert t.count(x)==1
t=t.replace(x,'''	var page listMultipartUploadsPage
	if maxUploads <= 0 {
		s.mu.Unlock()
		return page,nil
	}
	if keyMarker=="" {uploadIDMarker=""}
	var out []*multipartUpload''')
x='''if up.bucket == bucket && strings.HasPrefix(up.key, prefix) {'''
assert t.count(x)==1
t=t.replace(x,'''if up.bucket == bucket && strings.HasPrefix(up.key, prefix) &&
			afterMultipartMarker(up.key,up.uploadID,keyMarker,uploadIDMarker) {''')
a2=t.index('\tsort.Slice(out,')
b2=t.index('\tvar lastGroupPrefix',a2)
t=t[:a2]+'''	slices.SortFunc(out,func(a,b *multipartUpload)int{
		if c:=cmp.Compare(a.key,b.key);c!=0{return c}
		return cmp.Compare(a.uploadID,b.uploadID)
	})

'''+t[b2:]
x='''		if !afterMultipartMarker(up.key, up.uploadID, keyMarker, uploadIDMarker) {
			continue
		}
'''
assert t.count(x)==1
t=t.replace(x,'')
x='''				cp := prefix + remainder[:idx+len(delimiter)]'''
assert t.count(x)==1
t=t.replace(x,'''				cp := up.key[:len(prefix)+idx+len(delimiter)]''')
t=t.replace('page.commonPrefixes = append(page.commonPrefixes, cp)','page.commonPrefixes = append(page.commonPrefixes, strings.Clone(cp))')
p.write_text(s[:a]+t+s[b:])
