from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
t=(q/'ma1353/src/ma1353_list_handles_linux_test.go').read_text()
a=t.index('func ma1353Time(');b=t.index('func TestMA1353',a)
t=t[:a]+t[b:]
t=t.replace('TestMA1353ListManifestHandles','TestMA1363ManifestScratch').replace('MA1353 lane=','MA1363 lane=')
t=t.replace('"fmt"','"fmt"\n"crypto/sha256"')
t=t.replace('for slot := range 2 {','for slot := range 3 {').replace('(pair + slot) % 2','(pair + slot) % 3')
a='h := &packHandles{fds: &s.fds}'
assert t.count(a)==1
t=t.replace(a,a+'\n var scratch [4096]byte\n direct:=0')
a='tm, e = ma1353Time(s, obj.entry, h)'
assert t.count(a)==1
t=t.replace(a,'''var ok bool
     var dst []byte
     if mode==2{dst=scratch[:]}
     tm,ok,e=ma1363Time(s,obj.entry,h,dst)
     if ok{direct++}''')
t=t.replace('opens=%d held=%d','opens=%d held=%d direct=%d').replace('opens, maxHeld)','opens, maxHeld,direct)')
t+='''

// Test-only bounded raw manifest reader. Any nonmatching form or
// unsuccessful read uses the existing verification and fallback.
func ma1363Time(s *Store,obj *objectEntry,h *packHandles,dst []byte)(time.Time,bool,error){
    if sm:=s.mcache.peek(obj.manifestSHA256,obj.manifestUUID);sm!=nil{return sm.man.CreatedAt,false,nil}
    h.close()
    st:=s.packSnap()
    loc,ok:=st.lookup(obj.manifestSHA256)
    if ok&&loc.tier==tierHot&&loc.codec==packCodecRaw&&!s.chunkRetired(obj.manifestSHA256){
     e:=st.locEntry(obj.manifestSHA256,loc);head:=e.recHdr();n:=int(head)+int(loc.stored)
     if n<=4096 {
      if dst==nil{dst=make([]byte,n)}
      f,err:=h.open(st,loc.pack)
      if err==nil{
        buf:=dst[:n]
        if _,err=f.ReadAt(buf,int64(loc.off)-head);err==nil&&packRecordHeaderOK(buf,e){
         payload:=buf[head:]
         if sha256.Sum256(payload)==obj.manifestSHA256&&isBinaryManifest(payload){
           m,_,err:=decodeBinaryManifestCore(payload,false,false)
           if err==nil{h.close();return m.CreatedAt,true,nil}
         }
        }
      }
     }
    }
    h.close()
    tm,e:=s.manifestCreatedAt(obj,h)
    return tm,false,e
}
'''
(p/'src/ma1363_list_handles_linux_test.go').write_text(t)
