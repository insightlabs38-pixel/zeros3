from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1380/src/zeros3.go').read_text().replace('ma1380','ma1382')
i=s.index('func ma1382EncodedLength(')
s=s[:i]+'''func ma1382ShouldMeasureLongTail(page listObjectsV2Page)bool{
 n:=len(page.contents)+len(page.commonPrefixes)
 if n<256{return false}
 var longest string
 total,tail:=0,0
 add:=func(k string){
   m:=len(k)
   total+=m
   if m>=128{tail+=m}
   if m>len(longest){longest=k}
 }
 for _,it:=range page.contents{add(it.key)}
 for _,cp:=range page.commonPrefixes{add(cp)}
 m:=len(longest)
 return m>=128 && n*m>=3*total && 4*tail>=total && ma1382EncodedLength(longest)>=m+m/2
}

'''+s[i:]
key='if urlKeys && (mode == 1 || (mode == 2 && ma1382ShouldMeasureKeyLengths(page))) {'
if key not in s:
 key='if urlKeys&&(mode==1||(mode==2&&ma1382ShouldMeasureKeyLengths(page))){'
assert s.count(key)==1
s=s.replace(key,'''if urlKeys && (mode==1 ||
  (mode>=2 && ma1382ShouldMeasureKeyLengths(page)) ||
  (mode==3 && ma1382ShouldMeasureLongTail(page))) {''')
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1380/src/ma1380_xml_sizing_linux_test.go').read_text().replace('ma1380','ma1382').replace('MA1380','MA1382')
t=t.replace('"isolated-tail", "unicode-xml"', '"isolated-tail", "skewed-holdout", "safe-skewed", "one-heavy", "unicode-xml"')
key='case "isolated-tail":'
assert t.count(key)==1
t=t.replace(key,'''case "skewed-holdout":
                 if i%23==11{k+=strings.Repeat(" ø?+中文 ",67)}
                case "safe-skewed":
                 if i%17==16{k+=strings.Repeat("AZ1_abc-~",55)}
                case "one-heavy":
                 if i==713{k+=strings.Repeat(" ?...中文 ",78)}
                case "isolated-tail":''')
t=t.replace('for slot := range 3 {','for slot := range 4 {').replace('(pair + slot) % 3','(pair + slot) % 4')
t=t.replace('gate=%t", shape, ma1382ShouldMeasureKeyLengths(p))','gate=%t tail=%t", shape, ma1382ShouldMeasureKeyLengths(p),ma1382ShouldMeasureLongTail(p))')
(p/'src/ma1382_xml_sizing_linux_test.go').write_text(t)
