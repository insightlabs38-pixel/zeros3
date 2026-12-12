from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func unmarshalAuthRecord(');b=s.index('// ---- store-level state',a)
r=s[a:b]
q='var psum int64'
assert r.count(q)==1
r=r.replace(q,'''if ma2088Mode.Load()&1 != 0 && np >= 64 && np <= 2048{
  // Reserve only an already structurally bounded count, with bounded
  // speculation before the remainder of the record is parsed.
  r.Pieces=make([]authPiece,0,int(np))
 }
 '''+q)
q='var p authPiece\n\t\tcopy(p.SHA[:], body[pos:])'
assert r.count(q)==1
r=r.replace(q,'''if len(body)-pos<32{return nil,errAuthCorrupt}
  '''+q)
s=s[:a]+'var ma2088Mode atomic.Int64\n\n'+r+s[b:]
a=s.index('func authProgIdentity(');b=s.index('// decodeFrame',a)
r=s[a:b];q='for _, p := range rec.Pieces {'
assert r.count(q)==1
r=r.replace(q,'''if ma2088Mode.Load()&2!=0 && len(rec.Pieces)>=256{
  var scratch [1024]byte
  buf:=scratch[:0]
  for _,p:=range rec.Pieces{
   if cap(buf)-len(buf)<len(p.SHA)+binary.MaxVarintLen64{
    h.Write(buf)
    buf=buf[:0]
   }
   buf=append(buf,p.SHA[:]...)
   buf=binary.AppendUvarint(buf,uint64(p.Len))
  }
  h.Write(buf)
  h.Sum(k[:0])
  return k
 }
 '''+q)
p.write_text(s[:a]+r+s[b:])
