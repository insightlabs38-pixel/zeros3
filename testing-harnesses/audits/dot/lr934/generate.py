from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (z *dfSeek) restartFor(')
j=s.index('// learn publishes',i)
c=s[i:j]
x='''	u0 := sort.Search(known, func(i int) bool { return z.bits[i]/8 >= a }) - 1'''
assert c.count(x)==1
c=c.replace(x,'''	u0:=0
	switch lr934Restart {
	case 0,9:
		u0=sort.Search(known,func(i int)bool{return z.bits[i]/8>=a})-1
	case 1:
		u0=sort.Search(known,func(i int)bool{
			v:=z.bits[i]
			return v/8>a || v/8==a && v&7!=0
		})-1
	default:
		stride:=lr934Restart
		u0=(sort.Search((known+stride-1)/stride,func(i int)bool{return z.bits[i*stride]/8>=a})-1)*stride
	}''')
b.write_text(s[:i]+'var lr934Restart int\n\n'+c+s[j:])
