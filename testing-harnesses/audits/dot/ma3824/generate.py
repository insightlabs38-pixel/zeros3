from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
lo=s.index('type exeTables struct');hi=s.index('\n}',lo)
p=s[lo:hi]+'\n\tma3824Offsets []int64'
s=s[:lo]+p+s[hi:]
x='\t\tt.except[prev] = true'
assert s.count(x)==1
s=s.replace(x,x+'\n\t\tt.ma3824Offsets=append(t.ma3824Offsets,prev)')
lo=s.index('func (t *exeTables) exeRestore(');hi=s.index('// exeUnitTable',lo)
p=s[lo:hi]
x='\tfor i := p; i < end && i < lim; {'
assert p.count(x)==1
p=p.replace(x,'''    checkWindow:=true
    var ex []int64
    if ma3824Mode!=0 {
       ex=t.ma3824Offsets
       j:=sort.Search(len(ex),func(j int)bool{return ex[j]>=r.off+p})
       ex=ex[j:]
       checkWindow=len(ex)>0&&ex[0]<r.off+lim
    }
'''+x)
x='''		if t.except[r.off+slot] {
			i++
			continue
		}'''
assert p.count(x)==1
p=p.replace(x,'''        protected:=false
        if checkWindow {
          if ma3824Mode<2 {
             if ma3824Count{ma3824Map++}
             protected=t.except[r.off+slot]
          } else {
             baseOff,at:=r.off+i,r.off+slot
             for len(ex)>0&&ex[0]<baseOff{ex=ex[1:]}
             for _,v:=range ex{
               if ma3824Count{ma3824Cmp++}
               if v==at{protected=true;break}
               if v>at{break}
             }
          }
        }
        if protected {
            if ma3824Count{ma3824Protect++}
            i++
            continue
        }''')
b.write_text(s[:lo]+p+s[hi:])
