from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) sqlRun(');b=s.index('// ---- answers that are kept',a);f=s[a:b]
needle='plan, values, e := x.factorAggregate(q)';assert f.count(needle)==1
f=f.replace(needle,'''var plan *BagStats
 var values []TypedValue
 var grouped func(func([]TypedValue)error)error
 var e error
 if req.Into==nil{plan,grouped,e=x.factorGrouped(q)}
 if plan==nil&&e==nil{plan,values,e=x.factorAggregate(q)}''')
needle='''if err = emit(values); err != nil {
			return nil, fail(err)
		}''';assert f.count(needle)==1
f=f.replace(needle,'''if grouped!=nil{err=grouped(emit)}else{err=emit(values)}
 if err!=nil{return nil,fail(err)}''')
s=s[:a]+f+s[b:]+'\n'+(Path(__file__).parent/'extension.go.txt').read_text();p.write_text(s)
