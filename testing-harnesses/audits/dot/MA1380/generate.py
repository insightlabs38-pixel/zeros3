from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1375/src/zeros3.go').read_text()
a='func (srv *Server) handleListObjectsV2('
i=s.index(a)
s=s[:i]+'''var ma1380XMLSizing atomic.Int32 // 0 incumbent, 1 exact URL, 2 gated exact URL

func ma1380ShouldMeasureKeyLengths(page listObjectsV2Page)bool{
 n:=len(page.contents)+len(page.commonPrefixes)
 if n<256{return false}
 checked,escape:=0,0
 for i:=range 8{
  j:=i*n/8
  var k string
  if j<len(page.contents) {k=page.contents[j].key}else{k=page.commonPrefixes[j-len(page.contents)]}
  for _,offset:=range []int{0,len(k)/2}{
    for x:=offset;x<min(len(k),offset+48);x++{
      checked++
      if !isUnreservedByte(k[x]){escape++}
    }
  }
 }
 return checked>=80&&8*escape>=checked
}

func ma1380EncodedLength(s string)int{
 n:=len(s)
 for i:=range len(s){if !isUnreservedByte(s[i]){n+=2}}
 return n
}

'''+s[i:]
a='''	for _, obj := range page.contents {
		size += 176 + len(obj.key) + len(obj.key)/8 + len(obj.entry.etag)
	}
	for _, cp := range page.commonPrefixes {
		size += 48 + len(cp) + len(cp)/8
	}'''
assert s.count(a)==1
s=s.replace(a,'''mode:=ma1380XMLSizing.Load()
  if urlKeys&&(mode==1||(mode==2&&ma1380ShouldMeasureKeyLengths(page))){
    for _,obj:=range page.contents{
      size+=176+ma1380EncodedLength(obj.key)+len(obj.entry.etag)
    }
    for _,cp:=range page.commonPrefixes{size+=48+ma1380EncodedLength(cp)}
  }else{
'''+a+'\n}')
(p/'src/zeros3.go').write_text(s)
