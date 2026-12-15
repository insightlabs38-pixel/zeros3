from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func projectionChangedKeys(');j=s.index('type projectionCacheEntry',i)
p=s[i:j]
x='''seen := make(map[string]bool)
	add := func(b, k string) error {
		p := scope.fullPrefix()'''
assert p.count(x)==1
p=p.replace(x,'''seen := make(map[string]bool)
    var fixedPrefix string
    if ma3982Mode&1!=0{fixedPrefix=scope.fullPrefix()}
    add:=func(b,k string)error{
      p:=fixedPrefix
      if ma3982Mode&1==0{p=scope.fullPrefix()}''')
x='return slices.Sorted(maps.Keys(seen)), nil'
assert p.count(x)==1
p=p.replace(x,'''if ma3982Mode&2!=0{
      if len(seen)==0{return nil,nil}
      out:=make([]string,0,len(seen))
      for key:=range seen{out=append(out,key)}
      slices.Sort(out)
      return out,nil
    }
    '''+x)
b.write_text(s[:i]+p+s[j:])
