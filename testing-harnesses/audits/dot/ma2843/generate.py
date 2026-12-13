#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
o='seen        map[[32]byte]struct{}'
assert s.count(o)==1
s=s.replace(o,o+'\n\tma2843Peak  int',1)
a=s.index('func (d *packDigestSet) check(')
b1=s.index('\n}\n',a)+3
f=s[a:b1]
o='''	if d.seen == nil {
		d.seen = make(map[[32]byte]struct{}, 2*d.hits)
	}
	defer clear(d.seen)'''
n='''	if ma2843Mode == "inline" && d.hits <= 4 {
		var small [8][32]byte
		count:=0
		for i:=range n {
			s:=sum(i)
			if w,b:=d.slot(s);d.again[w]&b==0 {continue}
			for j:=0;j<count;j++ {
				if small[j]==*s {return fmt.Errorf("pack: index entry %d repeats chunk %x",i,*s)}
			}
			if count==len(small) {panic("unexpected repeat-slot bound")}
			small[count]=*s
			count++
		}
		return nil
	}
	if ma2843Mode == "trim" && d.ma2843Peak >= 256 && 16*d.hits < d.ma2843Peak {
		d.seen=nil
		d.ma2843Peak=0
	}
	if d.seen == nil {
		d.seen = make(map[[32]byte]struct{}, 2*d.hits)
	}
	if ma2843Mode == "trim" {
		defer func(){d.ma2843Peak=max(d.ma2843Peak,len(d.seen));clear(d.seen)}()
	} else {
		defer clear(d.seen)
	}'''
assert f.count(o)==1
f=f.replace(o,n,1)
s=s[:a]+f+'\n\nvar ma2843Mode = os.Getenv("MA2843_MODE")\n'+s[b1:]
Path(b).write_text(s)
