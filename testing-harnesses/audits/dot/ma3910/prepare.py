from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text().replace('MA3892','MA3910').replace('"reflect"','"reflect"\n "fmt"').replace('"runtime"','').replace('"time"','').replace('var ma3892Mode int','').replace(' defer func(){ma3892Mode=0}()','')
i=s.index(' for a:=1;');j=s.index(' old:=slices.Clone',i)
s=s[:i]+''' q,e:=s.planRecon(live,true);mustOK(t,e)
 if !reflect.DeepEqual(stock,q){t.Fatal("stable packed family plan changed")}
'''+s[j:]
i=s.index(' for _,order:=');j=s.index(' lab.exact',i)
s=s[:i]+''' for _,order:=range [][][32]byte{all,all[:len(all)/2],nil}{
   a,b:=s.ma3910Reference(f,order)
   aa,bb:=s.reconEstimate(f,order)
   if a!=aa||b!=bb{t.Fatal(fmt.Sprint("stock window counts differ ",a,b,aa,bb))}
 }
'''+s[j:]
q=c.read_text();x=q.index('func (s *Store) reconEstimate(');z=q.index('// selectPacks adds',x)
s+='\n'+q[x:z].replace(' reconEstimate(', ' ma3910Reference(')
assert 'ma3892Mode' not in s
b.write_text(s)
