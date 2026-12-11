from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1386/src/zeros3.go').read_text()
source=(q/'ma1382/src/zeros3.go').read_text()
a=source.index('func ma1382ShouldMeasureKeyLengths(')
b=source.index('func (srv *Server) handleListObjectsV2(',a)
helpers=source[a:b].replace('ma1382','ma1392')
d=(q/'ma1384/src/ma1384_list_encoding_test.go').read_text()
i,j=d.index('var ma1384ByteClass'),d.index('func ma1384Runs(')
helpers+=d[i:j].replace('ma1384','ma1392')
tag='func (srv *Server) handleListObjectsV2('
i=s.index(tag)
invoke='''var ma1392SizeMode atomic.Int32

func ma1392FusedSize(page listObjectsV2Page, base int)(int,bool){
 n:=len(page.contents)+len(page.commonPrefixes)
 est,total,tail:=base,0,0
 var longest string
 tally:=func(k string){
    m:=len(k)
    total+=m
    if m>=128{tail+=m}
    if m>len(longest){longest=k}
 }
 for _,o:=range page.contents{
    k:=o.key;tally(k)
    est+=176+len(k)+len(k)/8+len(o.entry.etag)
 }
 for _,k:=range page.commonPrefixes{
    tally(k);est+=48+len(k)+len(k)/8
 }
 m:=len(longest)
 dense:=m>=64&&ma1392ShouldMeasureKeyLengths(page)
 if dense || (m>=128&&n*m>=3*total&&4*tail>=total&&ma1392EncodedLength(longest)>=m+m/2){
   return ma1392ExactSize(page,base),dense
 }
 return est,false
}
func ma1392ExactSize(page listObjectsV2Page, base int)int{
 for _,o:=range page.contents{base+=176+ma1392EncodedLength(o.key)+len(o.entry.etag)}
 for _,k:=range page.commonPrefixes{base+=48+ma1392EncodedLength(k)}
 return base
}

func ma1392XMLKey(b []byte, name,key string)[]byte{
 b=append(b,'<')
 b=append(b,name...)
 b=append(b,'>')
 b=ma1392Table(b,key)
 b=append(b,"</"...)
 b=append(b,name...)
 return append(b,'>')
}

'''
s=s[:i]+invoke+helpers+s[i:]
a=s.index('\tfor _, obj := range page.contents {',s.index(tag))
b=s.index('\n\tvar b []byte',a)
old=s[a:b]
s=s[:a]+'''    var useTable bool
    mode:=ma1392SizeMode.Load()
    if urlKeys&&mode==2&&len(page.contents)+len(page.commonPrefixes)>=256{
      size,useTable=ma1392FusedSize(page,size)
    }else if urlKeys&&mode==1&&(ma1392ShouldMeasureKeyLengths(page)||ma1392ShouldMeasureLongTail(page)){
      size=ma1392ExactSize(page,size)
    }else{
'''+old+'''\n }'''+s[b:]
for a,b in (
    ('b = xmlAppendListKey(append(b, "<Contents>"...), "Key", obj.key, urlKeys)',
     'b=append(b,"<Contents>"...);if useTable{b=ma1392XMLKey(b,"Key",obj.key)}else{b=xmlAppendListKey(b,"Key",obj.key,urlKeys)}'),
    ('b = append(xmlAppendListKey(append(b, "<CommonPrefixes>"...), "Prefix", cp, urlKeys), "</CommonPrefixes>"...)',
     'b=append(b,"<CommonPrefixes>"...);if useTable{b=ma1392XMLKey(b,"Prefix",cp)}else{b=xmlAppendListKey(b,"Prefix",cp,urlKeys)};b=append(b,"</CommonPrefixes>"...)'),
):
 assert s.count(a)==1
 s=s.replace(a,b)
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1387/src/ma1387_xml_signed_test.go').read_text().replace('MA1387','MA1392').replace('ma1382XMLSizing','ma1392SizeMode')
t=t.replace('for slot := range 2 {','for slot := range 3 {').replace('mode := 3 * ((pair + slot) % 2)','mode := (pair + slot) % 3')
assert 'mode := (pair + slot) % 3' in t
(p/'src/ma1392_xml_signed_test.go').write_text(t)
