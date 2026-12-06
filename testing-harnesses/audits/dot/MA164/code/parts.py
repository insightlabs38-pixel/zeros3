#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) ListPartsPage(')
j=s.index('// AbortMultipartUpload',a)
f=s[a:j]
needle='	nums := make([]int, 0, len(up.parts))'
assert f.count(needle)==1
f=f.replace(needle, """	if len(up.parts)>=64{
		return bitmapPartPage101(up.parts,partNumberMarker,maxParts),nil
	}
	return orderedPartPage164(up.parts,partNumberMarker,maxParts),nil
}

func orderedPartPage164(parts map[int]*multipartPart, partNumberMarker,maxParts int) listPartsPage {
	nums := make([]int, 0, len(parts))""")
i=f.index('func orderedPartPage164')
head,body=f[:i],f[i:]
body=body.replace('range up.parts','range parts').replace('up.parts[n]','parts[n]').replace('return page, nil','return page')
f=head+body
f+='''// A scratch bitmap fits the bounded S3 part-number domain. The map still
// owns the immutable part records and the store lock still owns the snapshot.
func bitmapPartPage101(parts map[int]*multipartPart, marker,k int) listPartsPage {
	var page listPartsPage
	initialMarker:=marker
	last:=0
	if marker>=0&&marker<maxPartNumber&&len(parts)>=1024&&k<=48{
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
			// Preserve the existing slow path for older or directly loaded
			// states whose part numbers lie outside the public API domain.
			if n<1||n>maxPartNumber{return orderedPartPage164(parts,initialMarker,k)}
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
out=s[:a]+f+s[j:]
out=out.replace('''// capped at maxParts entries. It re-sorts up.parts (a plain map) on every
// call rather than maintaining a separate index -- parts-per-upload is
// bounded by maxPartNumber (10000) and this mirrors the ordering approach
// ListParts and ListMultipartUploads already use, so a page is always''','''// capped at maxParts entries. Larger supported maps use transient selection
// bits and small dense pages may use a bounded direct probe. The authoritative
// map and lock are unchanged, so a page is always''',1)
sys.stdout.write(out)
