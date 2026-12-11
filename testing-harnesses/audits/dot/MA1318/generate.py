from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1313/src/ma1313_test.go').read_text().replace('ma1313','ma1318').replace('TestMA1313PruneMemoForgetNoCopy','TestMA1318MemoUnderLoad')
i=s.index('func (s *Store) ma1318Forget(')
j=s.index('func ma1318Digest(',i)
g=s[i:j].replace('ma1318Forget(vs []historyPruneVersion)','ma1318SkipDisjoint(vs []historyPruneVersion, beforeNoop func())',1)
a='next := &markMemo{m: make(map[[32]byte]*reachManifest, len(cur.m)), bytes: cur.bytes}'
assert g.count(a)==1
g=g.replace(a,'''hit:=false
        for _,v:=range vs {if cur.m[v.manSHA]!=nil{hit=true;break}}
        if !hit{
          if beforeNoop!=nil{beforeNoop()}
          if s.markMemo.CompareAndSwap(cur,cur){return}
          continue
        }
        '''+a)
s=s[:j]+g+s[j:]
a='{"warm-disjoint", 16384, 8192, 1 << 20}'
assert s.count(a)==1
s=s.replace(a,a+',{"warm-late-overlap",16384,8192,1<<20}')
a='v = append(v, historyPruneVersion{manSHA: sha})'
assert s.count(a)==1
s=s.replace(a,'''if i==desc.ids-1 && desc.name=="warm-late-overlap"{sha=ma1318Digest(123)}
   '''+a)
s=s.replace('slot := range 2','slot := range 3').replace('(pair + slot) % 2','(pair + slot) % 3')
a='''} else {
							candidate.ma1318Forget(v)
						}'''
b='''} else if mode==1{
      candidate.ma1318Forget(v)
    } else{
      candidate.ma1318SkipDisjoint(v,nil)
    }'''
assert s.count(a)==1
s=s.replace(a,b)
s+='''
func TestMA1318MemoCASRetry(t *testing.T){
 selected,unrelated:=ma1318Digest(1),ma1318Digest(2)
 a,b:=&reachManifest{sha:selected},&reachManifest{sha:unrelated}
 old:=&markMemo{m:map[[32]byte]*reachManifest{unrelated:b},bytes:markMemoCost(b)}
 next:=&markMemo{m:map[[32]byte]*reachManifest{selected:a,unrelated:b},bytes:markMemoCost(a)+markMemoCost(b)}
 store:=&Store{};store.markMemo.Store(old)
 hits:=0
 store.ma1318SkipDisjoint([]historyPruneVersion{{manSHA:selected}},func(){
   hits++
   if hits==1{store.markMemo.Store(next)}
 })
 got:=store.markMemo.Load()
 if hits!=1||len(got.m)!=1||got.m[unrelated]!=b||got.bytes!=markMemoCost(b){t.Fatal("retry failed to remove newly published memo entry")}
 if len(next.m)!=2{t.Fatal("new immutable memo was edited")}
}
'''
(p/'src/ma1318_test.go').write_text(s)
