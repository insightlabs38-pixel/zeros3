from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2231/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func (s *Store) offloadObject(');z=s.index('\nfunc ',a+6);q=s[a:z]
start=q.index('// The object\'s SHA-256 names a bundle;')
end=q.index('\n\tfireTestHook(hookRemoteAfterUpload)',start)
old=q[start:end]
assert 'io.MultiReader(readers...)' in old
q=q[:start]+'''// A small singleton already needs an upload buffer. Construct its proof
 // from those exact bytes before PUT, retaining only its index for the
 // unchanged independent origin readback check.
 key:="packs/"+g[0].info.id+packFileSuffix
 var sum string
 var cachedID packIndexIdentity
 var cachedIndex []byte
 buffered:=ma2235Mode.Load() && len(g)==1 && size<=2<<20 && size<=remotePartBytes
 if buffered {
  err:=func()error{
   data:=make([]byte,int(size))
   if _,err:=io.ReadFull(io.MultiReader(readers...),data);err!=nil{return err}
   proof:=bytes.NewReader(data)
   var err error
   cachedID,err=readPackIndexIdentity(proof,size)
   if err!=nil{return err}
   cachedIndex,err=buildRemoteReadIndex(proof,size,g[0].info.id,0)
   if err!=nil{return err}
   check:=sha256.Sum256(data)
   sum=hex.EncodeToString(check[:])
   fireTestHook(hookRemoteBeforeUpload)
   _,err=rs.put(ctx,key,"",data)
   return err
  }()
  if err!=nil{return size,0,0,err}
  ma2235Buffered.Add(1)
 }else{
 '''+old.replace('sum := hex.EncodeToString','sum = hex.EncodeToString').replace('key := "packs/" + g[0].info.id + packFileSuffix','')+'''
 }'''+q[end:]
start=q.index('id, err := readPackIndexIdentity(ma2231PackReader')
end=q.index('\n\t\tif !remoteReadIndexBuild',start)
prev=q[start:end]
assert 'buildRemoteReadIndex' in prev
q=q[:start]+'''id,ri:=cachedID,cachedIndex
  var err error
  if !buffered{
   id,err=readPackIndexIdentity(ma2231PackReader{files[i],2},m.info.size)
   if err!=nil{return size,size,stubs,err}
   ri,err=buildRemoteReadIndex(ma2231PackReader{files[i],3},m.info.size,m.info.id,members[i].Offset)
   if err!=nil{return size,size,stubs,err}
  }'''+q[end:]
p.write_text(s[:a]+'''var ma2235Mode atomic.Bool
var ma2235Buffered atomic.Int64

'''+q+s[z:])
