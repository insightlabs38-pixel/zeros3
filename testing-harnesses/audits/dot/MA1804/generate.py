from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('// verifyPackFile streams')
s=s[:a]+'''type ma1804Dead struct{ row uint64; logical uint32 }
type ma1804Index struct{ sums [][32]byte; dead []ma1804Dead }

// Read and fully validate the pack index exactly as the ordinary loader.
// Keep only digests for its duplicate test and the logical length of records
// potentially entering the late-pin phase. No pin state is changed here.
func ma1804CondemnRows(path string,live *liveSet)(ma1804Index,error){
 var x ma1804Index
 f,e:=openPackScan(path)
 if e!=nil{return x,e}
 defer f.Close()
 st,e:=f.Stat()
 if e!=nil{return x,e}
 var seen packDigestSet
 hash,e:=scanPackLayout(f,st.Size(),nil,func(n uint64){
  x.sums=make([][32]byte,0,n)
  seen.reset(n)
 },func(i uint64,ent *packEntry)error{
  x.sums=append(x.sums,ent.sha)
  seen.add(&ent.sha)
  if !live.has(ent.sha){x.dead=append(x.dead,ma1804Dead{i,ent.logical})}
  return nil
 })
 if e==nil{e=seen.check(len(x.sums),func(i int)*[32]byte{return &x.sums[i]})}
 if e!=nil{return ma1804Index{},e}
 if filepath.Base(path)!=hex.EncodeToString(hash[:])+packFileSuffix{
  return ma1804Index{},errors.New("pack: file name does not match footer id")
 }
 return x,nil
}

'''+s[a:]
p.write_text(s)
