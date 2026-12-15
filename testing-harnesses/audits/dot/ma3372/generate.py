"""Lab: age predicates before allocating typed objects in valid stored row order."""
from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"ma3362/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
q='opt.Key,opt.KeepLast,func(key []byte,rows []*historyVersionEntry,count int){'
assert s.count(q)==1
s=s.replace(q,'opt.Key,opt.KeepLast,cutoff,func(key []byte,rows []*historyVersionEntry,count int,ready bool){')
q='''        selected:=selectPruneVersions(rows,opt.KeepLast,cutoff)
        if len(selected)!=0'''
assert s.count(q)==1
s=s.replace(q,'''        selected:=rows
        if !ready{selected=selectPruneVersions(rows,opt.KeepLast,cutoff)}
        if len(selected)!=0''')
i=s.index("func (s *Store) walkHistoryPruneRows(")
j=s.index("\n// buildPruneFrames",i)
v=s[i:j]
q='only string,keep *int,add func([]byte,[]*historyVersionEntry,int))error{'
assert v.count(q)==1
v=v.replace(q,'only string,keep *int,cutoff *time.Time,add func([]byte,[]*historyVersionEntry,int,bool))error{')
v=v.replace('add([]byte(only),l,len(l))','add([]byte(only),l,len(l),false)')
v=v.replace('add(key,nil,n)','add(key,nil,n,true)')
q='        l,err:=v.value()'
assert v.count(q)==1
v=v.replace(q,'''        if ma3372Selective.Load()&&v.from<0&&cutoff!=nil{
            if entries,n,ok:=ma3372SelectStoredHistory(v.payload,v.base.t.g.strs,keep,*cutoff);ok{
                add(key,entries,n,true)
                continue
            }
        }
'''+q)
v=v.replace('add(key,l,len(l))','add(key,l,len(l),false)')
s=s[:i]+v+s[j:]
s+='''
var ma3372Selective atomic.Bool

// validateSkippedHistoryIdentity consumes the same bounded fields as identity
// and the version ID branch, without building any decoded strings.
func ma3372SkipIdentity(r *nsReader,flags byte){
    if flags&nsFlagUUID!=0{r.take(16)}else{r.lenBytes()}
    if flags&nsFlagETag!=0{r.take(16)}else{r.lenBytes()}
    if flags&nsFlagVersionID!=0{
        if flags&nsFlagIDUUID!=0{r.take(16)}else{r.lenBytes()}
    }
}

func ma3372SelectStoredHistory(payload []byte,strs []string,keep *int,cutoff time.Time)([]*historyVersionEntry,int,bool){
    r:=nsReader{b:payload,strs:strs}
    count:=r.uv()
    if r.err!=nil||count==0||count>uint64(len(payload)){return nil,0,false}
    n,nEligible:=int(count),int(count)
    if keep!=nil{nEligible=max(0,n-*keep)}
    var seq uint64
    var out []*historyVersionEntry
    for i:=range n{
        fl:=r.take(1)
        if r.err!=nil{return nil,0,false}
        flags:=fl[0]
        seqNext:=seq+r.uv()
        if i>0&&seqNext<=seq{return nil,0,false} // ties and wraparound use the original sort
        seq=seqNext
        var archived time.Time
        if flags&nsFlagUTC!=0{
            sec,w:=binary.Varint(r.b)
            if w<1{return nil,0,false}
            r.b=r.b[w:]
            archived=time.Unix(sec,int64(r.uv())).UTC()
        }else if err:=archived.UnmarshalBinary(r.lenBytes());err!=nil{return nil,0,false}
        if i<nEligible&&archived.Before(cutoff){
            e:=&historyVersionEntry{seq:seq,archivedAt:archived}
            e.reason=r.ref()
            e.contentType=r.ref()
            copy(e.manifestSHA256[:],r.take(32))
            e.size=int64(r.uv())
            e.manifestUUID,e.etag=r.identity(flags)
            switch{
            case flags&nsFlagVersionID==0:
                e.versionID=e.manifestUUID
            case flags&nsFlagIDUUID!=0:
                if raw:=r.take(16);r.err==nil{e.versionID=string(nsAppendUUID(nil,raw))}
            default:
                e.versionID=string(r.lenBytes())
            }
            if r.err!=nil||e.size<0{return nil,0,false}
            out=append(out,e)
        }else{
            r.skipRef()
            r.skipRef()
            r.take(32)
            if int64(r.uv())<0{return nil,0,false}
            ma3372SkipIdentity(&r,flags)
            if r.err!=nil{return nil,0,false}
        }
    }
    if len(r.b)!=0{return nil,0,false}
    return out,n,true
}
'''
b.write_text(s)
