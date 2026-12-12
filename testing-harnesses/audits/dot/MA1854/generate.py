"""Test-only: bound transient input and decoded scratch for exact cover scans."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
old="func (cc *coldCarry) decodeCarried(r coldCarryRec, payload []byte, v packDictValue) ([]byte, error) {"
assert s.count(old)==1
s=s.replace(old,old.replace("v packDictValue)","v packDictValue, scratch ...[]byte)"))
old="return decodePackPayloadD(r.e.codec, payload, r.e.logical, r.e.sha, nil, dict, true)"
assert s.count(old)==1
s=s.replace(old,'''var dst []byte
 if len(scratch)>0 {dst=scratch[0]}
 return decodePackPayloadD(r.e.codec,payload,r.e.logical,r.e.sha,dst,dict,true)''')
a=s.index("func (cc *coldCarry) liveCovered(")
z=s.index("// ctxCover checks",a)
v=s[a:z]
def sub(old,new):
 global v
 assert v.count(old)==1,old
 v=v.replace(old,new)
sub("parallelFor(len(dead), maintWorkers(), 8, func(i int) {","parallelForState(len(dead),maintWorkers(),8,newMA1854Scratch,func(*ma1854Scratch){},func(local *ma1854Scratch,i int){")
sub("parallelFor(len(todo), maintWorkers(), 8, func(i int) {","parallelForState(len(todo),maintWorkers(),8,newMA1854Scratch,func(*ma1854Scratch){},func(local *ma1854Scratch,i int){")
sub("payload, _, err := cc.readCarried(dead[i])","payload,err:=cc.ma1854Read(dead[i],local)")
sub("payload, _, err := cc.readCarried(todo[i])","payload,err:=cc.ma1854Read(todo[i],local)")
sub("cc.decodeCarried(dead[i], payload, v)","cc.ma1854Decode(dead[i],payload,v,local)")
sub("cc.decodeCarried(todo[i], payload, v)","cc.ma1854Decode(todo[i],payload,v,local)")
helper='''var ma1854Mode int
type ma1854Scratch struct{stored,decoded []byte}
func newMA1854Scratch()*ma1854Scratch{
 if ma1854Mode==0{return nil}
 return &ma1854Scratch{}
}
func ma1854Grow(old []byte,required int)[]byte{
 if cap(old)<required{
  const quantum=16<<10
  old=make([]byte,min(maxPackedChunkBytes,(required+quantum-1)&^(quantum-1)))
 }
 return old[:required]
}
func (cc *coldCarry) ma1854Read(r coldCarryRec, local *ma1854Scratch)([]byte,error){
 if local==nil{
  p,_,e:=cc.readCarried(r);return p,e
 }
 local.stored=ma1854Grow(local.stored,int(r.e.stored))
 if _,e:=r.f.ReadAt(local.stored,int64(r.e.off));e!=nil{return nil,e}
 if ma1854Mode==1 {
  // Match incumbent work whose answer the cover caller does not consume.
  // The original load is retained in the restricted first prototype arm.
  if _,ok:=cc.verified[r.e.sha];ok{ma1854ExtraDigest.Add(int64(sha256.Sum256(local.stored)[0]))}
 }
 return local.stored,nil
}
func (cc *coldCarry) ma1854Decode(r coldCarryRec,payload []byte,v packDictValue,local *ma1854Scratch)([]byte,error){
 if local==nil||r.e.codec==packCodecRaw{return cc.decodeCarried(r,payload,v)}
 local.decoded=ma1854Grow(local.decoded,int(r.e.logical))
 return cc.decodeCarried(r,payload,v,local.decoded)
}

'''
s=s[:a]+helper+v+s[z:]
p.write_text(s)
