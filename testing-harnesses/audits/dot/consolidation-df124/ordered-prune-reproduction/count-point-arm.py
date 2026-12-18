from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('func (s *Store) walkHistoryPruneRows(')
j=s.index('func countProtectedHistoryRow(',i) if 'func countProtectedHistoryRow(' in s[i:] else s.index('// buildPruneFrames',i)
t=s[i:j]
a='''        s.mu.Lock()
        l,err:=s.histFind(bucket,only)
        s.mu.Unlock()
        if err==nil&&len(l)>0{add([]byte(only),l,len(l))}
        return err'''
b='''        s.mu.Lock()
        l,payload,disk,err:=s.histSourceCK(nsKey(bucket,only))
        if err!=nil{s.mu.Unlock();return err}
        if disk {
            if keep!=nil {
                var scratch [36]byte
                if n,_,ok:=countProtectedHistoryRow(payload,s.ns.hist.g.strs,*keep,scratch[:0]);ok{
                    s.mu.Unlock()
                    add([]byte(only),nil,n)
                    return nil
                }
            }
            l,err=s.ns.hist.g.decodeHistory(payload)
            s.ns.fail(err)
        }
        s.mu.Unlock()
        if err==nil&&len(l)>0{add([]byte(only),l,len(l))}
        return err'''
assert t.count(a)==1
p.write_text(s[:i]+t.replace(a,b)+s[j:])
