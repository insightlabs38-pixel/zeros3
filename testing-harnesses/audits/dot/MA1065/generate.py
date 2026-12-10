from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func ncNumcoreFPEEncode(');b=s.index('\n}\n',a)+3
old1=s[a:b]
m=old1.index('\n\tfor i := 0; i < n; i++')
n=old1.index('\n\tif nacc > 0',m)
original=old1[m:n]
r=old1[:m]+'''
 // Sign and mantissa bits occupy exactly one byte for BF16 and three
 // for F32. Keep the existing accumulator for non-byte-aligned F16.
 switch rawN {
 case 8:
  for i:=range n {
   v:=uint32(binary.LittleEndian.Uint16(words[2*i:]))
   e:=(v>>7)&255
   syms[i]=uint8(e);cnt[e]++
   raw=append(raw,byte(v&127|v>>8&128))
  }
 case 24:
  for i:=range n {
   v:=binary.LittleEndian.Uint32(words[4*i:])
   e:=(v>>23)&255
   syms[i]=uint8(e);cnt[e]++
   raw=append(raw,byte(v),byte(v>>8),byte(v>>16&127|v>>24&128))
  }
 default:
 '''+original+'''
 }
'''+old1[n:]
s=s[:a]+r+s[b:]
a=s.index('func ncNumcoreFPEDecode(');b=s.index('\n}\n',a)+3
old2=s[a:b]
q=(p.parent/'ma1062/src/ma1062_variants_test.go').read_text()
m=q.index('\n\tif fast && rawN == 8')
n=q.index('\n\tlowMask :=',m)
r=q[m:n].replace('if fast && rawN','if rawN')
o='\n\tlowMask :='
assert old2.count(o)==1
s=s[:a]+old2.replace(o,r+o,1)+s[b:]
(p/'src'/'zeros3.go').write_text(s)
(p/'src'/'ma1065_ref_test.go').write_text('package main\nimport "encoding/binary"\n'+old1.replace('ncNumcoreFPEEncode(','ma1065OldEncode(',1)+'\n'+old2.replace('ncNumcoreFPEDecode(','ma1065OldDecode(',1))
r=(p.parent/'ma1062/receipt_test.go').read_text().replace('ma1062','ma1065').replace('MA1062','MA1065')
r=r[:r.index('var ma1065Sink')].replace('z,ok:=ncNumcoreFPEEncode(d,p)','z,ok:=ma1065OldEncode(d,p)').replace('for m:=range 4','for m:=range 1')
r=r.replace('ma1065FPEEncode(d,p,m)','ncNumcoreFPEEncode(d,p)').replace('for _,v:=range []bool{false,true}','for range 1').replace('ma1065FPEDecode(d,q,len(p)/d.Width(),v)','ncNumcoreFPEDecode(d,q,len(p)/d.Width())').replace(';"fmt"','')
(p/'src'/'ma1065_test.go').write_text(r)
(p/'src'/'ma1065_checkpoint_test.go').write_text((p.parent/'ma1055/src/ma1055_checkpoint_test.go').read_text().replace('ma1055Real','ma1065Real'))
