from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
marker='// liveGraph is the multiset the persistent roots of one mark reach'
assert s.count(marker)==1
s=s.replace(marker,'''var ma3106Arm atomic.Uint32
var ma3106Persisted atomic.Uint64

// ma3106VisitHistory visits the same ordered roots without decoding
// unrelated fields of a generation row. The caller discards its entire
// private delta on any parsing error.
func (c *nsCapture) ma3106VisitHistory(ck string,d *graphDelta,sign int64,scratch []byte)([]byte,error) {
    if l,ok:=nsLayersFind(c.histLayers,ck);ok {
        for _,e:=range l {d.root(e.manifestSHA256,e.manifestUUID,sign)}
        return scratch,nil
    }
    payload,ok,err:=c.hist.get(ck)
    if err!=nil||!ok{return scratch,err}
    ma3106Persisted.Add(1)
    return historyRoots(payload,scratch,c.hist.g.strs,func(uuid []byte,sha [32]byte){
        d.root(sha,string(uuid),sign)
    })
}

'''+marker)
i=s.index('\tfor _, ck := range histKeys {',s.index('func (s *Store) graphMark('))
j=s.index('\n\t// Manifests whose count',i)
b=s[i:j]
assert 'for _, e := range o' in b and 'for _, e := range n' in b
new='''    if ma3106Arm.Load()==1 {
        var scratch [36]byte
        w:=scratch[:0]
        for _,ck:=range histKeys{
            var err error
            w,err=g.cap.ma3106VisitHistory(ck,d,-1,w)
            if err==nil{w,err=c.ma3106VisitHistory(ck,d,1,w)}
            if err!=nil{s.nsFailed(err);return res,"namespace read"}
        }
    } else {
''' + b + '\n}\n'
assert '\td := &graphDelta{' in s[s.index('func (s *Store) graphMark('):i]
Path(sys.argv[2]).write_text(s[:i]+new+s[j:])
