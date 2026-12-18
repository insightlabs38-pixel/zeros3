from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('func (s *Store) ListPartsPage(')
j=s.index('// AbortMultipartUpload',i)
f=s[i:j]
key='\tnums := make([]int, 0, len(up.parts))'
assert f.count(key)==1
f=f.replace(key,'''	if len(up.parts) >= 256 {
		if page, ok := auditListPartsBitmap(up.parts, partNumberMarker, maxParts); ok {
			return page, nil
		}
	}
'''+key)
s=s[:i]+f+'''
// auditListPartsBitmap is an experimental per-request scratch representation.
// Retain the generic path for any legacy nonstandard part number.
func auditListPartsBitmap(parts map[int]*multipartPart, marker,maxParts int)(listPartsPage,bool){
	var present [maxPartNumber/64+1]uint64
	count:=0
	for n:=range parts{
		if n<=marker { continue }
		if n<1||n>maxPartNumber {return listPartsPage{},false}
		present[n/64] |= uint64(1)<<uint(n%64)
		count++
	}
	limit:=min(maxParts,count)
	page:=listPartsPage{parts:make([]*multipartPart,0,limit),truncated:count>maxParts}
	minWord:=max(0,marker/64)
	for word:=minWord;word<len(present)&&len(page.parts)<limit;word++ {
		m:=present[word]
		for m!=0&&len(page.parts)<limit {
			n:=word*64+bits.TrailingZeros64(m)
			page.parts=append(page.parts,parts[n])
			if page.truncated { page.nextPartNumberMarker=n }
			m &= m-1
		}
	}
	return page,true
}

'''+s[j:]
p.write_text(s)
