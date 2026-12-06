#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) ListPartsPage(')
j=s.index('// AbortMultipartUpload',a)
f=s[a:j]
needle='	nums := make([]int, 0, len(up.parts))'
assert f.count(needle)==1
f=f.replace(needle,'''	if len(up.parts)>=64{
		return bitmapPartPage101(up.parts,partNumberMarker,maxParts),nil
	}
'''+needle)
f+='''// A scratch bitmap fits the bounded S3 part-number domain. The map still
// owns the immutable part records and the store lock still owns the snapshot.
func bitmapPartPage101(parts map[int]*multipartPart, marker,k int) listPartsPage {
	var page listPartsPage
	if marker>=maxPartNumber{
		page.parts=make([]*multipartPart,0)
		return page
	}
	last:=0
	if len(parts)>=1024&&k<=48{
		lo:=max(marker+1,1)
		for n:=lo;n<=maxPartNumber&&n-lo<128;n++{
			if part:=parts[n];part!=nil{
				if len(page.parts)==k{
					page.truncated=true
					page.nextPartNumberMarker=last
					return page
				}
				if page.parts==nil{page.parts=make([]*multipartPart,0,k)}
				page.parts=append(page.parts,part)
				last=n
			}
			marker=n
		}
	}
	var flags [(maxPartNumber+64)/64]uint64
	count:=0
	for n:=range parts{
		if n>marker{
			flags[n>>6]|=uint64(1)<<uint(n&63)
			count++
		}
	}
	room:=k-len(page.parts)
	page.truncated=count>room
	room=min(room,count)
	if page.parts==nil{page.parts=make([]*multipartPart,0,room)}
	if room>0{
		for i:=max(marker+1,0)>>6;i<len(flags);i++{
			for word:=flags[i];word!=0;word&=word-1{
				n:=i*64+bits.TrailingZeros64(word)
				page.parts=append(page.parts,parts[n])
				last=n
				room--
				if room==0{break}
			}
			if room==0{break}
		}
	}
	if page.truncated{page.nextPartNumberMarker=last}
	return page
}

'''
sys.stdout.write(s[:a]+f+s[j:])
