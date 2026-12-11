from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
a=s.index('func (srv *Server) handleListObjectsV2')
b=s.index('// xmlAppendListKey',a)
v=s[a:b]
old='''h := &packHandles{fds: &srv.store.fds}
	for _, obj := range page.contents {
		createdAt, merr := srv.store.manifestCreatedAt(obj.entry, h)'''
assert v.count(old)==1
v=v.replace(old,'''h := &packHandles{fds: &srv.store.fds}
    var groupedTimes []time.Time
    var groupedErrors []error
    if ma1357Enabled.Load() {groupedTimes,groupedErrors=srv.store.ma1357BatchTimes(page,h)}
	for i, obj := range page.contents {
        var createdAt time.Time
        var merr error
        if groupedTimes==nil{createdAt,merr=srv.store.manifestCreatedAt(obj.entry,h)}else{createdAt,merr=groupedTimes[i],groupedErrors[i]}''')
s=s[:a]+v+s[b:]
i=s.index('// xmlAppendListKey')
s=s[:i]+'''// Experiment gate only; do not deploy the timed dual variant.
var ma1357Enabled atomic.Bool

func (s *Store) ma1357BatchTimes(page listObjectsV2Page,h *packHandles)([]time.Time,[]error){
    slots:=packFDLimit()
    st:=s.packSnap()
    if slots<4||slots>32||len(st.packs)<=slots||len(page.contents)<256{return nil,nil}
    var first [65]int32
    n:=0
    for _,obj:= range page.contents[:min(len(page.contents),2*slots)] {
        pos,ok:=st.lookup(obj.entry.manifestSHA256)
        if !ok||slices.Contains(first[:n],pos.pack){continue}
        first[n]=pos.pack;n++
        if n>slots{break}
    }
    if n<=slots{return nil,nil}
    type key struct{ i int;pack int32;off uint64}
    order:=make([]key,len(page.contents))
    for i,obj:=range page.contents {
       loc,ok:=st.lookup(obj.entry.manifestSHA256)
       order[i]=key{i:i,pack:-1}
       if ok{order[i].pack=loc.pack;order[i].off=loc.off}
    }
    slices.SortFunc(order,func(a,b key)int{return cmp.Or(cmp.Compare(a.pack,b.pack),cmp.Compare(a.off,b.off),cmp.Compare(a.i,b.i))})
    times:=make([]time.Time,len(order)); errs:=make([]error,len(order))
    defer h.close()
    for _,k:=range order{
       obj:=page.contents[k.i].entry
       if m:=s.mcache.peek(obj.manifestSHA256,obj.manifestUUID);m!=nil {
          times[k.i]=m.man.CreatedAt;continue
       }
       m,e:=s.readVerifiedManifestAs(obj.manifestUUID,obj.manifestSHA256,h,false,false)
       times[k.i],errs[k.i]=m.CreatedAt,e
       if e!=nil{h.close();continue}
       if len(h.held)>1{
        d:=h.held[len(h.held)-1]
        for _,old:=range h.held[:len(h.held)-1]{h.fds.put(old)}
        h.held[0]=d;clear(h.held[1:]);h.held=h.held[:1]
       }
    }
    return times,errs
}

'''+s[i:]
(p/'src/zeros3.go').write_text(s)
