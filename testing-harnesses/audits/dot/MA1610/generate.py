from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go';s=p.read_text()
a=s.index('func (s *Store) ListPartsPage(')
b=s.index('// AbortMultipartUpload',a)
f=s[a:b]
x='''	nums := make([]int, 0, len(up.parts))'''
assert f.count(x)==1
f=f.replace(x,'''	if ma1608Mode==1 {
		if page,ok:=ma1608Bits(up.parts,partNumberMarker,maxParts);ok{return page,nil}
	}
	if ma1608Mode==2 {
		return ma1608Dense(up.parts,partNumberMarker,maxParts),nil
	}
	nums := make([]int, 0, len(up.parts))''')
helper='''
var ma1608Mode int

func ma1608Bits(parts map[int]*multipartPart,marker,limit int)(listPartsPage,bool){
	var words [(maxPartNumber+64)/64]uint64
	match:=0
	for n:=range parts {
		if n<=marker{continue}
		if n<1||n>maxPartNumber{return listPartsPage{},false}
		words[n>>6]|=uint64(1)<<uint(n&63)
		match++
	}
	page:=listPartsPage{parts:make([]*multipartPart,0,min(match,limit)),truncated:match>limit}
	for i,w:=range words{
		for w!=0 && len(page.parts)<limit{
			b:=bits.TrailingZeros64(w)
			n:=i*64+b
			page.parts=append(page.parts,parts[n])
			w&=w-1
		}
		if len(page.parts)==limit{break}
	}
	if page.truncated{page.nextPartNumberMarker=page.parts[len(page.parts)-1].partNumber}
	return page,true
}

// A domain scan for comparison on only legal part numbers.
func ma1608Dense(parts map[int]*multipartPart,marker,limit int)listPartsPage{
	page:=listPartsPage{parts:make([]*multipartPart,0,min(len(parts),limit))}
	for n:=max(marker+1,1);n<=maxPartNumber;n++ {
		p:=parts[n]
		if p==nil{continue}
		if len(page.parts)==limit{
			page.truncated=true
			page.nextPartNumberMarker=page.parts[len(page.parts)-1].partNumber
			break
		}
		page.parts=append(page.parts,p)
	}
	return page
}

'''
p.write_text(s[:a]+f+helper+s[b:])
s=p.read_text()
x='''	if ma1608Mode==2 {
		return ma1608Dense(up.parts,partNumberMarker,maxParts),nil
	}'''
assert s.count(x)==1
s=s.replace(x,'''	if ma1608Mode==2 && len(up.parts)>=128 {
		if page,ok:=ma1610Probe(up.parts,partNumberMarker,maxParts);ok{return page,nil}
		if page,ok:=ma1608Bits(up.parts,partNumberMarker,maxParts);ok{return page,nil}
	}''')
s+='''

// Accept the fast prefix only when an additional in-domain part proves
// truncation. Otherwise the full fallback still determines the page.
var ma1610ProbeHits atomic.Int64
func ma1610Probe(parts map[int]*multipartPart,marker,limit int)(listPartsPage,bool){
	if marker<0||marker>=maxPartNumber||limit<=0||limit>1000||len(parts)<=limit {
		return listPartsPage{},false
	}
	var keep [1000]*multipartPart
	count,last:=0,0
	end:=marker+min(maxPartNumber-marker,2*limit+64)
	for n:=marker+1;n<=end;n++ {
		if p,ok:=parts[n];ok{
			if count==limit{
				ma1610ProbeHits.Add(1)
				return listPartsPage{parts:append([]*multipartPart(nil),keep[:count]...),truncated:true,nextPartNumberMarker:last},true
			}
			keep[count],last=p,n
			count++
		}
	}
	return listPartsPage{},false
}
'''
p.write_text(s)
