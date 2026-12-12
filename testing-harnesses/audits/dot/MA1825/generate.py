from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func mergeLevels(');b=s.index('// locRunBelow ',a)
x=s[a:b]
def rep(old,new):
 global x
 assert x.count(old)==1,old
 x=x.replace(old,new)
rep('out := &locIndex{recs: make([]locRec, 0, total)}','''out:=&locIndex{recs:make([]locRec,0,total)}
 var slab []locRec
 dupAt:=total
 if ma1822Slab{slab=out.recs[:total]}''')
rep('out.dups = append(out.dups, *r)','''if ma1822Slab{
     dupAt--
     slab[dupAt]=*r
    }else{out.dups=append(out.dups,*r)}''')
rep('''if cap(out.recs)-len(out.recs) > len(out.recs)/16+64 {
		out.recs = slices.Clip(append(make([]locRec, 0, len(out.recs)), out.recs...))
	}''','''if ma1822Slab{
   n:=len(out.recs)
   if dupAt<len(slab){out.dups=slab[dupAt:len(slab):len(slab)];slices.Reverse(out.dups)}
   if dupAt-n>(n+len(out.dups))/16+64{
    compact:=make([]locRec,n+len(out.dups))
    copy(compact,out.recs)
    copy(compact[n:],out.dups)
    out.recs=compact[:n:n]
    if n<len(compact){out.dups=compact[n:len(compact):len(compact)]}
   }else{out.recs=out.recs[:n:n]}
 }else if cap(out.recs)-len(out.recs) > len(out.recs)/16+64 {
		out.recs = slices.Clip(append(make([]locRec, 0, len(out.recs)), out.recs...))
	}''')
o="if dropped > 0 {"
assert x.count(o)==1
x=x.replace(o,"ma1825Merges.Add(1)\n ma1825Dups.Add(int64(len(out.dups)))\n "+o)
s=s[:a]+x+s[b:]
s+='\nvar ma1822Slab bool\nvar ma1825Merges,ma1825Dups atomic.Int64\n'
p.write_text(s)
