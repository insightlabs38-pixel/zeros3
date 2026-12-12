"""Test-only durable writer streaming for similarity stage tombstones."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a=s.index("func writeAuthSimilarityTombstones(")
b=s.index("func readAuthSimilarityTombstones(",a)
v=s[a:b]
anchor="data := make([]byte, 4*len(report.retired))"
assert v.count(anchor)==1
v=v.replace(anchor,"""if ma1902Mode!=0{
  capBytes:=16<<10
  if ma1902Mode==2{capBytes=64<<10}
  return ma1902StreamTombstones(dir,report,capBytes)
 }
 """+anchor)
helper='''
var ma1902Mode int

// Keep the same create-temp, write, sync, close, rename sequence; stage
// publication still performs its existing directory synchronization.
func ma1902StreamTombstones(dir string, report *authSimilarityStageReport, budget int) error {
 tmp,err:=os.CreateTemp(dir,"zs3-*.tmp")
 if err!=nil{return err}
 name:=tmp.Name()
 defer os.Remove(name)
 h:=sha256.New()
 buf:=make([]byte,min(4*len(report.retired),budget))
 for rest:=report.retired;len(rest)>0;{
  n:=min(len(rest),len(buf)/4)
  block:=buf[:n*4]
  for i,id:=range rest[:n]{binary.LittleEndian.PutUint32(block[i*4:],id)}
  h.Write(block)
  if _,err=tmp.Write(block);err!=nil{
   tmp.Close()
   return err
  }
  rest=rest[n:]
 }
 if err=tmp.Sync();err!=nil{tmp.Close();return err}
 if err=tmp.Close();err!=nil{return err}
 if err=os.Rename(name,filepath.Join(dir,"tombstones.bin"));err!=nil{return err}
 report.TombstonesSHA=hex.EncodeToString(h.Sum(nil))
 return nil
}

'''
p.write_text(s[:a]+v+helper+s[b:])
