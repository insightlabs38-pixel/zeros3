import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text();d=pathlib.Path(sys.argv[2]);a=s.index('func repPQdecodePage(');z=s.index('// Port source: zeros3-z3/parquetz3/page.go\n// runState',a)
v=s[a:z].replace('func repPQdecodePage(','func refPQdecodePage1891(').replace('case pg.Enc == repPQEncDeltaLenBA:', '''case pg.Enc == repPQEncDeltaBA && c.Phys == repPQTByteArr:
        pc.vals,lay.Delta,err=refDeltaBA1891(values,pc.present,lim)
        if err!=nil{return pc,lay,err}
    case pg.Enc == repPQEncDeltaLenBA:''')
assert v.count('refDeltaBA1891')==1
(d/'stock_oracle_test.go').write_text('package main\nimport("encoding/binary";"bytes")\n'+v+'''
// Decode two exact existing integer-length streams; cap expanded canonical
// bytes with the native page budget, preserving fallback for larger expansion.
func refDeltaBA1891(b []byte,count int,lim repPQLimits)(repPQrecs,[]byte,error){
 lim=lim.norm(); r:=repPQnewRecs(repPQcolSpec{Phys:repPQTByteArr})
 pref,k,e:=repPQdeltaLengths(b,count);if e!=nil{return r,nil,e}
 lens,m,e:=repPQdeltaLengths(b[k:],count);if e!=nil{return r,nil,e};pos:=k+m
 var prev []byte
 for i,n:=range lens{
   p:=pref[i]
   if p<0||n<0||p>len(prev)||n>len(b)-pos||int64(p)+int64(n)>int64(lim.MaxValue)||int64(len(r.buf))+int64(p)+int64(n)+4>lim.MaxPage{return r,nil,repPQlimitErr("delta byte array canonical value")}
   at:=len(r.buf);r.buf=binary.LittleEndian.AppendUint32(r.buf,uint32(p+n));r.buf=append(r.buf,prev[:p]...);r.buf=append(r.buf,b[pos:pos+n]...);r.ends=append(r.ends,len(r.buf));r.n++;pos+=n;prev=r.buf[at+4:]
 }
 if pos!=len(b){return r,nil,repPQcorrupt("delta byte array trailing bytes")}
 return r,bytes.Clone(b[:k+m]),nil
}
func refEncodeDeltaBA1891(r *repPQrecs,header []byte)([]byte,bool){
 pref,k,e:=repPQdeltaLengths(header,r.n);if e!=nil{return nil,false}
 lens,m,e:=repPQdeltaLengths(header[k:],r.n);if e!=nil||k+m!=len(header){return nil,false}
 out:=bytes.Clone(header);var prev []byte
 for i,n:=range lens{v:=r.at(i);p:=pref[i]
  if len(v)<4||p<0||n<0||p>len(prev)||int64(p)+int64(n)!=int64(len(v))-4||int64(binary.LittleEndian.Uint32(v))!=int64(len(v))-4||!bytes.Equal(prev[:p],v[4:4+p]){return nil,false}
  out=append(out,v[4+p:]...);prev=v[4:]
 }
 return out,true
}
''')
