from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
def edit(x,y,n=1):
 global s
 assert s.count(x)==n,(x,s.count(x))
 s=s.replace(x,y)
edit('''type dwDcore_diags struct {''','''var ma3050LogicalReset bool

type dwDcore_diags struct {''')
edit('''	for k := range c.r {
		if e := &c.r[k]; e.e > 0 && e.d == d && i >= e.s && i < e.e {''','''	live:=len(c.r)
	if ma3050LogicalReset && c.n<live {live=c.n}
	for k := 0; k<live; k++ {
		if e := &c.r[k]; e.e > 0 && e.d == d && i >= e.s && i < e.e {''')
edit('''		c.n++
	}
}

// bestNear scores''','''		c.n++
		if ma3050LogicalReset && c.n==2*len(c.r){c.n=len(c.r)}
	}
}

func (c *dwDcore_diags) reset(){
 if ma3050LogicalReset {c.n=0}else{*c=dwDcore_diags{}}
}

// bestNear scores''')
edit('dc = dwDcore_diags{}','dc.reset()',2)
b.write_text(s)
