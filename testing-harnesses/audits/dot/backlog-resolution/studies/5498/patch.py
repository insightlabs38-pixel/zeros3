from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) sqlRun(');b=s.index('// ---- answers that are kept',a)
f=s[a:b]
old='''\tif st.Plan, err = x.rows(q.plan, emit); err != nil {
\t\treturn nil, fail(err)
\t}
\tfor _, f := range x.leaves {
\t\tf()
\t}
\tfor _, y := range x.scans {'''
new=''' collect:=func(x *sqlExec){
 for _, f := range x.leaves { f() }
 for _, y := range x.scans {'''
assert f.count(old)==1;f=f.replace(old,new)
old2='''\tst.Peak, st.Spilled = m.peak, m.written
\treturn json.Marshal(st)'''
new2=''' }
 plan,values,e:=x.factorAggregate(q)
 if errors.Is(e,errSQLFactorDeclined)||errors.Is(e,errBagMemory){
  collect(x)
  st.Peak,st.Spilled=m.peak,m.written
  m.close()
  fresh,e:=bagMemory(ctx,limit,filepath.Join(s.root,"tmp"),min(cmp.Or(req.Spill,bagDefaultSpill),bagDefaultSpill))
  if e!=nil{return nil,fail(e)}
  m=fresh
  x=&sqlExec{s:s,ctx:ctx,b:q.b,m:m,workers:min(4,runtime.GOMAXPROCS(0)),bytes:min(max(limit/64,64<<10),4<<20)}
  plan=nil
 }else if e!=nil{return nil,fail(e)}
 if plan!=nil{
  st.Plan=plan
  if err=emit(values);err!=nil{return nil,fail(err)}
 }else if st.Plan,err=x.rows(q.plan,emit);err!=nil{return nil,fail(err)}
 collect(x)
 st.Peak=max(st.Peak,m.peak);st.Spilled+=m.written
 return json.Marshal(st)'''
assert f.count(old2)==1;f=f.replace(old2,new2);s=s[:a]+f+s[b:]
s+='\n'+(Path(__file__).parent/'extension.go.txt').read_text();p.write_text(s)
