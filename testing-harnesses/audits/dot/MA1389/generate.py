from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1387/src/zeros3.go').read_text()
d=(q/'ma1384/src/ma1384_list_encoding_test.go').read_text()
a=d.index('var ma1384ByteClass')
b=d.index('var ma1384Shapes',a)
methods=d[a:b].replace('ma1384','ma1389')
i=s.index('func xmlAppendListKey(')
j=s.index('// =============================================================================',i)
old=s[i:j]
a='b = sigv4AppendEncoded(b, key)'
assert old.count(a)==1
new=old.replace(a,'''switch ma1389XMLKeyMode.Load(){
 case 1: b=ma1389Table(b,key)
 case 2: b=ma1389Runs(b,key)
 default:b=sigv4AppendEncoded(b,key)
 }''')
s=s[:i]+'var ma1389XMLKeyMode atomic.Int32\n\n'+methods+new+s[j:]
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1387/src/ma1387_xml_signed_test.go').read_text().replace('MA1387','MA1389').replace('TestMA1389SignedSizing','TestMA1389SignedEncoding')
t=t.replace('defer ma1382XMLSizing.Store(0)','ma1382XMLSizing.Store(3)\n defer ma1382XMLSizing.Store(0)\n defer ma1389XMLKeyMode.Store(0)')
t=t.replace('for slot := range 2 {','for slot := range 3 {').replace('mode := 3 * ((pair + slot) % 2)','mode := (pair + slot) % 3').replace('ma1382XMLSizing.Store(int32(mode))','ma1389XMLKeyMode.Store(int32(mode))')
assert 'mode := (pair + slot) % 3' in t
(p/'src/ma1389_xml_signed_test.go').write_text(t)
