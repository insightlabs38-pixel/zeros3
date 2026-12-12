from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) offloadObject(');z=s.index('\nfunc ',a+6);q=s[a:z]
start=q.index('// The object\'s SHA-256 names a bundle;')
end=q.index('\n\tfireTestHook(hookRemoteAfterUpload)',start)
old=q[start:end]
assert 'io.MultiReader(readers...)' in old
q=q[:start]+'''key := "packs/" + g[0].info.id + packFileSuffix
 var sum string
 var preparedID packIndexIdentity
 var preparedIndex []byte
 buffered := remoteCanBufferSingleton(len(g),size,remotePartBytes)
 if buffered {
  // An ordinary small PUT buffers this pack anyway. Verify the exact same
  // bytes and prepare their read index before PUT. Do not keep the upload
  // buffer alive for the independent remote verification that follows.
  err:=func() error{
   data:=make([]byte,int(size))
   if _,e:=io.ReadFull(readers[0],data);e!=nil{return e}
   proof:=bytes.NewReader(data)
   var e error
   preparedID,e=readPackIndexIdentity(proof,size)
   if e!=nil{return e}
   preparedIndex,e=buildRemoteReadIndex(proof,size,g[0].info.id,0)
   if e!=nil{return e}
   check:=sha256.Sum256(data)
   sum=hex.EncodeToString(check[:])
   fireTestHook(hookRemoteBeforeUpload)
   _,e=rs.put(ctx,key,"",data)
   return e
  }()
  if err!=nil{return size,0,0,err}
 }else{
 '''+old.replace('sum := hex.EncodeToString','sum = hex.EncodeToString').replace('key := "packs/" + g[0].info.id + packFileSuffix','')+'''
 }'''+q[end:]
start=q.index('id, err := readPackIndexIdentity(files[i]')
end=q.index('\n\t\tif !remoteReadIndexBuild',start)
prev=q[start:end]
assert 'buildRemoteReadIndex' in prev
q=q[:start]+'''id,ri:=preparedID,preparedIndex
  var err error
  if !buffered{
   id,err=readPackIndexIdentity(files[i],m.info.size)
   if err!=nil{return size,size,stubs,err}
   ri,err=buildRemoteReadIndex(files[i],m.info.size,m.info.id,members[i].Offset)
   if err!=nil{return size,size,stubs,err}
  }'''+q[end:]
m=s.rfind('// offloadObject uploads',0,a)
assert m>0
helper='''// Bound alternate proof preparation independently of the multipart limit.
const remoteSingletonProofMax = 2 << 20

func remoteCanBufferSingleton(members int, size, partBytes int64) bool {
 return members==1 && size>0 && size<=remoteSingletonProofMax && size<=partBytes
}

'''
p.write_text(s[:m]+helper+s[m:a]+q+s[z:])
