from pathlib import Path
import sys
b=Path(sys.argv[1]).read_text()
i=b.index("var ma3085Arm ")
j=b.index("\n// commitObjectRootSerial",i)
core=b[i:j]
x=core.index("func (s *Store) ma3085Stock(")
y=core.index("func (s *Store) ma3085Unified(",x)
orig=core[x:y]
def once(s,a,c):
    assert s.count(a)==1,a
    return s.replace(a,c)
guard=orig.replace("ma3085Stock(","ma3089Guard(",1)
a="""ck := nsKey(r.bucket, r.key)
			prior, seen := histView[ck]
			hist, err := s.histPrepare(r.bucket, r.key, prev, prior, seen)
			if err != nil {
				r.err = fmt.Errorf("commit: reading history: %w", err)
				continue
			}"""
guard=once(guard,a,"""var ck string
            var hist *histPending
            if prev!=nil{
                ck=nsKey(r.bucket,r.key)
                prior,seen:=histView[ck]
                var err error
                hist,err=s.histPrepare(r.bucket,r.key,prev,prior,seen)
                if err!=nil{r.err=fmt.Errorf("commit: reading history: %w",err);continue}
            }""")
lean=orig.replace("ma3085Stock(","ma3089Lean(",1)
lean=once(lean,"histView := map[string][]*historyVersionEntry{}","histView := map[viewKey]*histPending{}")
lean=once(lean,a,"""var hist *histPending
            if prev!=nil{
                var prior []*historyVersionEntry
                p:=histView[key]
                if p!=nil{prior=p.list}
                var err error
                hist,err=s.histPrepare(r.bucket,r.key,prev,prior,p!=nil)
                if err!=nil{r.err=fmt.Errorf("commit: reading history: %w",err);continue}
            }""")
lean=once(lean,"view[key], histView[ck] = nil, hist.list","view[key], histView[key] = nil, hist")
lean=once(lean,"histView[ck] = hist.list","histView[key] = hist")
entry="""var ma3085Arm atomic.Uint32
func (s *Store) runRootCommits(req []*rootCommitReq) {
    switch ma3085Arm.Load(){
    case 1:s.ma3089Lean(req)
    case 3:s.ma3089Guard(req)
    default:s.ma3085Stock(req)
    }
}
"""
Path(sys.argv[2]).write_text(b[:i]+entry+orig+lean+guard+b[j:])
t=Path("ma3085/history_test.go").read_text().replace("MA3085","MA3089")
a='orders:=[5][3]uint32{{0,1,2},{2,0,1},{1,2,0},{0,2,1},{2,1,0}}'
assert a in t
t=t.replace(a,'orders:=[5][4]uint32{{0,1,2,3},{3,2,0,1},{1,0,3,2},{2,3,1,0},{0,2,1,3}}').replace('[]uint32{1,2}','[]uint32{1,2,3}')
t=t.replace('"strings"','"strings"\n    "sort"')
target='''if !reflect.DeepEqual(oracle,recorded[arm])||!reflect.DeepEqual(firstErrs,errs[arm]){
                    t.Fatalf("batch history/status mismatch %s arm=%d",shape,arm)
                }'''
check='''if !reflect.DeepEqual(firstErrs,errs[arm]){
                    for i,w:=range firstErrs {
                       if i>=len(errs[arm])||errs[arm][i]!=w {
                           var e string
                           if i<len(errs[arm]){e=errs[arm][i]}
                           t.Errorf("batch result mismatch %s arm=%d member=%d got=%q want=%q",shape,arm,i,e,w)
                           break
                       }
                    }
                    continue
                }
                if !reflect.DeepEqual(oracle,recorded[arm]){
                    names:=make([]string,0,len(oracle));for k:=range oracle{names=append(names,k)};sort.Strings(names)
                    for _,k:=range names{
                       if !reflect.DeepEqual(oracle[k],recorded[arm][k]){
                           t.Errorf("history mismatch %s arm=%d suffix=%q: want=%+v got=%+v",shape,arm,k[max(0,len(k)-8):],oracle[k],recorded[arm][k])
                           break
                       }
                    }
                    continue
                }
                t.Logf("MA3089 exact variant=%d shape=%s rep=%d",arm,shape,rep)'''
assert t.count(target)==1
t=t.replace(target,check)
t=t.replace('keys:=make([]string,320)','nKeys:=320;if shape=="wide-long"{nKeys=96};keys:=make([]string,nKeys)')
needle='''if r.err!=nil{msg=r.err.Error()}'''
assert needle in t
t=t.replace(needle,'''if r.err!=nil{
                        msg=r.err.Error()
                        if msg!="intentional condition rejection"{
                           t.Fatalf("workload did not reach successful publication: %v",r.err)
                        }
                    }''')
Path(sys.argv[3]).write_text(t)
