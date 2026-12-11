from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1192/src/zeros3.go').read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('first int64, prefetched, allowDisk bool)','first int64,prefetched bool,admit func(int64)bool)')
one('if name!=""&&allowDisk{','if name!=""&&(admit==nil||admit(run[i].k.idx)){')
one('r.fill(key,size,pages,owned,first,false,true)','r.fill(key,size,pages,owned,first,false,nil)')
x='''allowDisk:=true
 if r.disk!=nil&&ma1192On.Load()&&bytes>max(0,r.disk.limit-r.disk.bytes()){
  allowDisk=false
  ma1192Skipped.Add(bytes)
 }'''
assert s.count(x)==1
s=s.replace(x,'''var admit func(int64)bool
 if mode:=ma1194Mode.Load();r.disk!=nil&&mode!=0{
  spare:=max(0,r.disk.limit-r.disk.bytes())
  if bytes>spare{
   slots:=spare/r.disk.slot()
   switch mode{
   case 1:
    ma1192Skipped.Add(bytes)
    admit=func(int64)bool{return false}
   case 2:
    stop:=first+slots
    ma1192Skipped.Add(bytes-slots*remotePageBytes)
    admit=func(idx int64)bool{return idx<stop}
   case 3:
    head,tail:=first+(slots+1)/2,last-slots/2
    ma1192Skipped.Add(bytes-slots*remotePageBytes)
    admit=func(idx int64)bool{return idx<head||idx>tail}
   }
  }
 }''',1)
one('r.fill(key,size,pages,owned,first,true,allowDisk)','r.fill(key,size,pages,owned,first,true,admit)')
s=s.replace('ma1192','ma1194')
(p/'src/zeros3.go').write_text(s)
