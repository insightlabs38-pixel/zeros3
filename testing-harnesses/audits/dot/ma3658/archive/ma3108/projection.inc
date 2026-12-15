var ma3108Projection atomic.Bool

// ma3108Version scans every field needed to validate a row and retains
// only the selected record range. Decode that one with the original
// version decoder after proving the suffix complete.
func (g *nsGen) ma3108Version(payload []byte, want string) (*historyVersionEntry,error) {
    wanted,canonical:=nsParseUUID(want)
    r:=nsReader{b:payload,strs:g.strs}
    n:=r.uv()
    if r.err!=nil||n==0||n>uint64(len(payload)){return nil,errNSCorrupt}
    var picked []byte
    var seq, pickedPrevious uint64
    for range n {
        start,before:=r.b,seq
        f:=r.take(1)
        if r.err!=nil{return nil,errNSCorrupt}
        flag:=f[0]
        seq+=r.uv()
        if flag&nsFlagUTC!=0{
            r.uv()
            r.uv()
        } else if when:=r.lenBytes();r.err==nil{
            var tm time.Time
            if tm.UnmarshalBinary(when)!=nil{r.fail()}
        }
        r.skipRef()
        r.skipRef()
        r.take(sha256.Size)
        if int64(r.uv())<0{r.fail()}
        uuidBinary:=flag&nsFlagUUID!=0
        var uuid []byte
        if uuidBinary{uuid=r.take(16)}else{uuid=r.lenBytes()}
        if flag&nsFlagETag!=0{r.take(16)}else{r.lenBytes()}
        id,binaryID:=uuid,uuidBinary
        if flag&nsFlagVersionID!=0{
            binaryID=flag&nsFlagIDUUID!=0
            if binaryID{id=r.take(16)}else{id=r.lenBytes()}
        }
        if r.err!=nil{return nil,errNSCorrupt}
        if picked==nil{
            match:=false
            if binaryID{match=canonical&&bytes.Equal(id,wanted[:])}else{match=string(id)==want}
            if match{picked,pickedPrevious=start[:len(start)-len(r.b)],before}
        }
    }
    if len(r.b)!=0{return nil,errNSCorrupt}
    if picked==nil{return nil,errNoSuchVersion}
    row:=append([]byte{1},picked...)
    list,e:=g.decodeHistory(row)
    if e!=nil{return nil,e}
    list[0].seq+=pickedPrevious
    return list[0],nil
}

func (s *Store) ma3108FindHistoryVersion(bucket,key,version string)(*historyVersionEntry,error){
    ns:=&s.ns
    if ns.damaged!=nil{return nil,ns.damaged}
    ck:=nsKey(bucket,key)
    l,ok:=ns.histMut.find(ck)
    if !ok && ns.histFrozen!=nil{l,ok=ns.histFrozen.find(ck)}
    if ok{
        for _,e:=range l{if e.versionID==version{return e,nil}}
        return nil,errNoSuchVersion
    }
    p,ok,e:=ns.hist.get(ck)
    if e!=nil{return nil,ns.fail(e)}
    if !ok{return nil,errNoSuchVersion}
    v,e:=ns.hist.g.ma3108Version(p,version)
    return v,ns.fail(e)
}
