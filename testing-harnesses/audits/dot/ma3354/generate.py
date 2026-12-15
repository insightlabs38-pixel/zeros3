from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"ma3347/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func (s *Store) PlanHistoryPrune(')
j=s.index('\n// buildPruneFrames',i)
stock=s[i:j].replace('PlanHistoryPrune(','ma3354GuardOnly(',1)
q='selected[i] = selectPruneVersions(snap[key], opt.KeepLast, cutoff)'
assert stock.count(q)==1
stock=stock.replace(q,'''if opt.KeepLast == nil || *opt.KeepLast < len(snap[key]){
            selected[i] = selectPruneVersions(snap[key], opt.KeepLast, cutoff)
        }''')
b.write_text(s+'\n'+stock)

# Fourth research arm: for a protected on-disk row, reuse the existing
# checked historyRoots walker. On any discrepancy use the original decoder.
s=b.read_text()
i=s.index('func (s *Store) ma3347PlanHistoryPrune(')
j=s.index('\n// ma3347HistoryRows',i)
mode=s[i:j].replace('ma3347PlanHistoryPrune','ma3355CountOnlyPlan',1)
q='s.ma3347HistoryRows(opt.Bucket,opt.Prefix,opt.Key,func(key []byte,rows []*historyVersionEntry){'
assert mode.count(q)==1
mode=mode.replace(q,'s.ma3355HistoryRows(opt.Bucket,opt.Prefix,opt.Key,opt.KeepLast,func(key []byte,rows []*historyVersionEntry,count int){')
mode=mode.replace('examined+=len(rows)','examined+=count').replace('*opt.KeepLast>=len(rows)','*opt.KeepLast>=count')
s+='\n'+mode+'''
func ma3355Protected(payload []byte,strs []string,keep int,scratch []byte)(int,[]byte,bool){
    n,w:=binary.Uvarint(payload)
    if keep<=0||w<1||n==0||n>uint64(keep)||n>uint64(len(payload)){return 0,scratch,false}
    checked:=0
    scratch,err:=historyRoots(payload,scratch,strs,func([]byte,[32]byte){checked++})
    return checked,scratch,err==nil&&checked==int(n)
}

func (s *Store) ma3355HistoryRows(bucket,prefix,only string,keep *int,add func([]byte,[]*historyVersionEntry,int))error{
    if only!=""{
        return s.ma3347HistoryRows(bucket,prefix,only,func(key []byte,l []*historyVersionEntry){add(key,l,len(l))})
    }
    lo:=nsKey(bucket,prefix)
    s.mu.Lock()
    v,release,err:=s.nsHistoryView(lo)
    s.mu.Unlock()
    if err!=nil{return err}
    defer release()
    prefixBytes:=[]byte(lo)
    var raw [36]byte
    scratch:=raw[:0]
    for v.next()&&bytes.HasPrefix(v.key,prefixBytes){
        key:=v.key[len(bucket)+1:]
        if v.from<0&&keep!=nil{
            n,tmp,ok:=ma3355Protected(v.payload,v.base.t.g.strs,*keep,scratch)
            scratch=tmp
            if ok{
                add(key,nil,n)
                continue
            }
        }
        l,err:=v.value()
        if err!=nil{return s.nsFailed(err)}
        add(key,l,len(l))
    }
    return s.nsFailed(v.err)
}
'''
b.write_text(s)
