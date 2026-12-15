from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
lo=s.index('func (b *remoteBody) readIndex(')
hi=s.index('// spanReadable',lo)
p=s[lo:hi]
x='''		if i := slices.Index(c.order, k); i >= 0 {
			c.order = append(slices.Delete(c.order, i, i+1), k)
		}'''
assert p.count(x)==1
p=p.replace(x,'''        if ma3816Mode==2 {
          for i:=len(c.order)-1;i>=0;i-- {
            if c.order[i]==k{
              if i!=len(c.order)-1 {c.order=append(slices.Delete(c.order,i,i+1),k)}
              break
            }
          }
        } else if ma3816Mode==0 || len(c.order)==0 || c.order[len(c.order)-1]!=k {
          if i := slices.Index(c.order, k); i >= 0 {
             c.order = append(slices.Delete(c.order, i, i+1), k)
          }
        }''')
b.write_text(s[:lo]+p+s[hi:])
