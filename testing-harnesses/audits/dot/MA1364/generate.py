from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'recovery-df7172/src/zeros3.go').read_text()
a=s.index('func (st *packState) readPackedRecord(')
b=s.index('\n}',a)+2
old=s[a:b]
head,body=old.split(' {\n',1)
wrap=head+''' {
 return st.readPackedRecordScratch(sum,loc,h,tr,deferRawHash,nil)
}

'''
head=head.replace('readPackedRecord(', 'readPackedRecordScratch(',1).replace('deferRawHash bool)', 'deferRawHash bool,scratch []byte)')
a0='buf := make([]byte, rh+int64(loc.stored))'
assert body.count(a0)==1
body=body.replace(a0,'''size:=rh+int64(loc.stored)
 var buf []byte
 if scratch!=nil&&int64(cap(scratch))>=size {buf=scratch[:size]}else{buf=make([]byte,size)}''')
s=s.replace(old,wrap+head+' {\n'+body,1)
a=s.index('func (srv *Server) handleListObjectsV2')
b=s.index('// xmlAppendListKey',a)
v=s[a:b]
old='''h := &packHandles{fds: &srv.store.fds}
	for _, obj := range page.contents {
		createdAt, merr := srv.store.manifestCreatedAt(obj.entry, h)'''
assert v.count(old)==1
v=v.replace(old,'''h := &packHandles{fds: &srv.store.fds}
    var scratch []byte
    if ma1364Enabled.Load() && len(page.contents)>=256{scratch=make([]byte,4096)}
	for _, obj := range page.contents {
        var createdAt time.Time
        var merr error
        if scratch==nil{createdAt,merr=srv.store.manifestCreatedAt(obj.entry,h)}else{createdAt,merr=srv.store.ma1364ScratchManifestTime(obj.entry,h,scratch)}''')
s=s[:a]+v+s[b:]
i=s.index('// xmlAppendListKey')
s=s[:i]+'''// Test-only mode and accounting, not a production experiment flag.
var ma1364Enabled atomic.Bool
var ma1364RawHit,ma1364Fallback atomic.Int64

func(s *Store)ma1364ScratchManifestTime(obj *objectEntry,h *packHandles,scratch []byte)(time.Time,error){
 if sm:=s.mcache.peek(obj.manifestSHA256,obj.manifestUUID);sm!=nil{return sm.man.CreatedAt,nil}
 st:=s.packSnap()
 loc,ok:=st.lookup(obj.manifestSHA256)
 if ok&&loc.tier==tierHot&&loc.codec==packCodecRaw&&int64(loc.stored)+packRecHdr(st.packs[loc.pack].v2)<=int64(len(scratch))&&!s.chunkRetired(obj.manifestSHA256){
    data,e:=st.readPackedRecordScratch(obj.manifestSHA256,loc,h,s.packTrace,false,scratch)
    if e==nil&&isBinaryManifest(data){
      man,_,e:=decodeBinaryManifestCore(data,false,false)
      if e==nil {h.close();ma1364RawHit.Add(1);return man.CreatedAt,nil}
    }
    h.close()
 }
 ma1364Fallback.Add(1)
 return s.manifestCreatedAt(obj,h)
}

'''+s[i:]
(p/'src/zeros3.go').write_text(s)
