from pathlib import Path
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
a=s.index('func (s *Store) planHistoryRemoval(')
z=s.index('func historySplitPruneRows(',a)
s=s[a:z].replace('planHistoryRemoval(', 'ma1328PlanHistoryRemoval(',1)
for a,b in [('if cur, ferr := s.objFindCK(c.ck); ferr != nil {','if sha, found, ferr := s.ma1328CurrentDigest(c.ck); ferr != nil {'),('} else if cur != nil {\n\t\t\tlive[cur.manifestSHA256] = true','} else if found {\n\t\t\tlive[sha] = true')]:
 assert s.count(a)==1
 s=s.replace(a,b)
s+='''// Scope: the existing key already belongs to a removal change.
func (s *Store) ma1328CurrentDigest(ck string) ([32]byte, bool, error) {
    ns:=&s.ns
    if ns.damaged!=nil {return [32]byte{},false,ns.damaged}
    if e,ok:=ns.objMut.find(ck);ok {
        if e==nil{return [32]byte{},false,nil}
        return e.manifestSHA256,true,nil
    }
    if ns.objFrozen!=nil {
        if e,ok:=ns.objFrozen.find(ck);ok {
            if e==nil{return [32]byte{},false,nil}
            return e.manifestSHA256,true,nil
        }
    }
    payload,ok,e:=ns.obj.get(ck)
    if e!=nil||!ok{return [32]byte{},false,ns.fail(e)}
    var uuidScratch [36]byte
    _,sha,e:=objectRoot(payload,uuidScratch[:0],ns.obj.g.strs)
    return sha,e==nil,ns.fail(e)
}
'''
(p/'src/ma1328_trial_test.go').write_text('package main\n\n'+s)
