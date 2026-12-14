from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('// history is the retained versions of ck in the capture.')
j=s.index('// liveGraph is the multiset',i)
old=s[i:j]
assert old.count('return c.hist.g.decodeHistory(payload)')==1
new='''// historyDelta emits the ordered roots of a captured history row.
func (c *nsCapture) historyDelta(ck string,d *graphDelta,sign int64,scratch []byte)([]byte,error) {
    emit:=func(l []*historyVersionEntry){
        for _,e:=range l{d.root(e.manifestSHA256,e.manifestUUID,sign)}
    }
    if l,ok:=nsLayersFind(c.histLayers,ck);ok {
        emit(l)
        return scratch,nil
    }
    payload,ok,err:=c.hist.get(ck)
    if err!=nil||!ok{return scratch,err}
    if len(payload)<4<<10 {
       l,err:=c.hist.g.decodeHistory(payload)
       if err==nil{emit(l)}
       return scratch,err
    }
    // The caller's delta is private until all rows have validated.
    return historyRoots(payload,scratch,c.hist.g.strs,func(uuid []byte,sha [32]byte){
        d.root(sha,string(uuid),sign)
    })
}

'''
s=s[:i]+new+s[j:]
i=s.index('\tfor _, ck := range histKeys {',s.index('func (s *Store) graphMark('))
j=s.index('\n\t// Manifests whose count',i)
old=s[i:j]
assert 'g.cap.history(ck)' in old and 'c.history(ck)' in old
new='''    var historyScratch [36]byte
    w:=historyScratch[:0]
    for _,ck:=range histKeys{
        var err error
        w,err=g.cap.historyDelta(ck,d,-1,w)
        if err==nil{w,err=c.historyDelta(ck,d,1,w)}
        if err!=nil{s.nsFailed(err);return res,"namespace read"}
    }
'''
Path(sys.argv[2]).write_text(s[:i]+new+s[j:])
