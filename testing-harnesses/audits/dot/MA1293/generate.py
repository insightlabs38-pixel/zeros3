from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=(p.parent.parent.parent/'ma1281/src/zeros3.go').read_text()
lo=s.index('func (s *Store) offloadObject(')
hi=s.index('func writeRemoteStub(',lo)
g=s[lo:hi]
a='fireTestHook(hookRemoteBeforeUpload)'
assert g.count(a)==1
g=g.replace(a,'''// Derive before PUT so only the compact proof has to remain live
 // across HEAD/readback. Neither proof may publish the stub alone.
 var ownedIndex []byte
 var ownedBody [32]byte
 owned:=prepared!=nil
 if owned {
   if e:=ctx.Err();e!=nil{return size,0,0,e}
   var e error
   ownedIndex,e=prepared.readIndex(g[0].info.id,members[0].Offset)
   if e!=nil{return size,0,0,e}
   ownedBody=prepared.body
 }
 '''+a)
a='fireTestHook(hookRemoteAfterUpload)'
assert g.count(a)==1
g=g.replace(a,'prepared=nil\n '+a)
a='''if prepared != nil {
			if id.bodySHA != prepared.body {
				return size, size, stubs, fmt.Errorf("remote: original pack %s identity differs from the upload snapshot", m.info.id)
			}
			ri, err = prepared.readIndex(m.info.id, members[i].Offset)
			prepared = nil
		} else {'''
assert g.count(a)==1
g=g.replace(a,'''if owned {
   if id.bodySHA!=ownedBody{
      return size,size,stubs,fmt.Errorf("remote: original pack %s identity differs from the upload snapshot",m.info.id)
   }
   ri=ownedIndex
 }else{''')
s=s[:lo]+g+s[hi:]
p.write_text(s)
