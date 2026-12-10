from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func ncNumcoreFPEEncode(');b=s.index('\n}\n',a)+3
r=s[a:b].replace('ncNumcoreFPEEncode(d ncNumcoreDType, words []byte)','ma1062FPEEncode(d ncNumcoreDType, words []byte,mode int)',1)
r=r.replace('syms := make([]uint8, n)','var syms []uint8\n if mode&2==0 {syms=make([]uint8,n)}',1)
a1=r.index('\n\tfor i := 0; i < n; i++')
b1=r.index('\n\tif nacc > 0',a1)
q=r[a1:b1]
fast='''
 if mode&1!=0 {
  switch rawN {
   case 8:
    for i:=range n {
     v:=uint32(binary.LittleEndian.Uint16(words[2*i:]));e:=(v>>7)&255
     cnt[e]++;if syms!=nil {syms[i]=uint8(e)}
     raw=append(raw,byte(v&127|v>>8&128))
    }
   case 24:
    for i:=range n {
     v:=binary.LittleEndian.Uint32(words[4*i:]);e:=(v>>23)&255
     cnt[e]++;if syms!=nil {syms[i]=uint8(e)}
     raw=append(raw,byte(v),byte(v>>8),byte(v>>16&127|v>>24&128))
    }
   default:
    for i:=range n {
     v:=uint32(binary.LittleEndian.Uint16(words[2*i:]));e:=(v>>10)&31
     cnt[e]++;if syms!=nil {syms[i]=uint8(e)}
     rr:=v&1023|v>>5&1024
     acc|=uint64(rr)<<nacc
     raw=append(raw,byte(acc))
     acc>>=8;nacc+=3
     if nacc>=8 {raw=append(raw,byte(acc));acc>>=8;nacc-=8}
    }
  }
 } else {
'''+q.replace('syms[i] = uint8(e)','if syms!=nil{syms[i] = uint8(e)}',1)+'''
 }
'''
r=r[:a1]+fast+r[b1:]
o='''	for i := n - 1; i >= 0; i-- {
		s := int(syms[i])
		enc.put(i&1, uint32(tab.freq[s]), uint32(tab.start[s]))
	}'''
assert r.count(o)==1
r=r.replace(o,''' if syms!=nil {'''+o+''' } else {
  for i:=n-1;i>=0;i-- {
   e:=int((ncNumcoreLE(words,w,i)>>sh)&(1<<eb-1))
   enc.put(i&1,uint32(tab.freq[e]),uint32(tab.start[e]))
  }
 }''',1)
a=s.index('func ncNumcoreFPEDecode(');b=s.index('\n}\n',a)+3
d=s[a:b].replace('ncNumcoreFPEDecode(d ncNumcoreDType, payload []byte, n int)','ma1062FPEDecode(d ncNumcoreDType, payload []byte, n int,fast bool)',1)
o='''	lowMask := uint32(1)<<sh - 1
	var bp uint64'''
assert d.count(o)==1
d=d.replace(o,''' if fast && rawN==8 {
  for i,v:=range raw {
   e,err:=dec.get(i&1,tab);if err!=nil{return nil,err}
   binary.LittleEndian.PutUint16(out[i*2:],uint16(v&127)|uint16(e)<<7|uint16(v&128)<<8)
  }
  return out,nil
 }
 if fast && rawN==24 {
  for i:=range n {
   e,err:=dec.get(i&1,tab);if err!=nil{return nil,err}
   j:=3*i
   v:=uint32(raw[j])|uint32(raw[j+1])<<8|uint32(raw[j+2]&127)<<16|uint32(raw[j+2]&128)<<24
   binary.LittleEndian.PutUint32(out[4*i:],v|uint32(e)<<23)
  }
  return out,nil
 }
'''+o,1)
(p/'src'/'ma1062_variants_test.go').write_text('package main\nimport "encoding/binary"\n'+r+'\n'+d)
r=(p.parent/'ma1055/src/ma1055_checkpoint_test.go').read_text()
(p/'src'/'ma1062_checkpoint_test.go').write_text(r.replace('ma1055Real','ma1062Real'))
